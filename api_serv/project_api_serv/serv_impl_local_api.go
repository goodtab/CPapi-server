package project_api_serv

import (
	"context"

	"github.com/dchest/uniuri"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectApiImpl) GetLocalApiToken(ctx context.Context, req *project_api.GetLocalApiTokenRequest) (*project_api.GetLocalApiTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_api.GetLocalApiTokenResponse{
			Code:   project_api.GetLocalApiTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_api.GetLocalApiTokenResponse{
			Code:   project_api.GetLocalApiTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_api.GetLocalApiTokenResponse{
			Code:   project_api.GetLocalApiTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	tokenItem, err := project_dao.LocalTokenDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_api.GetLocalApiTokenResponse{
			Code: project_api.GetLocalApiTokenResponse_CODE_OK,
		}, nil
	}
	return &project_api.GetLocalApiTokenResponse{
		Code:  project_api.GetLocalApiTokenResponse_CODE_OK,
		Token: tokenItem.Token,
	}, nil
}

func (apiImpl *ProjectApiImpl) RemoveLocalApiToken(ctx context.Context, req *project_api.RemoveLocalApiTokenRequest) (*project_api.RemoveLocalApiTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_api.RemoveLocalApiTokenResponse{
			Code:   project_api.RemoveLocalApiTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_api.RemoveLocalApiTokenResponse{
			Code:   project_api.RemoveLocalApiTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_api.RemoveLocalApiTokenResponse{
			Code:   project_api.RemoveLocalApiTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_api.RemoveLocalApiTokenResponse{
			Code:   project_api.RemoveLocalApiTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.LocalTokenDao.Remove(sessCtx, req.ProjectId)
		if err != nil {
			return nil, err
		}
		return &project_api.RemoveLocalApiTokenResponse{
			Code: project_api.RemoveLocalApiTokenResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_api.RemoveLocalApiTokenResponse), nil
}

func (apiImpl *ProjectApiImpl) RenewLocalApiToken(ctx context.Context, req *project_api.RenewLocalApiTokenRequest) (*project_api.RenewLocalApiTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_api.RenewLocalApiTokenResponse{
			Code:   project_api.RenewLocalApiTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_api.RenewLocalApiTokenResponse{
			Code:   project_api.RenewLocalApiTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_api.RenewLocalApiTokenResponse{
			Code:   project_api.RenewLocalApiTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_api.RenewLocalApiTokenResponse{
			Code:   project_api.RenewLocalApiTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	token := uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.LocalTokenDao.Set(ctx, &project_dao.LocalTokenDbItem{
			ProjectId: req.ProjectId,
			Token:     token,
		})
		if err != nil {
			return nil, err
		}
		return &project_api.RenewLocalApiTokenResponse{
			Code:  project_api.RenewLocalApiTokenResponse_CODE_OK,
			Token: token,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_api.RenewLocalApiTokenResponse), nil
}

func (apiImpl *ProjectApiImpl) SetLocalApiPerm(ctx context.Context, req *project_api.SetLocalApiPermRequest) (*project_api.SetLocalApiPermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_api.SetLocalApiPermResponse{
			Code:   project_api.SetLocalApiPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_api.SetLocalApiPermResponse{
			Code:   project_api.SetLocalApiPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_api.SetLocalApiPermResponse{
			Code:   project_api.SetLocalApiPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_api.SetLocalApiPermResponse{
			Code:   project_api.SetLocalApiPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.LocalPermDao.Set(sessCtx, &project_dao.LocalPermDbItem{
			ProjectId:     req.ProjectId,
			AccessChannel: req.Perm.AccessChannel,
		})
		if err != nil {
			return nil, err
		}
		return &project_api.SetLocalApiPermResponse{
			Code: project_api.SetLocalApiPermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_api.SetLocalApiPermResponse), nil
}

func (apiImpl *ProjectApiImpl) GetLocalApiPerm(ctx context.Context, req *project_api.GetLocalApiPermRequest) (*project_api.GetLocalApiPermResponse, error) {
	emptyPerm := &project_api.LocalApiPerm{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_api.GetLocalApiPermResponse{
			Code:   project_api.GetLocalApiPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Perm:   emptyPerm,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_api.GetLocalApiPermResponse{
			Code:   project_api.GetLocalApiPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Perm:   emptyPerm,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_api.GetLocalApiPermResponse{
			Code:   project_api.GetLocalApiPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Perm:   emptyPerm,
		}, nil
	}

	permItem, err := project_dao.LocalPermDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_api.GetLocalApiPermResponse{
			Code: project_api.GetLocalApiPermResponse_CODE_OK,
			Perm: emptyPerm,
		}, nil
	}

	return &project_api.GetLocalApiPermResponse{
		Code: project_api.GetLocalApiPermResponse_CODE_OK,
		Perm: &project_api.LocalApiPerm{
			AccessChannel: permItem.AccessChannel,
		},
	}, nil
}
