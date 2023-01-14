package main

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/proto-gen-go/project_vc_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/earthly_dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_vc_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/metric_serv"
	"jihulab.com/linksaas/server/api-server/utils"
	"jihulab.com/linksaas/server/api-server/webhook_serv"
	"jihulab.com/linksaas/server/extension-proto-gen-go/extension_fs_api"
)

func runWebServer(httpPort uint16, logger *zap.Logger, exitChan chan error) {
	s := gin.New()
	s.Use(gin.Recovery())
	s.POST("/vc/:blockId", processVcUpdate)
	s.POST("/webhook/:projectId/:eventSourceId", func(c *gin.Context) {
		processWebHook(c, logger)
	})
	s.POST("/artifact/:token", processArtifact)
	s.GET("/apptoken/:token", processAppToken)
	err := s.Run(fmt.Sprintf(":%d", httpPort))
	if err != nil {
		exitChan <- err
	}
}

func processArtifact(c *gin.Context) {
	token := c.Param("token")
	artifactCtx, ok := dao.CacheDao.GetArtifactToken(c, token)
	if !ok {
		c.Status(500)
		return
	}
	form, err := c.MultipartForm()
	if err != nil {
		c.Status(500)
		return
	}
	for _, fhs := range form.File {
		for _, fh := range fhs {
			err = writeArtifactFile(c, fh, artifactCtx.FsId, artifactCtx.ExecId, artifactCtx.MemberUserId)
			if err != nil {
				c.Status(500)
				return
			}
		}
	}
	c.Status(200)
}

func writeArtifactFile(c context.Context, fh *multipart.FileHeader, fsId, execId, userId string) error {
	if fsRemoteAddr == "" {
		return fmt.Errorf("no remote file store server")
	}
	conn, err := utils.ConnGrpc(fsRemoteAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := extension_fs_api.NewExtensionFsApiClient(conn)
	rs, err := client.WriteFile(c)
	if err != nil {
		return err
	}

	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()

	//保存文件
	fileId := uuid.NewString()

	buf := make([]byte, 1024*1024)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			err2 := rs.Send(&extension_fs_api.WriteFileRequest{
				FsId:   fsId,
				FileId: fileId,
				Data:   buf[:n],
			})
			if err2 != nil {
				return err2
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	_, err = rs.CloseAndRecv()
	if err != nil {
		return err
	}

	err = fsServ.AddFileInDb(c, fsId, fileId, fh.Filename, uint32(fh.Size), userId)
	if err != nil {
		return err
	}
	//设置文件owner
	err = fs_dao.FsFileDao.SetOwner(c, fsId, fileId, int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT_ARTIFACT), execId)
	if err != nil {
		return err
	}
	//写入artifact记录
	err = earthly_dao.ArtifactDao.Insert(c, &earthly_dao.ArtifactInfoDbItem{
		ExecId:   execId,
		FileId:   fileId,
		FileName: fh.Filename,
	})
	if err != nil {
		return err
	}
	return nil
}

func processWebHook(c *gin.Context, logger *zap.Logger) {
	projectId := c.Param("projectId")
	eventSourceId := c.Param("eventSourceId")
	defer c.Request.Body.Close()
	payload, err := ioutil.ReadAll(c.Request.Body)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("webhook", "500").Inc()
		c.Status(500)
		return
	}
	err = webhook_serv.Dispatch(projectId, eventSourceId, c.Request.Header, payload, logger)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("webhook", "500").Inc()
		c.Status(500)
		return
	}
	metric_serv.HttpCount.WithLabelValues("webhook", "200").Inc()
	c.Status(200)
}

