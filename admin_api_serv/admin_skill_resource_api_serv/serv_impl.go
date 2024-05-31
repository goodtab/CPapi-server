//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_skill_resource_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas/api-server/config"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_resource_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

type SkillResourceAdminApiImpl struct {
	skill_resource_api.UnimplementedSkillResourceAdminApiServer
	adminCfg *config.AdminCfg
}

func NewSkillResourceAdminApiImpl(adminCfg *config.AdminCfg) *SkillResourceAdminApiImpl {
	return &SkillResourceAdminApiImpl{adminCfg: adminCfg}
}

func (apiImpl *SkillResourceAdminApiImpl) Add(ctx context.Context, req *skill_resource_api.AdminAddRequest) (*skill_resource_api.AdminAddResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_resource_api.AdminAddResponse{
			Code:   skill_resource_api.AdminAddResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_resource_api.AdminAddResponse{
			Code:   skill_resource_api.AdminAddResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.AddResource {
		return &skill_resource_api.AdminAddResponse{
			Code:   skill_resource_api.AdminAddResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_resource_api.AdminAddResponse{
			Code:   skill_resource_api.AdminAddResponse_CODE_NO_CATE,
			ErrMsg: "技能类别不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	resourceId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.ResourceDao.Insert(sessCtx, &skill_center_dao.ResourceInfoDbItem{
			ResourceId:   resourceId,
			CateId:       req.CateId,
			ResourceType: uint32(req.ResourceType),
			Title:        req.Title,
			LinkUrl:      req.LinkUrl,
			Weight:       req.Weight,
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		//更新分类计数器
		count, err := skill_center_dao.ResourceDao.Count(sessCtx, req.CateId)
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.CateDao.UpdateResourceCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		return &skill_resource_api.AdminAddResponse{
			Code:       skill_resource_api.AdminAddResponse_CODE_OK,
			ResourceId: resourceId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_resource_api.AdminAddResponse), nil
}

func (apiImpl *SkillResourceAdminApiImpl) Update(ctx context.Context, req *skill_resource_api.AdminUpdateRequest) (*skill_resource_api.AdminUpdateResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_resource_api.AdminUpdateResponse{
			Code:   skill_resource_api.AdminUpdateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_resource_api.AdminUpdateResponse{
			Code:   skill_resource_api.AdminUpdateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.UpdateResource {
		return &skill_resource_api.AdminUpdateResponse{
			Code:   skill_resource_api.AdminUpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.ResourceDao.Exist(ctx, req.CateId, req.ResourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_resource_api.AdminUpdateResponse{
			Code:   skill_resource_api.AdminUpdateResponse_CODE_NO_RESOURCE,
			ErrMsg: "相关资源不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.ResourceDao.Update(sessCtx, req.CateId, req.ResourceId, uint32(req.ResourceType), req.Title, req.LinkUrl, req.Weight, nowTime)
		if err != nil {
			return nil, err
		}
		return &skill_resource_api.AdminUpdateResponse{
			Code: skill_resource_api.AdminUpdateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_resource_api.AdminUpdateResponse), nil
}

func (apiImpl *SkillResourceAdminApiImpl) Remove(ctx context.Context, req *skill_resource_api.AdminRemoveRequest) (*skill_resource_api.AdminRemoveResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_resource_api.AdminRemoveResponse{
			Code:   skill_resource_api.AdminRemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_resource_api.AdminRemoveResponse{
			Code:   skill_resource_api.AdminRemoveResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.RemoveResource {
		return &skill_resource_api.AdminRemoveResponse{
			Code:   skill_resource_api.AdminRemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.ResourceDao.Exist(ctx, req.CateId, req.ResourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_resource_api.AdminRemoveResponse{
			Code: skill_resource_api.AdminRemoveResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.ResourceDao.Remove(sessCtx, req.CateId, req.ResourceId)
		if err != nil {
			return nil, err
		}
		//更新分类计数器
		count, err := skill_center_dao.ResourceDao.Count(sessCtx, req.CateId)
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.CateDao.UpdateResourceCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		return &skill_resource_api.AdminRemoveResponse{
			Code: skill_resource_api.AdminRemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_resource_api.AdminRemoveResponse), nil
}
