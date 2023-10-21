package project_cicd_api_serv

import (
	"context"

	"github.com/dchest/uniuri"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/cicd_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectCiCdApiImpl) GetRunnerToken(ctx context.Context, req *project_cicd_api.GetRunnerTokenRequest) (*project_cicd_api.GetRunnerTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.GetRunnerTokenResponse{
			Code:   project_cicd_api.GetRunnerTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.GetRunnerTokenResponse{
			Code:   project_cicd_api.GetRunnerTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.GetRunnerTokenResponse{
			Code:   project_cicd_api.GetRunnerTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_cicd_api.GetRunnerTokenResponse{
			Code:   project_cicd_api.GetRunnerTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	tokenItem, err := cicd_dao.TokenDao.Get(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	return &project_cicd_api.GetRunnerTokenResponse{
		Code:  project_cicd_api.GetRunnerTokenResponse_CODE_OK,
		Token: tokenItem.Token,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) RenewRunnerToken(ctx context.Context, req *project_cicd_api.RenewRunnerTokenRequest) (*project_cicd_api.RenewRunnerTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.RenewRunnerTokenResponse{
			Code:   project_cicd_api.RenewRunnerTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.RenewRunnerTokenResponse{
			Code:   project_cicd_api.RenewRunnerTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.RenewRunnerTokenResponse{
			Code:   project_cicd_api.RenewRunnerTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_cicd_api.RenewRunnerTokenResponse{
			Code:   project_cicd_api.RenewRunnerTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	token := uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	err = cicd_dao.TokenDao.Update(ctx, req.ProjectId, token)
	if err != nil {
		return nil, err
	}

	return &project_cicd_api.RenewRunnerTokenResponse{
		Code:  project_cicd_api.RenewRunnerTokenResponse_CODE_OK,
		Token: token,
	}, nil
}
