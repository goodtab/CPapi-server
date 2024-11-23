//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_roadmap_link_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas-org/api-server/config"
	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/roadmap_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_link_api"
	"go.mongodb.org/mongo-driver/mongo"
)

type RoadmapLinkAdminApiImpl struct {
	roadmap_link_api.UnimplementedRoadmapLinkAdminApiServer
	adminCfg *config.AdminCfg
}

func NewRoadmapLinkAdminApiImpl(adminCfg *config.AdminCfg) *RoadmapLinkAdminApiImpl {
	return &RoadmapLinkAdminApiImpl{adminCfg: adminCfg}
}

func (apiImpl *RoadmapLinkAdminApiImpl) ListLink(ctx context.Context, req *roadmap_link_api.AdminListLinkRequest) (*roadmap_link_api.AdminListLinkResponse, error) {
	emptyList := []*roadmap_link_api.RoadmapLinkInfo{}

	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_link_api.AdminListLinkResponse{
			Code:     roadmap_link_api.AdminListLinkResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			LinkList: emptyList,
		}, nil
	}
	if !adminSess.AuthOk {
		return &roadmap_link_api.AdminListLinkResponse{
			Code:     roadmap_link_api.AdminListLinkResponse_CODE_NOT_AUTH,
			ErrMsg:   "未授权会话",
			LinkList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.RoadmapPerm.Read {
		return &roadmap_link_api.AdminListLinkResponse{
			Code:     roadmap_link_api.AdminListLinkResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			LinkList: emptyList,
		}, nil
	}

	listParam := &roadmap_dao.ListLinkParam{
		FilterByRoadmapId: req.FilterByRoadmapId,
		RoadmapId:         req.RoadmapId,
		FilterByNodeId:    req.FilterByNodeId,
		NodeId:            req.NodeId,
		FilterByLinkState: req.FilterByLinkState,
		LinkState:         req.LinkState,
	}

	count, err := roadmap_dao.RoadmapLinkDao.Count(ctx, listParam)
	if err != nil {
		return nil, err
	}
	linkItemList, err := roadmap_dao.RoadmapLinkDao.List(ctx, listParam, int64(req.Offset), int64(req.Limit), false)
	if err != nil {
		return nil, err
	}

	userIdList := []string{}
	roadmapIdList := []string{}
	nodeItemIdList := []string{}
	for _, linkItem := range linkItemList {
		userIdList = append(userIdList, linkItem.OwnerUserId)
		roadmapIdList = append(roadmapIdList, linkItem.RoadmapId)
		nodeItemId := roadmap_dao.GenNodeItemId(linkItem.RoadmapId, linkItem.NodeId)
		nodeItemIdList = append(nodeItemIdList, nodeItemId)
	}
	//获取用户信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//获取路线图和节点信息
	roadmapItemList, err := roadmap_dao.RoadmapInfoDao.ListById(ctx, roadmapIdList)
	if err != nil {
		return nil, err
	}
	roadmapItmMap := map[string]*roadmap_dao.RoadmapInfoDbItem{}
	for _, roadmapItem := range roadmapItemList {
		roadmapItmMap[roadmapItem.RoadmapId] = roadmapItem
	}
	nodeItemList, err := roadmap_dao.NodeDao.ListById(ctx, nodeItemIdList)
	if err != nil {
		return nil, err
	}
	nodeItemMap := map[string]*roadmap_dao.NodeInfoDbItem{}
	for _, nodeItem := range nodeItemList {
		nodeItemMap[nodeItem.ItemId] = nodeItem
	}

	//生成结果
	linkList := []*roadmap_link_api.RoadmapLinkInfo{}
	for _, linkItem := range linkItemList {
		link := linkItem.ToRoadmapLinkInfo()
		userItem, ok := userItemMap[linkItem.OwnerUserId]
		if ok {
			link.OwnerUserDisplayName = userItem.BasicInfo.DisplayName
			link.OwnerUserLogoUri = userItem.BasicInfo.LogoUri
		}

		roadmapItem, ok := roadmapItmMap[linkItem.RoadmapId]
		if ok {
			link.CanAccessRoadmap = roadmapItem.PubState
			link.RoadmapTitle = roadmapItem.BasicInfo.Title
		}
		nodeItemId := roadmap_dao.GenNodeItemId(linkItem.RoadmapId, linkItem.NodeId)
		nodeItem, ok := nodeItemMap[nodeItemId]
		if ok && nodeItem.BasicInfo.TopicData != nil {
			link.NodeTitle = nodeItem.BasicInfo.TopicData.Title
		}
		linkList = append(linkList, link)
	}

	return &roadmap_link_api.AdminListLinkResponse{
		Code:       roadmap_link_api.AdminListLinkResponse_CODE_OK,
		TotalCount: count,
		LinkList:   linkList,
	}, nil

}

func (apiImpl *RoadmapLinkAdminApiImpl) SetState(ctx context.Context, req *roadmap_link_api.AdminSetStateRequest) (*roadmap_link_api.AdminSetStateResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_link_api.AdminSetStateResponse{
			Code:   roadmap_link_api.AdminSetStateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &roadmap_link_api.AdminSetStateResponse{
			Code:   roadmap_link_api.AdminSetStateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.RoadmapPerm.SetLinkState {
		return &roadmap_link_api.AdminSetStateResponse{
			Code:   roadmap_link_api.AdminSetStateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := roadmap_dao.RoadmapLinkDao.Exist(ctx, req.LinkId, req.RoadmapId, req.NodeId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &roadmap_link_api.AdminSetStateResponse{
			Code:   roadmap_link_api.AdminSetStateResponse_CODE_NO_LINK,
			ErrMsg: "节点连接不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = roadmap_dao.RoadmapLinkDao.UpdateLinkState(sessCtx, req.LinkId, req.RoadmapId, req.NodeId, uint32(req.LinkState))
		if err != nil {
			return nil, err
		}
		err = roadmap_dao.UserLinkDao.UpdateLinkState(sessCtx, req.LinkId, req.RoadmapId, req.NodeId, uint32(req.LinkState))
		if err != nil {
			return nil, err
		}
		//统计未审核链接数量
		count, err := roadmap_dao.RoadmapLinkDao.Count(sessCtx, &roadmap_dao.ListLinkParam{
			FilterByRoadmapId: true,
			RoadmapId:         req.RoadmapId,
			FilterByNodeId:    false,
			NodeId:            "",
			FilterByLinkState: true,
			LinkState:         roadmap_link_api.ROADMAP_LINK_STATE_ROADMAP_LINK_IN_APPLY,
		})
		if err != nil {
			return nil, err
		}
		err = roadmap_dao.RoadmapInfoDao.SetApplyLinkCount(sessCtx, req.RoadmapId, count)
		if err != nil {
			return nil, err
		}
		return &roadmap_link_api.AdminSetStateResponse{
			Code: roadmap_link_api.AdminSetStateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*roadmap_link_api.AdminSetStateResponse), nil
}