func processVcUpdate(c *gin.Context) {
	blockId := c.Param("blockId")
	accessToken := c.GetHeader("ACCESS_TOKEN")
	typeStr := strings.ToLower(c.Query("type"))
	contentType := project_vc_api.BLOCK_CONTENT_TYPE_BLOCK_CONTENT_TEXT
	if typeStr == "html" {
		contentType = project_vc_api.BLOCK_CONTENT_TYPE_BLOCK_CONTENT_HTML
	} else if typeStr == "markdown" {
		contentType = project_vc_api.BLOCK_CONTENT_TYPE_BLOCK_CONTENT_MARKDOWN
	}
	content, err := ioutil.ReadAll(c.Request.Body)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("vc", "500").Inc()
		c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
		return
	}

	blockItem, err := project_vc_dao.BlockDao.GetByBlockId(c, blockId)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("vc", "500").Inc()
		c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
		return
	}
	if blockItem.Removed {
		metric_serv.HttpCount.WithLabelValues("vc", "500").Inc()
		c.String(500, "ERR\nblock war removed")
		return
	}
	blockCollItem, err := project_vc_dao.BlockCollDao.Get(c, blockItem.ProjectId, blockItem.BlockCollId)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("vc", "500").Inc()
		c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
		return
	}
	if accessToken != blockCollItem.AccessToken {
		metric_serv.HttpCount.WithLabelValues("vc", "500").Inc()
		c.String(500, "ERR\nwrong access token")
		return
	}
	err = project_vc_dao.BlockContentDao.Insert(c, &project_vc_dao.BlockContentDbItem{
		BlockId:     blockId,
		TimeStamp:   time.Now().UnixNano() / 1e6,
		ContentType: uint32(contentType),
		Content:     string(content),
	})
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("vc", "500").Inc()
		c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
		return
	}
	timeStampList, err := project_vc_dao.BlockContentDao.DistinctTimeStamp(c, blockId)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("vc", "500").Inc()
		c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
		return
	}
	if len(timeStampList) > 10 {
		err = project_vc_dao.BlockContentDao.RemoveTimeStamp(c, blockId, timeStampList[10:])
		if err != nil {
			metric_serv.HttpCount.WithLabelValues("vc", "500").Inc()
			c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
			return
		}
	}
	err = project_vc_dao.BlockDao.IncRecvContentCount(c, blockId)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("vc", "500").Inc()
		c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
		return
	}
	metric_serv.HttpCount.WithLabelValues("cv", "200").Inc()
	c.String(200, "OK")
}

type AppTokenInfo struct {
	ProjectId       string `json:"projectId"`
	ProjectName     string `json:"projectName"`
	UserId          string `json:"userId"`
	UserDisplayName string `json:"userDisplayName"`
}

func processAppToken(c *gin.Context) {
	token := c.Param("token")

	tokenItem, ok := dao.CacheDao.GetAppToken(c, token)
	if !ok {
		metric_serv.HttpCount.WithLabelValues("apptoken", "404").Inc()
		c.String(404, "app token not exist")
		return
	}
	projectItem, err := project_dao.ProjectInfoDao.Get(c, tokenItem.ProjectId)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("apptoken", "500").Inc()
		c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
		return
	}
	exist, err := project_dao.MemberInfoDao.Exist(c, tokenItem.ProjectId, tokenItem.UserId, true, false)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("apptoken", "500").Inc()
		c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
		return
	}
	if !exist {
		metric_serv.HttpCount.WithLabelValues("apptoken", "500").Inc()
		c.String(500, "ERR\nuser is not project member")
		return
	}
	userInfo, err := user_dao.UserInfoDao.Get(c, tokenItem.UserId)
	if err != nil {
		metric_serv.HttpCount.WithLabelValues("apptoken", "500").Inc()
		c.String(500, fmt.Sprintf("ERR\n%s", err.Error()))
		return
	}
	metric_serv.HttpCount.WithLabelValues("apptoken", "200").Inc()
	c.JSON(200, &AppTokenInfo{
		ProjectId:       projectItem.ProjectId,
		ProjectName:     projectItem.BasicInfo.ProjectName,
		UserId:          userInfo.UserId,
		UserDisplayName: userInfo.BasicInfo.DisplayName,
	})
}
