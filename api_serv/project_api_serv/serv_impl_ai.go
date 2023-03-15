package project_api_serv

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dchest/uniuri"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectApiImpl) SetAiGateway(ctx context.Context, req *project_api.SetAiGatewayRequest) (*project_api.SetAiGatewayResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_api.SetAiGatewayResponse{
			Code:   project_api.SetAiGatewayResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_api.SetAiGatewayResponse{
			Code:   project_api.SetAiGatewayResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_api.SetAiGatewayResponse{
			Code:   project_api.SetAiGatewayResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if projectItem.Closed {
		return &project_api.SetAiGatewayResponse{
			Code:   project_api.SetAiGatewayResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_api.SetAiGatewayResponse{
			Code:   project_api.SetAiGatewayResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//更新信息
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.ProjectInfoDao.UpdateAiGateway(sessCtx, req.ProjectId, req.Addr, req.Secret)
		if err != nil {
			return nil, err
		}
		return &project_api.SetAiGatewayResponse{
			Code: project_api.SetAiGatewayResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_project.UpdateProjectNotice{
		ProjectId: req.ProjectId,
	})
	return ret.(*project_api.SetAiGatewayResponse), nil
}

type AiTokenInfo struct {
	ContextValue string `yaml:"contextValue"`
	RandomStr    string `yaml:"randomStr"`
	ExpireTime   int64  `yaml:"expireTime"`
	SignStr      string `yaml:"signStr"`
}

func genAiToken(contextValue, randomStr, secret string, ttl int) (string, error) {
	if len(randomStr) < 32 {
		return "", fmt.Errorf("random string must have 32 chars at least")
	}
	expireTime := int64(-1)
	if ttl > 0 {
		expireTime = time.Now().Unix() + int64(ttl)
	}
	toSignStr := fmt.Sprintf("%s%d%s%s", contextValue, expireTime, randomStr, secret)
	h := sha256.New()
	h.Write([]byte(toSignStr))
	signStr := hex.EncodeToString(h.Sum(nil))
	signStr = strings.ToUpper(signStr)

	tokenInfo := &AiTokenInfo{
		ContextValue: contextValue,
		RandomStr:    randomStr,
		ExpireTime:   expireTime,
		SignStr:      signStr,
	}
	tokenData, err := json.Marshal(tokenInfo)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(tokenData), nil
}

func (apiImpl *ProjectApiImpl) GenAiToken(ctx context.Context, req *project_api.GenAiTokenRequest) (*project_api.GenAiTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_api.GenAiTokenResponse{
			Code:   project_api.GenAiTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, memberItem, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_api.GenAiTokenResponse{
			Code:   project_api.GenAiTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_api.GenAiTokenResponse{
			Code:   project_api.GenAiTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if projectItem.AiGatewayAddr == "" {
		return &project_api.GenAiTokenResponse{
			Code:   project_api.GenAiTokenResponse_CODE_NO_GATEWAY,
			ErrMsg: "未设置AI网关",
		}, nil
	}
	if len(projectItem.AiGatewaySecret) < 32 {
		return &project_api.GenAiTokenResponse{
			Code:   project_api.GenAiTokenResponse_CODE_WRONG_SECRET,
			ErrMsg: "错误的共享密钥",
		}, nil
	}

	userItem, err := user_dao.UserInfoDao.Get(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	contextValueData, err := json.Marshal(map[string]string{
		"projectId":    req.ProjectId,
		"projectName":  projectItem.BasicInfo.ProjectName,
		"memberUserId": memberItem.MemberUserId,
		"memberName":   userItem.BasicInfo.DisplayName,
	})
	if err != nil {
		return nil, err
	}
	randomStr := uniuri.NewLenChars(32, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	token, err := genAiToken(string(contextValueData), randomStr, projectItem.AiGatewaySecret, 3600)
	if err != nil {
		return nil, err
	}
	return &project_api.GenAiTokenResponse{
		Code:  project_api.GenAiTokenResponse_CODE_OK,
		Token: token,
	}, nil
}
