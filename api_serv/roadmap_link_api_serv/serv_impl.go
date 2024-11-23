//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_link_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/roadmap_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_content_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_link_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

type RoadmapLinkApiImpl struct {
	roadmap_link_api.UnimplementedRoadmapLinkApiServer
}

func (apiImpl *RoadmapLinkApiImpl) Add(ctx context.Context, req *roadmap_link_api.AddRequest) (*roadmap_link_api.AddResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_link_api.AddResponse{
			Code:   roadmap_link_api.AddResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	roadmapItem, err := roadmap_dao.RoadmapInfoDao.Get(ctx, req.RoadmapId)
	if err != nil {
		return &roadmap_link_api.AddResponse{
			Code:   roadmap_link_api.AddResponse_CODE_NO_ROADMAP,
			ErrMsg: "路线图不存在",
		}, nil
	}
	if !roadmapItem.PubState {
		return &roadmap_link_api.AddResponse{
			Code:   roadmap_link_api.AddResponse_CODE_NO_PERMISSION,
			ErrMsg: "路线图未发布",
		}, nil
	}

	nodeItem, err := roadmap_dao.NodeDao.Get(ctx, req.RoadmapId, req.NodeId)
	if err != nil {
		return &roadmap_link_api.AddResponse{
			Code:   roadmap_link_api.AddResponse_CODE_NO_NODE,
			ErrMsg: "节点不存在",
		}, nil
	}
	if nodeItem.BasicInfo.NodeType != uint32(roadmap_content_api.NODE_TYPE_NODE_SUB_TOPIC) {
		return &roadmap_link_api.AddResponse{
			Code:   roadmap_link_api.AddResponse_CODE_NO_PERMISSION,
			ErrMsg: "节点类型不匹配",
		}, nil
	}

	linkId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		linkItem := &roadmap_dao.RoadmapLinkInfoDbItem{
			LinkId: linkId,
			BasicInfo: roadmap_dao.BasicRoadmapLinkInfoDbItem{
				LinkType: uint32(req.BasicInfo.LinkType),
				Title:    req.BasicInfo.Title,
				Url:      req.BasicInfo.Url,
			},
			RoadmapId:   req.RoadmapId,
			NodeId:      req.NodeId,
			TimeStamp:   nowTime,
			LinkState:   uint32(roadmap_link_api.ROADMAP_LINK_STATE_ROADMAP_LINK_IN_APPLY),
			AccessCount: 0,
			OwnerUserId: sessionItem.UserId,
		}
		err = roadmap_dao.RoadmapLinkDao.Insert(sessCtx, linkItem)
		if err != nil {
			return nil, err
		}
		err = roadmap_dao.UserLinkDao.Insert(sessCtx, linkItem)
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

		return &roadmap_link_api.AddResponse{
			Code:   roadmap_link_api.AddResponse_CODE_OK,
			LinkId: linkId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*roadmap_link_api.AddResponse), nil
}

func (apiImpl *RoadmapLinkApiImpl) ListPass(ctx context.Context, req *roadmap_link_api.ListPassRequest) (*roadmap_link_api.ListPassResponse, error) {
	emptyList := []*roadmap_link_api.RoadmapLinkInfo{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_link_api.ListPassResponse{
			Code:     roadmap_link_api.ListPassResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			LinkList: emptyList,
		}, nil
	}
	roadmapItem, err := roadmap_dao.RoadmapInfoDao.Get(ctx, req.RoadmapId)
	if err != nil {
		return &roadmap_link_api.ListPassResponse{
			Code:     roadmap_link_api.ListPassResponse_CODE_NO_ROADMAP,
			ErrMsg:   "路线图不存在",
			LinkList: emptyList,
		}, nil
	}
	if !roadmapItem.PubState {
		return &roadmap_link_api.ListPassResponse{
			Code:     roadmap_link_api.ListPassResponse_CODE_NO_PERMISSION,
			ErrMsg:   "路线图未发布",
			LinkList: emptyList,
		}, nil
	}

	nodeItem, err := roadmap_dao.NodeDao.Get(ctx, req.RoadmapId, req.NodeId)
	if err != nil {
		return &roadmap_link_api.ListPassResponse{
			Code:     roadmap_link_api.ListPassResponse_CODE_NO_NODE,
			ErrMsg:   "节点不存在",
			LinkList: emptyList,
		}, nil
	}
	if nodeItem.BasicInfo.NodeType != uint32(roadmap_content_api.NODE_TYPE_NODE_SUB_TOPIC) {
		return &roadmap_link_api.ListPassResponse{
			Code:     roadmap_link_api.ListPassResponse_CODE_NO_PERMISSION,
			ErrMsg:   "节点类型不匹配",
			LinkList: emptyList,
		}, nil
	}

	listParam := &roadmap_dao.ListLinkParam{
		FilterByRoadmapId: true,
		RoadmapId:         req.RoadmapId,
		FilterByNodeId:    true,
		NodeId:            req.NodeId,
		FilterByLinkState: true,
		LinkState:         roadmap_link_api.ROADMAP_LINK_STATE_ROADMAP_LINK_PASS,
	}

	count, err := roadmap_dao.RoadmapLinkDao.Count(ctx, listParam)
	if err != nil {
		return nil, err
	}
	linkItemList, err := roadmap_dao.RoadmapLinkDao.List(ctx, listParam, int64(req.Offset), int64(req.Limit), true)
	if err != nil {
		return nil, err
	}
	//获取用户信息
	userIdList := []string{}
	for _, linkItem := range linkItemList {
		userIdList = append(userIdList, linkItem.OwnerUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//生成结果
	linkList := []*roadmap_link_api.RoadmapLinkInfo{}
	for _, linkItem := range linkItemList {
		link := linkItem.ToRoadmapLinkInfo()
		link.CanAccessRoadmap = true
		link.RoadmapTitle = roadmapItem.BasicInfo.Title
		if nodeItem.BasicInfo.TopicData != nil {
			link.NodeTitle = nodeItem.BasicInfo.TopicData.Title
		}
		userItem, ok := userItemMap[linkItem.OwnerUserId]
		if ok {
			link.OwnerUserDisplayName = userItem.BasicInfo.DisplayName
			link.OwnerUserLogoUri = userItem.BasicInfo.LogoUri
		}
		linkList = append(linkList, link)
	}

	return &roadmap_link_api.ListPassResponse{
		Code:       roadmap_link_api.ListPassResponse_CODE_OK,
		TotalCount: count,
		LinkList:   linkList,
	}, nil
}

func (apiImpl *RoadmapLinkApiImpl) ListMy(ctx context.Context, req *roadmap_link_api.ListMyRequest) (*roadmap_link_api.ListMyResponse, error) {
	emptyList := []*roadmap_link_api.RoadmapLinkInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_link_api.ListMyResponse{
			Code:     roadmap_link_api.ListMyResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			LinkList: emptyList,
		}, nil
	}
	if req.FilterByNodeId {
		roadmapItem, err := roadmap_dao.RoadmapInfoDao.Get(ctx, req.RoadmapId)
		if err != nil {
			return &roadmap_link_api.ListMyResponse{
				Code:     roadmap_link_api.ListMyResponse_CODE_NO_ROADMAP,
				ErrMsg:   "路线图不存在",
				LinkList: emptyList,
			}, nil
		}
		if !roadmapItem.PubState {
			return &roadmap_link_api.ListMyResponse{
				Code:     roadmap_link_api.ListMyResponse_CODE_NO_PERMISSION,
				ErrMsg:   "路线图未发布",
				LinkList: emptyList,
			}, nil
		}

		nodeItem, err := roadmap_dao.NodeDao.Get(ctx, req.RoadmapId, req.NodeId)
		if err != nil {
			return &roadmap_link_api.ListMyResponse{
				Code:     roadmap_link_api.ListMyResponse_CODE_NO_NODE,
				ErrMsg:   "节点不存在",
				LinkList: emptyList,
			}, nil
		}
		if nodeItem.BasicInfo.NodeType != uint32(roadmap_content_api.NODE_TYPE_NODE_SUB_TOPIC) {
			return &roadmap_link_api.ListMyResponse{
				Code:     roadmap_link_api.ListMyResponse_CODE_NO_PERMISSION,
				ErrMsg:   "节点类型不匹配",
				LinkList: emptyList,
			}, nil
		}
	}

	listParam := &roadmap_dao.ListLinkParam{
		FilterByRoadmapId: req.FilterByNodeId,
		RoadmapId:         req.RoadmapId,
		FilterByNodeId:    req.FilterByNodeId,
		NodeId:            req.NodeId,
		FilterByLinkState: req.FilterByLinkState,
		LinkState:         roadmap_link_api.ROADMAP_LINK_STATE_ROADMAP_LINK_PASS,
	}

	count, err := roadmap_dao.UserLinkDao.Count(ctx, listParam, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	linkItemList, err := roadmap_dao.UserLinkDao.List(ctx, listParam, sessionItem.UserId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//获取路线图和节点信息
	roadmapIdList := []string{}
	nodeItemIdList := []string{}
	for _, linkItem := range linkItemList {
		roadmapIdList = append(roadmapIdList, linkItem.RoadmapId)
		nodeItemId := roadmap_dao.GenNodeItemId(linkItem.RoadmapId, linkItem.NodeId)
		nodeItemIdList = append(nodeItemIdList, nodeItemId)
	}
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
		link.OwnerUserDisplayName = sessionItem.DisplayName
		link.OwnerUserLogoUri = sessionItem.LogoUri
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
	return &roadmap_link_api.ListMyResponse{
		Code:       roadmap_link_api.ListMyResponse_CODE_OK,
		TotalCount: count,
		LinkList:   linkList,
	}, nil
}

func (apiImpl *RoadmapLinkApiImpl) Remove(ctx context.Context, req *roadmap_link_api.RemoveRequest) (*roadmap_link_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_link_api.RemoveResponse{
			Code:   roadmap_link_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	exist, err := roadmap_dao.UserLinkDao.Exist(ctx, req.LinkId, req.RoadmapId, req.NodeId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &roadmap_link_api.RemoveResponse{
			Code: roadmap_link_api.RemoveResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = roadmap_dao.RoadmapLinkDao.Remove(sessCtx, req.LinkId, req.RoadmapId, req.NodeId)
		if err != nil {
			return nil, err
		}
		err = roadmap_dao.UserLinkDao.Remove(sessCtx, req.LinkId, req.RoadmapId, req.NodeId)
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
		return &roadmap_link_api.RemoveResponse{
			Code: roadmap_link_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*roadmap_link_api.RemoveResponse), nil
}

func (apiImpl *RoadmapLinkApiImpl) Access(ctx context.Context, req *roadmap_link_api.AccessRequest) (*roadmap_link_api.AccessResponse, error) {
	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &roadmap_link_api.AccessResponse{
			Code:   roadmap_link_api.AccessResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = roadmap_dao.RoadmapLinkDao.IncAccessCount(sessCtx, req.LinkId, req.RoadmapId, req.NodeId)
		if err != nil {
			return nil, err
		}
		err = roadmap_dao.UserLinkDao.IncAccessCount(sessCtx, req.LinkId, req.RoadmapId, req.NodeId)
		if err != nil {
			return nil, err
		}
		return &roadmap_link_api.AccessResponse{
			Code: roadmap_link_api.AccessResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*roadmap_link_api.AccessResponse), nil
}
