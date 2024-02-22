package admin_idea_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_idea_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *ProjectIdeaAdminApiImpl) CreateStoreCate(ctx context.Context, req *project_idea_api.AdminCreateStoreCateRequest) (*project_idea_api.AdminCreateStoreCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminCreateStoreCateResponse{
			Code:   project_idea_api.AdminCreateStoreCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminCreateStoreCateResponse{
			Code:   project_idea_api.AdminCreateStoreCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.CreateStoreCate {
		return &project_idea_api.AdminCreateStoreCateResponse{
			Code:   project_idea_api.AdminCreateStoreCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	storeCateId := uuid.NewString()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := idea_dao.IdeaStoreCateDao.Insert(sessCtx, &idea_dao.IdeaStoreCateDbItem{
			StoreCateId: storeCateId,
			Name:        req.Name,
			Weight:      req.Weight,
			StoreCount:  0,
		})
		if err != nil {
			return nil, err
		}
		return &project_idea_api.AdminCreateStoreCateResponse{
			Code:        project_idea_api.AdminCreateStoreCateResponse_CODE_OK,
			StoreCateId: storeCateId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminCreateStoreCateResponse), nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) UpdateStoreCate(ctx context.Context, req *project_idea_api.AdminUpdateStoreCateRequest) (*project_idea_api.AdminUpdateStoreCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminUpdateStoreCateResponse{
			Code:   project_idea_api.AdminUpdateStoreCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminUpdateStoreCateResponse{
			Code:   project_idea_api.AdminUpdateStoreCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.UpdateStoreCate {
		return &project_idea_api.AdminUpdateStoreCateResponse{
			Code:   project_idea_api.AdminUpdateStoreCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := idea_dao.IdeaStoreCateDao.Exist(ctx, req.StoreCateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_idea_api.AdminUpdateStoreCateResponse{
			Code:   project_idea_api.AdminUpdateStoreCateResponse_CODE_NO_STORE_CATE,
			ErrMsg: "知识点仓库分类不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaStoreCateDao.UpdateNameAndWeight(sessCtx, req.StoreCateId, req.Name, req.Weight)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.AdminUpdateStoreCateResponse{
			Code: project_idea_api.AdminUpdateStoreCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminUpdateStoreCateResponse), nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) RemoveStoreCate(ctx context.Context, req *project_idea_api.AdminRemoveStoreCateRequest) (*project_idea_api.AdminRemoveStoreCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminRemoveStoreCateResponse{
			Code:   project_idea_api.AdminRemoveStoreCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminRemoveStoreCateResponse{
			Code:   project_idea_api.AdminRemoveStoreCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.RemoveStoreCate {
		return &project_idea_api.AdminRemoveStoreCateResponse{
			Code:   project_idea_api.AdminRemoveStoreCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	cateItem, err := idea_dao.IdeaStoreCateDao.Get(ctx, req.StoreCateId)
	if err != nil { //记录不存在
		return &project_idea_api.AdminRemoveStoreCateResponse{
			Code: project_idea_api.AdminRemoveStoreCateResponse_CODE_OK,
		}, nil
	}
	if cateItem.StoreCount > 0 {
		return &project_idea_api.AdminRemoveStoreCateResponse{
			Code:   project_idea_api.AdminRemoveStoreCateResponse_CODE_HAS_STORE,
			ErrMsg: "分类中包含知识点仓库",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaStoreCateDao.Remove(sessCtx, req.StoreCateId)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.AdminRemoveStoreCateResponse{
			Code: project_idea_api.AdminRemoveStoreCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminRemoveStoreCateResponse), nil
}
