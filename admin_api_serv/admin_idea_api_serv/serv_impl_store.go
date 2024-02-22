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

func (apiImpl *ProjectIdeaAdminApiImpl) CreateStore(ctx context.Context, req *project_idea_api.AdminCreateStoreRequest) (*project_idea_api.AdminCreateStoreResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminCreateStoreResponse{
			Code:   project_idea_api.AdminCreateStoreResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminCreateStoreResponse{
			Code:   project_idea_api.AdminCreateStoreResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.CreateStore {
		return &project_idea_api.AdminCreateStoreResponse{
			Code:   project_idea_api.AdminCreateStoreResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := idea_dao.IdeaStoreCateDao.Exist(ctx, req.StoreCateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_idea_api.AdminCreateStoreResponse{
			Code:   project_idea_api.AdminCreateStoreResponse_CODE_NO_STORE_CATE,
			ErrMsg: "知识点仓库分类不存在",
		}, nil
	}

	ideaStoreId := uuid.NewString()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaStoreDao.Insert(sessCtx, &idea_dao.IdeaStoreDbItem{
			IdeaStoreId: ideaStoreId,
			StoreCateId: req.StoreCateId,
			Name:        req.Name,
			Weight:      req.Weight,
			IdeaCount:   0,
		})
		if err != nil {
			return nil, err
		}
		count, err := idea_dao.IdeaStoreDao.CountByCate(sessCtx, req.StoreCateId)
		if err != nil {
			return nil, err
		}
		err = idea_dao.IdeaStoreCateDao.UpdateStoreCount(sessCtx, req.StoreCateId, count)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.AdminCreateStoreResponse{
			Code:        project_idea_api.AdminCreateStoreResponse_CODE_OK,
			IdeaStoreId: ideaStoreId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminCreateStoreResponse), nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) UpdateStore(ctx context.Context, req *project_idea_api.AdminUpdateStoreRequest) (*project_idea_api.AdminUpdateStoreResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminUpdateStoreResponse{
			Code:   project_idea_api.AdminUpdateStoreResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminUpdateStoreResponse{
			Code:   project_idea_api.AdminUpdateStoreResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.UpdateStore {
		return &project_idea_api.AdminUpdateStoreResponse{
			Code:   project_idea_api.AdminUpdateStoreResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := idea_dao.IdeaStoreDao.Exist(ctx, req.IdeaStoreId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_idea_api.AdminUpdateStoreResponse{
			Code:   project_idea_api.AdminUpdateStoreResponse_CODE_NO_STORE,
			ErrMsg: "知识点仓库不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaStoreDao.UpdateNameAndWeight(sessCtx, req.IdeaStoreId, req.Name, req.Weight)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.AdminUpdateStoreResponse{
			Code: project_idea_api.AdminUpdateStoreResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminUpdateStoreResponse), nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) MoveStore(ctx context.Context, req *project_idea_api.AdminMoveStoreRequest) (*project_idea_api.AdminMoveStoreResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminMoveStoreResponse{
			Code:   project_idea_api.AdminMoveStoreResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminMoveStoreResponse{
			Code:   project_idea_api.AdminMoveStoreResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.MoveStore {
		return &project_idea_api.AdminMoveStoreResponse{
			Code:   project_idea_api.AdminMoveStoreResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	storeItem, err := idea_dao.IdeaStoreDao.Get(ctx, req.IdeaStoreId)
	if err != nil {
		return &project_idea_api.AdminMoveStoreResponse{
			Code:   project_idea_api.AdminMoveStoreResponse_CODE_NO_STORE,
			ErrMsg: "知识点仓库不存在",
		}, nil
	}
	if storeItem.StoreCateId == req.StoreCateId {
		return &project_idea_api.AdminMoveStoreResponse{
			Code: project_idea_api.AdminMoveStoreResponse_CODE_OK,
		}, nil
	}

	exist, err := idea_dao.IdeaStoreCateDao.Exist(ctx, req.StoreCateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_idea_api.AdminMoveStoreResponse{
			Code:   project_idea_api.AdminMoveStoreResponse_CODE_NO_STORE_CATE,
			ErrMsg: "知识点仓库分类不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaStoreDao.UpdateStoreCate(sessCtx, req.IdeaStoreId, req.StoreCateId)
		if err != nil {
			return nil, err
		}
		{
			count, err := idea_dao.IdeaStoreDao.CountByCate(sessCtx, storeItem.StoreCateId)
			if err != nil {
				return nil, err
			}
			err = idea_dao.IdeaStoreCateDao.UpdateStoreCount(sessCtx, storeItem.StoreCateId, count)
			if err != nil {
				return nil, err
			}
		}
		{
			count, err := idea_dao.IdeaStoreDao.CountByCate(sessCtx, req.StoreCateId)
			if err != nil {
				return nil, err
			}
			err = idea_dao.IdeaStoreCateDao.UpdateStoreCount(sessCtx, req.StoreCateId, count)
			if err != nil {
				return nil, err
			}
		}
		return &project_idea_api.AdminMoveStoreResponse{
			Code: project_idea_api.AdminMoveStoreResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminMoveStoreResponse), nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) RemoveStore(ctx context.Context, req *project_idea_api.AdminRemoveStoreRequest) (*project_idea_api.AdminRemoveStoreResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminRemoveStoreResponse{
			Code:   project_idea_api.AdminRemoveStoreResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminRemoveStoreResponse{
			Code:   project_idea_api.AdminRemoveStoreResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.RemoveStore {
		return &project_idea_api.AdminRemoveStoreResponse{
			Code:   project_idea_api.AdminRemoveStoreResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	storeItem, err := idea_dao.IdeaStoreDao.Get(ctx, req.IdeaStoreId)
	if err != nil { //记录不存在
		return &project_idea_api.AdminRemoveStoreResponse{
			Code: project_idea_api.AdminRemoveStoreResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaStoreDao.Remove(sessCtx, req.IdeaStoreId)
		if err != nil {
			return nil, err
		}
		count, err := idea_dao.IdeaStoreDao.CountByCate(sessCtx, storeItem.StoreCateId)
		if err != nil {
			return nil, err
		}
		err = idea_dao.IdeaStoreCateDao.UpdateStoreCount(sessCtx, storeItem.StoreCateId, count)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.AdminRemoveStoreResponse{
			Code: project_idea_api.AdminRemoveStoreResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminRemoveStoreResponse), nil
}
