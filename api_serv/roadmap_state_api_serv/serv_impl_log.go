//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_state_api_serv

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/roadmap_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_state_api"
)

func (apiImpl *RoadmapStateApiImpl) ListNodeLog(ctx context.Context, req *roadmap_state_api.ListNodeLogRequest) (*roadmap_state_api.ListNodeLogResponse, error) {
	emptyList := []*roadmap_state_api.StateOpItem{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_state_api.ListNodeLogResponse{
			Code:   roadmap_state_api.ListNodeLogResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			OpList: emptyList,
		}, nil
	}
	roadmapItem, err := roadmap_dao.RoadmapInfoDao.Get(ctx, req.RoadmapId)
	if err != nil {
		return &roadmap_state_api.ListNodeLogResponse{
			Code:   roadmap_state_api.ListNodeLogResponse_CODE_NO_ROADMAP,
			ErrMsg: "路线图不存在",
			OpList: emptyList,
		}, nil
	}
	if !(roadmapItem.OwnerUserId == sessionItem.UserId || roadmapItem.PubState) {
		return &roadmap_state_api.ListNodeLogResponse{
			Code:   roadmap_state_api.ListNodeLogResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			OpList: emptyList,
		}, nil
	}
	exist, err := roadmap_dao.NodeDao.Exist(ctx, req.RoadmapId, req.NodeId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &roadmap_state_api.ListNodeLogResponse{
			Code:   roadmap_state_api.ListNodeLogResponse_CODE_NO_NODE,
			ErrMsg: "节点不存在",
			OpList: emptyList,
		}, nil
	}
	count, err := roadmap_dao.NodeOpIndexDao.Count(ctx, req.RoadmapId, req.NodeId)
	if err != nil {
		return nil, err
	}
	opIdList, err := roadmap_dao.NodeOpIndexDao.List(ctx, req.RoadmapId, req.NodeId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	opItemList, err := apiImpl.listOpItem(ctx, opIdList)
	if err != nil {
		return nil, err
	}
	return &roadmap_state_api.ListNodeLogResponse{
		Code:       roadmap_state_api.ListNodeLogResponse_CODE_OK,
		TotalCount: count,
		OpList:     opItemList,
	}, nil
}

func (apiImpl *RoadmapStateApiImpl) ListMyLog(ctx context.Context, req *roadmap_state_api.ListMyLogRequest) (*roadmap_state_api.ListMyLogResponse, error) {
	emptyList := []*roadmap_state_api.StateOpItem{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_state_api.ListMyLogResponse{
			Code:   roadmap_state_api.ListMyLogResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			OpList: emptyList,
		}, nil
	}
	count, err := roadmap_dao.UserOpIndexDao.Count(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	opIdList, err := roadmap_dao.UserOpIndexDao.List(ctx, sessionItem.UserId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	opItemList, err := apiImpl.listOpItem(ctx, opIdList)
	if err != nil {
		return nil, err
	}
	return &roadmap_state_api.ListMyLogResponse{
		Code:       roadmap_state_api.ListMyLogResponse_CODE_OK,
		TotalCount: count,
		OpList:     opItemList,
	}, nil
}

func (apiImpl *RoadmapStateApiImpl) listOpItem(ctx context.Context, opIdList []string) ([]*roadmap_state_api.StateOpItem, error) {
	opItemList, err := roadmap_dao.StateOpDao.ListById(ctx, opIdList)
	if err != nil {
		return nil, err
	}
	userIdList := []string{}
	roadmapIdList := []string{}
	nodeItemIdList := []string{}
	for _, opItem := range opItemList {
		userIdList = append(userIdList, opItem.UserId)
		roadmapIdList = append(roadmapIdList, opItem.RoadmapId)
		nodeItemIdList = append(nodeItemIdList, roadmap_dao.GenNodeItemId(opItem.RoadmapId, opItem.NodeId))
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
	//检查路线图是否存在
	existRoadmapIdList, err := roadmap_dao.RoadmapInfoDao.DistinctRoadmapId(ctx, roadmapIdList)
	if err != nil {
		return nil, err
	}
	roadmapIdMap := map[string]bool{}
	for _, roadmapId := range existRoadmapIdList {
		roadmapIdMap[roadmapId] = true
	}
	//检查节点是否存在
	existNodeItemIdList, err := roadmap_dao.NodeDao.DistinctItemId(ctx, nodeItemIdList)
	if err != nil {
		return nil, err
	}
	nodeItemIdMap := map[string]bool{}
	for _, nodeItemId := range existNodeItemIdList {
		nodeItemIdMap[nodeItemId] = true
	}

	//生成结果
	retItemList := []*roadmap_state_api.StateOpItem{}
	for _, opItem := range opItemList {
		retItem := opItem.ToStateOpItem()
		userItem, ok := userItemMap[opItem.UserId]
		if ok {
			retItem.UserDisplayName = userItem.BasicInfo.DisplayName
			retItem.UserLogoUri = userItem.BasicInfo.LogoUri
		}
		retItem.RoadmapExist = roadmapIdMap[opItem.RoadmapId]
		nodeItemId := roadmap_dao.GenNodeItemId(opItem.RoadmapId, opItem.NodeId)
		retItem.NodeExist = nodeItemIdMap[nodeItemId]
		retItemList = append(retItemList, retItem)
	}

	return retItemList, nil
}
