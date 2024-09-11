//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_idea_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/idea_store_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *IdeaStoreAdminApiImpl) CreateStoreCate(ctx context.Context, req *idea_store_api.AdminCreateStoreCateRequest) (*idea_store_api.AdminCreateStoreCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &idea_store_api.AdminCreateStoreCateResponse{
			Code:   idea_store_api.AdminCreateStoreCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &idea_store_api.AdminCreateStoreCateResponse{
			Code:   idea_store_api.AdminCreateStoreCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.IdeaStorePerm.CreateStoreCate {
		return &idea_store_api.AdminCreateStoreCateResponse{
			Code:   idea_store_api.AdminCreateStoreCateResponse_CODE_NO_PERMISSION,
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
		return &idea_store_api.AdminCreateStoreCateResponse{
			Code:        idea_store_api.AdminCreateStoreCateResponse_CODE_OK,
			StoreCateId: storeCateId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*idea_store_api.AdminCreateStoreCateResponse), nil
}

func (apiImpl *IdeaStoreAdminApiImpl) UpdateStoreCate(ctx context.Context, req *idea_store_api.AdminUpdateStoreCateRequest) (*idea_store_api.AdminUpdateStoreCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &idea_store_api.AdminUpdateStoreCateResponse{
			Code:   idea_store_api.AdminUpdateStoreCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &idea_store_api.AdminUpdateStoreCateResponse{
			Code:   idea_store_api.AdminUpdateStoreCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.IdeaStorePerm.UpdateStoreCate {
		return &idea_store_api.AdminUpdateStoreCateResponse{
			Code:   idea_store_api.AdminUpdateStoreCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := idea_dao.IdeaStoreCateDao.Exist(ctx, req.StoreCateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &idea_store_api.AdminUpdateStoreCateResponse{
			Code:   idea_store_api.AdminUpdateStoreCateResponse_CODE_NO_STORE_CATE,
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
		return &idea_store_api.AdminUpdateStoreCateResponse{
			Code: idea_store_api.AdminUpdateStoreCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*idea_store_api.AdminUpdateStoreCateResponse), nil
}

func (apiImpl *IdeaStoreAdminApiImpl) RemoveStoreCate(ctx context.Context, req *idea_store_api.AdminRemoveStoreCateRequest) (*idea_store_api.AdminRemoveStoreCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &idea_store_api.AdminRemoveStoreCateResponse{
			Code:   idea_store_api.AdminRemoveStoreCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &idea_store_api.AdminRemoveStoreCateResponse{
			Code:   idea_store_api.AdminRemoveStoreCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.IdeaStorePerm.RemoveStoreCate {
		return &idea_store_api.AdminRemoveStoreCateResponse{
			Code:   idea_store_api.AdminRemoveStoreCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	cateItem, err := idea_dao.IdeaStoreCateDao.Get(ctx, req.StoreCateId)
	if err != nil { //记录不存在
		return &idea_store_api.AdminRemoveStoreCateResponse{
			Code: idea_store_api.AdminRemoveStoreCateResponse_CODE_OK,
		}, nil
	}
	if cateItem.StoreCount > 0 {
		return &idea_store_api.AdminRemoveStoreCateResponse{
			Code:   idea_store_api.AdminRemoveStoreCateResponse_CODE_HAS_STORE,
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
		return &idea_store_api.AdminRemoveStoreCateResponse{
			Code: idea_store_api.AdminRemoveStoreCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*idea_store_api.AdminRemoveStoreCateResponse), nil
}
