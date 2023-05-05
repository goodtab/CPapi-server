package admin_bookstore_api_serv

import (
	"context"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/bookstore_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/bookstore_dao"
)

func (apiImpl *BookstoreAdminImpl) AddCate(ctx context.Context, req *bookstore_api.AdminAddCateRequest) (*bookstore_api.AdminAddCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &bookstore_api.AdminAddCateResponse{
			Code:   bookstore_api.AdminAddCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &bookstore_api.AdminAddCateResponse{
			Code:   bookstore_api.AdminAddCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.BookStore.AddCate {
		return &bookstore_api.AdminAddCateResponse{
			Code:   bookstore_api.AdminAddCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	cateId := uuid.NewString()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookstore_dao.CateDao.Insert(sessCtx, &bookstore_dao.CateInfoDbItem{
			CateId:    cateId,
			CateName:  req.CateName,
			BookCount: 0,
		})
		if err != nil {
			return nil, err
		}
		return &bookstore_api.AdminAddCateResponse{
			Code:   bookstore_api.AdminAddCateResponse_CODE_OK,
			CateId: cateId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*bookstore_api.AdminAddCateResponse), nil
}

func (apiImpl *BookstoreAdminImpl) UpdateCate(ctx context.Context, req *bookstore_api.AdminUpdateCateRequest) (*bookstore_api.AdminUpdateCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &bookstore_api.AdminUpdateCateResponse{
			Code:   bookstore_api.AdminUpdateCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &bookstore_api.AdminUpdateCateResponse{
			Code:   bookstore_api.AdminUpdateCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.BookStore.UpdateCate {
		return &bookstore_api.AdminUpdateCateResponse{
			Code:   bookstore_api.AdminUpdateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := bookstore_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &bookstore_api.AdminUpdateCateResponse{
			Code:   bookstore_api.AdminUpdateCateResponse_CODE_NO_CATE,
			ErrMsg: "书籍分类不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookstore_dao.CateDao.UpdateName(sessCtx, req.CateId, req.CateName)
		if err != nil {
			return nil, err
		}
		return &bookstore_api.AdminUpdateCateResponse{
			Code: bookstore_api.AdminUpdateCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*bookstore_api.AdminUpdateCateResponse), nil
}

func (apiImpl *BookstoreAdminImpl) RemoveCate(ctx context.Context, req *bookstore_api.AdminRemoveCateRequest) (*bookstore_api.AdminRemoveCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &bookstore_api.AdminRemoveCateResponse{
			Code:   bookstore_api.AdminRemoveCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &bookstore_api.AdminRemoveCateResponse{
			Code:   bookstore_api.AdminRemoveCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.BookStore.RemoveCate {
		return &bookstore_api.AdminRemoveCateResponse{
			Code:   bookstore_api.AdminRemoveCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := bookstore_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &bookstore_api.AdminRemoveCateResponse{
			Code:   bookstore_api.AdminRemoveCateResponse_CODE_NO_CATE,
			ErrMsg: "书籍分类不存在",
		}, nil
	}
	count, err := bookstore_dao.BookDao.Count(ctx, &bookstore_api.ListBookParam{
		FilterByCateId: true,
		CateId:         req.CateId,
	})
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return &bookstore_api.AdminRemoveCateResponse{
			Code:   bookstore_api.AdminRemoveCateResponse_CODE_HAS_BOOK,
			ErrMsg: "书籍分类中还有书籍未删除",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookstore_dao.CateDao.Remove(sessCtx, req.CateId)
		if err != nil {
			return nil, err
		}
		return &bookstore_api.AdminRemoveCateResponse{
			Code: bookstore_api.AdminRemoveCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*bookstore_api.AdminRemoveCateResponse), nil
}
