//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_resource_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_resource_api"
)

type SkillResourceApiImpl struct {
	skill_resource_api.UnimplementedSkillResourceApiServer
}

func (apiImpl *SkillResourceApiImpl) List(ctx context.Context, req *skill_resource_api.ListRequest) (*skill_resource_api.ListResponse, error) {
	emptyList := []*skill_resource_api.ResourceInfo{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_resource_api.ListResponse{
			Code:         skill_resource_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			ResourceList: emptyList,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return &skill_resource_api.ListResponse{
			Code:         skill_resource_api.ListResponse_CODE_NO_CATE,
			ErrMsg:       "技能类别不存在",
			ResourceList: emptyList,
		}, nil
	}

	resourceItemList, err := skill_center_dao.ResourceDao.List(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	resourceList := []*skill_resource_api.ResourceInfo{}
	for _, resourceItem := range resourceItemList {
		resource := resourceItem.ToResourceInfo()
		resource.CateName = cateItem.CateName
		resourceList = append(resourceList, resource)
	}
	return &skill_resource_api.ListResponse{
		Code:         skill_resource_api.ListResponse_CODE_OK,
		ResourceList: resourceList,
	}, nil
}

func (apiImpl *SkillResourceApiImpl) Get(ctx context.Context, req *skill_resource_api.GetRequest) (*skill_resource_api.GetResponse, error) {
	emptyInfo := &skill_resource_api.ResourceInfo{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_resource_api.GetResponse{
			Code:     skill_resource_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			Resource: emptyInfo,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return &skill_resource_api.GetResponse{
			Code:     skill_resource_api.GetResponse_CODE_NO_CATE,
			ErrMsg:   "技能类别不存在",
			Resource: emptyInfo,
		}, nil
	}

	resourceItem, err := skill_center_dao.ResourceDao.Get(ctx, req.CateId, req.ResourceId)
	if err != nil {
		return &skill_resource_api.GetResponse{
			Code:     skill_resource_api.GetResponse_CODE_NO_RESOURCE,
			ErrMsg:   "技能资源不存在",
			Resource: emptyInfo,
		}, nil
	}
	resource := resourceItem.ToResourceInfo()
	resource.CateName = cateItem.CateName

	return &skill_resource_api.GetResponse{
		Code:     skill_resource_api.GetResponse_CODE_OK,
		Resource: resource,
	}, nil
}
