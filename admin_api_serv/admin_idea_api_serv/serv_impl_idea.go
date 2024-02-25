package admin_idea_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_idea_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *ProjectIdeaAdminApiImpl) CreateIdea(ctx context.Context, req *project_idea_api.AdminCreateIdeaRequest) (*project_idea_api.AdminCreateIdeaResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminCreateIdeaResponse{
			Code:   project_idea_api.AdminCreateIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminCreateIdeaResponse{
			Code:   project_idea_api.AdminCreateIdeaResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.CreateIdea {
		return &project_idea_api.AdminCreateIdeaResponse{
			Code:   project_idea_api.AdminCreateIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := idea_dao.IdeaStoreDao.Exist(ctx, req.IdeaStoreId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_idea_api.AdminCreateIdeaResponse{
			Code:   project_idea_api.AdminCreateIdeaResponse_CODE_NO_STORE,
			ErrMsg: "知识点仓库不存储",
		}, nil
	}

	ideaId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.StoreIdeaDao.Insert(sessCtx, &idea_dao.IdeaInStoreDbItem{
			IdeaId: ideaId,
			BasicInfo: idea_dao.BasicIdeaDbItem{
				Title:       req.BasicInfo.Title,
				Content:     req.BasicInfo.Content,
				KeywordList: req.BasicInfo.KeywordList,
			},
			IdeaStoreId: req.IdeaStoreId,
			TimeStamp:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		count, err := idea_dao.StoreIdeaDao.Count(sessCtx, &project_idea_api.ListIdeaParam{
			FilterByGroupOrStoreId: true,
			GroupOrStoreId:         req.IdeaStoreId,
		})
		if err != nil {
			return nil, err
		}
		err = idea_dao.IdeaStoreDao.UpdateIdeaCount(sessCtx, req.IdeaStoreId, count)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.AdminCreateIdeaResponse{
			Code:   project_idea_api.AdminCreateIdeaResponse_CODE_OK,
			IdeaId: ideaId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminCreateIdeaResponse), nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) UpdateIdea(ctx context.Context, req *project_idea_api.AdminUpdateIdeaRequest) (*project_idea_api.AdminUpdateIdeaResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminUpdateIdeaResponse{
			Code:   project_idea_api.AdminUpdateIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminUpdateIdeaResponse{
			Code:   project_idea_api.AdminUpdateIdeaResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.UpdateIdea {
		return &project_idea_api.AdminUpdateIdeaResponse{
			Code:   project_idea_api.AdminUpdateIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := idea_dao.StoreIdeaDao.Exist(ctx, req.IdeaId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_idea_api.AdminUpdateIdeaResponse{
			Code:   project_idea_api.AdminUpdateIdeaResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.StoreIdeaDao.UpdateBasicInfo(sessCtx, req.IdeaId, &idea_dao.BasicIdeaDbItem{
			Title:       req.BasicInfo.Title,
			Content:     req.BasicInfo.Content,
			KeywordList: req.BasicInfo.KeywordList,
		})
		if err != nil {
			return nil, err
		}
		return &project_idea_api.AdminUpdateIdeaResponse{
			Code: project_idea_api.AdminUpdateIdeaResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminUpdateIdeaResponse), nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) MoveIdea(ctx context.Context, req *project_idea_api.AdminMoveIdeaRequest) (*project_idea_api.AdminMoveIdeaResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminMoveIdeaResponse{
			Code:   project_idea_api.AdminMoveIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminMoveIdeaResponse{
			Code:   project_idea_api.AdminMoveIdeaResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.MoveIdea {
		return &project_idea_api.AdminMoveIdeaResponse{
			Code:   project_idea_api.AdminMoveIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	ideaItem, err := idea_dao.StoreIdeaDao.Get(ctx, req.IdeaId)
	if err != nil {
		return &project_idea_api.AdminMoveIdeaResponse{
			Code:   project_idea_api.AdminMoveIdeaResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
		}, nil
	}
	exist, err := idea_dao.IdeaStoreDao.Exist(ctx, req.IdeaStoreId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_idea_api.AdminMoveIdeaResponse{
			Code:   project_idea_api.AdminMoveIdeaResponse_CODE_NO_STORE,
			ErrMsg: "知识点仓库不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.StoreIdeaDao.UpdateIdeaStore(sessCtx, req.IdeaId, req.IdeaStoreId)
		if err != nil {
			return nil, err
		}
		{
			count, err := idea_dao.StoreIdeaDao.Count(sessCtx, &project_idea_api.ListIdeaParam{
				FilterByGroupOrStoreId: true,
				GroupOrStoreId:         ideaItem.IdeaStoreId,
			})
			if err != nil {
				return nil, err
			}
			err = idea_dao.IdeaStoreDao.UpdateIdeaCount(sessCtx, ideaItem.IdeaStoreId, count)
			if err != nil {
				return nil, err
			}
		}
		{
			count, err := idea_dao.StoreIdeaDao.Count(sessCtx, &project_idea_api.ListIdeaParam{
				FilterByGroupOrStoreId: true,
				GroupOrStoreId:         req.IdeaStoreId,
			})
			if err != nil {
				return nil, err
			}
			err = idea_dao.IdeaStoreDao.UpdateIdeaCount(sessCtx, req.IdeaStoreId, count)
			if err != nil {
				return nil, err
			}
		}
		return &project_idea_api.AdminMoveIdeaResponse{
			Code: project_idea_api.AdminMoveIdeaResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminMoveIdeaResponse), nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) RemoveIdea(ctx context.Context, req *project_idea_api.AdminRemoveIdeaRequest) (*project_idea_api.AdminRemoveIdeaResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminRemoveIdeaResponse{
			Code:   project_idea_api.AdminRemoveIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminRemoveIdeaResponse{
			Code:   project_idea_api.AdminRemoveIdeaResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.RemoveIdea {
		return &project_idea_api.AdminRemoveIdeaResponse{
			Code:   project_idea_api.AdminRemoveIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	ideaItem, err := idea_dao.StoreIdeaDao.Get(ctx, req.IdeaId)
	if err != nil { //记录不存在
		return &project_idea_api.AdminRemoveIdeaResponse{
			Code: project_idea_api.AdminRemoveIdeaResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.StoreIdeaDao.Remove(sessCtx, req.IdeaId)
		if err != nil {
			return nil, err
		}
		count, err := idea_dao.StoreIdeaDao.Count(sessCtx, &project_idea_api.ListIdeaParam{
			FilterByGroupOrStoreId: true,
			GroupOrStoreId:         ideaItem.IdeaStoreId,
		})
		if err != nil {
			return nil, err
		}
		err = idea_dao.IdeaStoreDao.UpdateIdeaCount(sessCtx, ideaItem.IdeaStoreId, count)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.AdminRemoveIdeaResponse{
			Code: project_idea_api.AdminRemoveIdeaResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_idea_api.AdminRemoveIdeaResponse), nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) ListIdea(ctx context.Context, req *project_idea_api.AdminListIdeaRequest) (*project_idea_api.AdminListIdeaResponse, error) {
	emptyList := []*project_idea_api.IdeaInStore{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminListIdeaResponse{
			Code:     project_idea_api.AdminListIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			IdeaList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminListIdeaResponse{
			Code:     project_idea_api.AdminListIdeaResponse_CODE_NOT_AUTH,
			ErrMsg:   "未授权会话",
			IdeaList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.Read {
		return &project_idea_api.AdminListIdeaResponse{
			Code:     project_idea_api.AdminListIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			IdeaList: emptyList,
		}, nil
	}
	count, err := idea_dao.StoreIdeaDao.Count(ctx, req.ListParam)
	if err != nil {
		return nil, err
	}
	ideaItemList, err := idea_dao.StoreIdeaDao.List(ctx, req.ListParam, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	ideaList := []*project_idea_api.IdeaInStore{}
	for _, ideaItem := range ideaItemList {
		ideaList = append(ideaList, ideaItem.ToIdeaInStore())
	}

	return &project_idea_api.AdminListIdeaResponse{
		Code:       project_idea_api.AdminListIdeaResponse_CODE_OK,
		TotalCount: count,
		IdeaList:   ideaList,
	}, nil
}

func (apiImpl *ProjectIdeaAdminApiImpl) GetIdea(ctx context.Context, req *project_idea_api.AdminGetIdeaRequest) (*project_idea_api.AdminGetIdeaResponse, error) {
	emptyIdea := &project_idea_api.IdeaInStore{
		BasicInfo: &project_idea_api.BasicIdea{
			KeywordList: []string{},
		},
	}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &project_idea_api.AdminGetIdeaResponse{
			Code:   project_idea_api.AdminGetIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Idea:   emptyIdea,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &project_idea_api.AdminGetIdeaResponse{
			Code:   project_idea_api.AdminGetIdeaResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
			Idea:   emptyIdea,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.IdeaStore.Read {
		return &project_idea_api.AdminGetIdeaResponse{
			Code:   project_idea_api.AdminGetIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Idea:   emptyIdea,
		}, nil
	}

	ideaItem, err := idea_dao.StoreIdeaDao.Get(ctx, req.IdeaId)
	if err != nil {
		return &project_idea_api.AdminGetIdeaResponse{
			Code:   project_idea_api.AdminGetIdeaResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
			Idea:   emptyIdea,
		}, nil
	}

	return &project_idea_api.AdminGetIdeaResponse{
		Code: project_idea_api.AdminGetIdeaResponse_CODE_OK,
		Idea: ideaItem.ToIdeaInStore(),
	}, nil
}
