package robot_earthly_api_serv

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/robot_earthly_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/earthly_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type RobotEarthlyApiImpl struct {
	robot_earthly_api.UnimplementedRobotEarthlyApiServer
	atrifactUrl string
}

func NewRobotEarthlyApiImpl(webAddr string) *RobotEarthlyApiImpl {
	webAddr = strings.TrimRight(webAddr, " \t\r\n/")
	return &RobotEarthlyApiImpl{
		atrifactUrl: fmt.Sprintf("%s/artifact/$LINKSAAS_ARTIFACT_TOKEN", webAddr),
	}
}

func (apiImpl *RobotEarthlyApiImpl) checkRepoUrl(repoUrl string) bool {
	repoUrl = strings.Trim(repoUrl, " \t\r\n")
	if strings.Contains(repoUrl, "@") && strings.Contains(repoUrl, ":") && strings.HasSuffix(repoUrl, ".git") {
		return true //ssh git url
	} else if strings.HasPrefix(repoUrl, "http://") || strings.HasPrefix(repoUrl, "https://") {
		return true //http(s) url
	}
	return false
}

func (apiImpl *RobotEarthlyApiImpl) AddRepo(ctx context.Context, req *robot_earthly_api.AddRepoRequest) (*robot_earthly_api.AddRepoResponse, error) {
	ok := apiImpl.checkRepoUrl(req.BasicInfo.RepoUrl)
	if !ok {
		return &robot_earthly_api.AddRepoResponse{
			Code:   robot_earthly_api.AddRepoResponse_CODE_WRONG_REPO_URL,
			ErrMsg: "错误的仓库URL",
		}, nil
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.AddRepoResponse{
			Code:   robot_earthly_api.AddRepoResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.AddRepoResponse{
			Code:   robot_earthly_api.AddRepoResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.AddRepoResponse{
			Code:   robot_earthly_api.AddRepoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_earthly_api.AddRepoResponse{
			Code:   robot_earthly_api.AddRepoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_earthly_api.AddRepoResponse{
			Code:   robot_earthly_api.AddRepoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	count, err := robot_dao.RobotInfoDao.CountById(ctx, req.ProjectId, req.RobotIdList)
	if err != nil {
		return nil, err
	}
	if int(count) != len(req.RobotIdList) {
		return &robot_earthly_api.AddRepoResponse{
			Code:   robot_earthly_api.AddRepoResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}

	repoId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//创建robot link
		for _, robotId := range req.RobotIdList {
			err = earthly_dao.RobotLinkDao.Insert(sessCtx, &earthly_dao.RobotLinkDbItem{
				ProjectId: req.ProjectId,
				RepoId:    repoId,
				RobotId:   robotId,
			})
			if err != nil {
				return nil, err
			}
		}
		//创建repo
		err = earthly_dao.RepoInfoDao.Insert(sessCtx, &earthly_dao.RepoInfoDbItem{
			RepoId:    repoId,
			ProjectId: req.ProjectId,
			BasicInfo: earthly_dao.BasicRepoInfoDbItem{
				RepoUrl: req.BasicInfo.RepoUrl,
			},
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			ActionCount:  0,
		})
		if err != nil {
			return nil, err
		}
		return &robot_earthly_api.AddRepoResponse{
			Code: robot_earthly_api.AddRepoResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addAddRepoEvent(sessionItem, req, projectItem, repoId, nowTime)
	return ret.(*robot_earthly_api.AddRepoResponse), nil
}

func (apiImpl *RobotEarthlyApiImpl) ListRepo(ctx context.Context, req *robot_earthly_api.ListRepoRequest) (*robot_earthly_api.ListRepoResponse, error) {
	emptyList := []*robot_earthly_api.RepoInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.ListRepoResponse{
			Code:     robot_earthly_api.ListRepoResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.ListRepoResponse{
			Code:     robot_earthly_api.ListRepoResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.ListRepoResponse{
			Code:     robot_earthly_api.ListRepoResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := earthly_dao.RepoInfoDao.Count(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	repoItemList, err := earthly_dao.RepoInfoDao.List(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//获取关联的机器人信息
	repoIdList := []string{}
	for _, repoItem := range repoItemList {
		repoIdList = append(repoIdList, repoItem.RepoId)
	}
	linkItemList, err := earthly_dao.RobotLinkDao.ListByRepoId(ctx, req.ProjectId, repoIdList)
	if err != nil {
		return nil, err
	}
	repoRobotMap := map[string][]string{}
	robotIdList := []string{}
	for _, linkItem := range linkItemList {
		oldList, ok := repoRobotMap[linkItem.RepoId]
		if !ok {
			oldList = []string{}
		}
		oldList = append(oldList, linkItem.RobotId)
		repoRobotMap[linkItem.RepoId] = oldList
		robotIdList = append(robotIdList, linkItem.RobotId)
	}
	//列出机器人
	robotItemList, err := robot_dao.RobotInfoDao.ListById(ctx, req.ProjectId, robotIdList, 0, 99999)
	if err != nil {
		return nil, err
	}
	robotItemMap := map[string]*robot_dao.RobotInfoDbItem{}
	for _, robotItem := range robotItemList {
		robotItemMap[robotItem.RobotId] = robotItem
	}
	//列出用户信息
	memberUserIdList := []string{}
	for _, repoItem := range repoItemList {
		memberUserIdList = append(memberUserIdList, repoItem.CreateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//生成结果
	infoList := []*robot_earthly_api.RepoInfo{}
	for _, repoItem := range repoItemList {
		robotInfoList := apiImpl.genRobotInfoList(robotItemMap, repoRobotMap[repoItem.RepoId], sessionItem.UserId, projectItem, roleItem)
		info := repoItem.ToRepoInfo(robotInfoList)
		memberInfo, ok := memberInfoMap[repoItem.CreateUserId]
		if ok {
			info.CreateDisplayName = memberInfo.DisplayName
			info.CreateLogoUri = memberInfo.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &robot_earthly_api.ListRepoResponse{
		Code:       robot_earthly_api.ListRepoResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *RobotEarthlyApiImpl) genRobotInfoList(
	robotItemMap map[string]*robot_dao.RobotInfoDbItem,
	robotIdList []string,
	memberUserId string,
	projectItem *project_dao.ProjectInfoDbItem,
	roleItem *project_dao.RoleInfoDbItem) []*robot_earthly_api.RobotInfo {
	retList := []*robot_earthly_api.RobotInfo{}
	if robotIdList == nil {
		return retList
	}
	for _, robotId := range robotIdList {
		robotItem, ok := robotItemMap[robotId]
		if !ok {
			continue
		}
		canAccess := false
		if memberUserId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin {
			canAccess = true
		}
		//XXX 还需要检查metric权限
		retList = append(retList, &robot_earthly_api.RobotInfo{
			RobotId:   robotItem.RobotId,
			RobotName: robotItem.BasicInfo.Name,
			CanAccess: canAccess,
		})
	}
	return retList
}

func (apiImpl *RobotEarthlyApiImpl) GetRepo(ctx context.Context, req *robot_earthly_api.GetRepoRequest) (*robot_earthly_api.GetRepoResponse, error) {
	emptyInfo := &robot_earthly_api.RepoInfo{
		BasicInfo: &robot_earthly_api.BasicRepoInfo{},
		RobotList: []*robot_earthly_api.RobotInfo{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.GetRepoResponse{
			Code:   robot_earthly_api.GetRepoResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.GetRepoResponse{
			Code:   robot_earthly_api.GetRepoResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.GetRepoResponse{
			Code:   robot_earthly_api.GetRepoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	repoItem, err := earthly_dao.RepoInfoDao.Get(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return &robot_earthly_api.GetRepoResponse{
			Code:   robot_earthly_api.GetRepoResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
			Info:   emptyInfo,
		}, nil
	}
	//列出关联机器人
	robotIdList, err := earthly_dao.RobotLinkDao.DistinctRobotId(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return nil, err
	}
	//列出机器人
	robotItemList, err := robot_dao.RobotInfoDao.ListById(ctx, req.ProjectId, robotIdList, 0, 99999)
	if err != nil {
		return nil, err
	}
	robotItemMap := map[string]*robot_dao.RobotInfoDbItem{}
	for _, robotItem := range robotItemList {
		robotItemMap[robotItem.RobotId] = robotItem
	}
	//列出用户信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{repoItem.CreateUserId})
	if err != nil {
		return nil, err
	}
	//生成结果
	robotInfoList := apiImpl.genRobotInfoList(robotItemMap, robotIdList, sessionItem.UserId, projectItem, roleItem)
	info := repoItem.ToRepoInfo(robotInfoList)
	if len(memberInfoList) == 1 {
		info.CreateDisplayName = memberInfoList[0].DisplayName
		info.CreateLogoUri = memberInfoList[0].LogoUri
	}
	return &robot_earthly_api.GetRepoResponse{
		Code: robot_earthly_api.GetRepoResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *RobotEarthlyApiImpl) RemoveRepo(ctx context.Context, req *robot_earthly_api.RemoveRepoRequest) (*robot_earthly_api.RemoveRepoResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.RemoveRepoResponse{
			Code:   robot_earthly_api.RemoveRepoResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.RemoveRepoResponse{
			Code:   robot_earthly_api.RemoveRepoResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.RemoveRepoResponse{
			Code:   robot_earthly_api.RemoveRepoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_earthly_api.RemoveRepoResponse{
			Code:   robot_earthly_api.RemoveRepoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_earthly_api.RemoveRepoResponse{
			Code:   robot_earthly_api.RemoveRepoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	repoItem, err := earthly_dao.RepoInfoDao.Get(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return &robot_earthly_api.RemoveRepoResponse{
			Code:   robot_earthly_api.RemoveRepoResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}
	if repoItem.ActionCount != 0 {
		return &robot_earthly_api.RemoveRepoResponse{
			Code:   robot_earthly_api.RemoveRepoResponse_CODE_EXIST_ACTION,
			ErrMsg: "还存在执行命令",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除仓库
		err = earthly_dao.RepoInfoDao.Remove(sessCtx, req.ProjectId, req.RepoId)
		if err != nil {
			return nil, err
		}
		//删除相关机器人link
		err = earthly_dao.RobotLinkDao.RemoveByRepo(sessCtx, req.ProjectId, req.RepoId)
		if err != nil {
			return nil, err
		}
		return &robot_earthly_api.RemoveRepoResponse{
			Code: robot_earthly_api.RemoveRepoResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveRepoEvent(sessionItem, projectItem, repoItem, nowTime)
	return ret.(*robot_earthly_api.RemoveRepoResponse), nil
}

func (apiImpl *RobotEarthlyApiImpl) LinkRobot(ctx context.Context, req *robot_earthly_api.LinkRobotRequest) (*robot_earthly_api.LinkRobotResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.LinkRobotResponse{
			Code:   robot_earthly_api.LinkRobotResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.LinkRobotResponse{
			Code:   robot_earthly_api.LinkRobotResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.LinkRobotResponse{
			Code:   robot_earthly_api.LinkRobotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_earthly_api.LinkRobotResponse{
			Code:   robot_earthly_api.LinkRobotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_earthly_api.LinkRobotResponse{
			Code:   robot_earthly_api.LinkRobotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	_, err = earthly_dao.RepoInfoDao.Get(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return &robot_earthly_api.LinkRobotResponse{
			Code:   robot_earthly_api.LinkRobotResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}
	_, err = robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_earthly_api.LinkRobotResponse{
			Code:   robot_earthly_api.LinkRobotResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}

	exist, err := earthly_dao.RobotLinkDao.Exist(ctx, req.ProjectId, req.RepoId, req.RobotId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &robot_earthly_api.LinkRobotResponse{
			Code: robot_earthly_api.LinkRobotResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = earthly_dao.RobotLinkDao.Insert(sessCtx, &earthly_dao.RobotLinkDbItem{
			ProjectId: req.ProjectId,
			RepoId:    req.RepoId,
			RobotId:   req.RobotId,
		})
		if err != nil {
			return nil, err
		}
		return &robot_earthly_api.LinkRobotResponse{
			Code: robot_earthly_api.LinkRobotResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*robot_earthly_api.LinkRobotResponse), nil
}

func (apiImpl *RobotEarthlyApiImpl) UnlinkRobot(ctx context.Context, req *robot_earthly_api.UnlinkRobotRequest) (*robot_earthly_api.UnlinkRobotResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.UnlinkRobotResponse{
			Code:   robot_earthly_api.UnlinkRobotResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.UnlinkRobotResponse{
			Code:   robot_earthly_api.UnlinkRobotResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.UnlinkRobotResponse{
			Code:   robot_earthly_api.UnlinkRobotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_earthly_api.UnlinkRobotResponse{
			Code:   robot_earthly_api.UnlinkRobotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_earthly_api.UnlinkRobotResponse{
			Code:   robot_earthly_api.UnlinkRobotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	_, err = earthly_dao.RepoInfoDao.Get(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return &robot_earthly_api.UnlinkRobotResponse{
			Code:   robot_earthly_api.UnlinkRobotResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}
	_, err = robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_earthly_api.UnlinkRobotResponse{
			Code:   robot_earthly_api.UnlinkRobotResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}

	exist, err := earthly_dao.RobotLinkDao.Exist(ctx, req.ProjectId, req.RepoId, req.RobotId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.UnlinkRobotResponse{
			Code: robot_earthly_api.UnlinkRobotResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = earthly_dao.RobotLinkDao.Remove(sessCtx, req.ProjectId, req.RepoId, req.RobotId)
		if err != nil {
			return nil, err
		}
		return &robot_earthly_api.UnlinkRobotResponse{
			Code: robot_earthly_api.UnlinkRobotResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*robot_earthly_api.UnlinkRobotResponse), nil
}
