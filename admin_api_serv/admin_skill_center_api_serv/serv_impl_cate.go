//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_skill_center_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_center_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *SkillCenterAdminApiImpl) CreateSkillCate(ctx context.Context, req *skill_center_api.AdminCreateSkillCateRequest) (*skill_center_api.AdminCreateSkillCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminCreateSkillCateResponse{
			Code:   skill_center_api.AdminCreateSkillCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminCreateSkillCateResponse{
			Code:   skill_center_api.AdminCreateSkillCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.CreateCate {
		return &skill_center_api.AdminCreateSkillCateResponse{
			Code:   skill_center_api.AdminCreateSkillCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	cateId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := skill_center_dao.CateDao.Insert(sessCtx, &skill_center_dao.SkillCateInfoDbItem{
			CateId:        cateId,
			CateName:      req.CateName,
			Weight:        req.Weight,
			Publish:       false,
			FolderCount:   0,
			PointCount:    0,
			ResourceCount: 0,
			CreateTime:    nowTime,
			UpdateTime:    nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminCreateSkillCateResponse{
			Code:   skill_center_api.AdminCreateSkillCateResponse_CODE_OK,
			CateId: cateId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminCreateSkillCateResponse), nil
}

func (apiImpl *SkillCenterAdminApiImpl) UpdateSkillCate(ctx context.Context, req *skill_center_api.AdminUpdateSkillCateRequest) (*skill_center_api.AdminUpdateSkillCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminUpdateSkillCateResponse{
			Code:   skill_center_api.AdminUpdateSkillCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminUpdateSkillCateResponse{
			Code:   skill_center_api.AdminUpdateSkillCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.UpdateCate {
		return &skill_center_api.AdminUpdateSkillCateResponse{
			Code:   skill_center_api.AdminUpdateSkillCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminUpdateSkillCateResponse{
			Code:   skill_center_api.AdminUpdateSkillCateResponse_CODE_NO_CATE,
			ErrMsg: "技能类别不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.CateDao.Update(sessCtx, req.CateId, req.CateName, req.Weight, req.Publish, nowTime)
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminUpdateSkillCateResponse{
			Code: skill_center_api.AdminUpdateSkillCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminUpdateSkillCateResponse), nil
}

func (apiImpl *SkillCenterAdminApiImpl) RemoveSkillCate(ctx context.Context, req *skill_center_api.AdminRemoveSkillCateRequest) (*skill_center_api.AdminRemoveSkillCateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminRemoveSkillCateResponse{
			Code:   skill_center_api.AdminRemoveSkillCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminRemoveSkillCateResponse{
			Code:   skill_center_api.AdminRemoveSkillCateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.RemoveCate {
		return &skill_center_api.AdminRemoveSkillCateResponse{
			Code:   skill_center_api.AdminRemoveSkillCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil { //记录不存在
		return &skill_center_api.AdminRemoveSkillCateResponse{
			Code: skill_center_api.AdminRemoveSkillCateResponse_CODE_OK,
		}, nil
	}
	if cateItem.FolderCount > 0 || cateItem.PointCount > 0 || cateItem.ResourceCount > 0 || cateItem.QuestionCount > 0 {
		return &skill_center_api.AdminRemoveSkillCateResponse{
			Code:   skill_center_api.AdminRemoveSkillCateResponse_CODE_HAS_SUB_ITEM,
			ErrMsg: "包含目录,技能点或学习资源",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.CateDao.Remove(sessCtx, req.CateId)
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminRemoveSkillCateResponse{
			Code: skill_center_api.AdminRemoveSkillCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminRemoveSkillCateResponse), nil
}
