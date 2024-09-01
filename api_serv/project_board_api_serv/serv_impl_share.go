//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_board_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao/project_board_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_board_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
)

func (apiImpl *ProjectBoardApiImpl) ListNodeByShare(ctx context.Context, req *project_board_api.ListNodeByShareRequest) (*project_board_api.ListNodeByShareResponse, error) {
	emptyList := []*project_board_api.Node{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_board_api.ListNodeByShareResponse{
			Code:     project_board_api.ListNodeByShareResponse_CODE_WRONG_SECRET,
			ErrMsg:   "错误的访问密钥",
			NodeList: emptyList,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_board_api.ListNodeByShareResponse{
			Code:     project_board_api.ListNodeByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg:   "分享已过期",
			NodeList: emptyList,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_BOARD) {
		return &project_board_api.ListNodeByShareResponse{
			Code:     project_board_api.ListNodeByShareResponse_CODE_WRONG_TARGET,
			ErrMsg:   "错误的分享目标",
			NodeList: emptyList,
		}, nil
	}
	//检查目标是否存在
	exist, err := project_entry_dao.EntryDao.Exist(ctx, shareItem.TargetId, shareItem.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_board_api.ListNodeByShareResponse{
			Code:     project_board_api.ListNodeByShareResponse_CODE_NO_TARGET,
			ErrMsg:   "分享目标不存在",
			NodeList: emptyList,
		}, nil
	}

	nodeItemList, err := project_board_dao.NodeDao.List(ctx, shareItem.ProjectId, shareItem.TargetId)
	if err != nil {
		return nil, err
	}
	//生成结果
	nodeList := []*project_board_api.Node{}
	for _, nodeItem := range nodeItemList {
		node := nodeItem.ToNode()
		node.InEdit = false
		nodeList = append(nodeList, node)
	}

	return &project_board_api.ListNodeByShareResponse{
		Code:     project_board_api.ListNodeByShareResponse_CODE_OK,
		NodeList: nodeList,
	}, nil
}
func (apiImpl *ProjectBoardApiImpl) ListEdgeByShare(ctx context.Context, req *project_board_api.ListEdgeByShareRequest) (*project_board_api.ListEdgeByShareResponse, error) {
	emptyList := []*project_board_api.Edge{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_board_api.ListEdgeByShareResponse{
			Code:     project_board_api.ListEdgeByShareResponse_CODE_WRONG_SECRET,
			ErrMsg:   "错误的访问密钥",
			EdgeList: emptyList,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_board_api.ListEdgeByShareResponse{
			Code:     project_board_api.ListEdgeByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg:   "分享已过期",
			EdgeList: emptyList,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_BOARD) {
		return &project_board_api.ListEdgeByShareResponse{
			Code:     project_board_api.ListEdgeByShareResponse_CODE_WRONG_TARGET,
			ErrMsg:   "错误的分享目标",
			EdgeList: emptyList,
		}, nil
	}
	//检查目标是否存在
	exist, err := project_entry_dao.EntryDao.Exist(ctx, shareItem.TargetId, shareItem.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_board_api.ListEdgeByShareResponse{
			Code:     project_board_api.ListEdgeByShareResponse_CODE_NO_TARGET,
			ErrMsg:   "分享目标不存在",
			EdgeList: emptyList,
		}, nil
	}

	edgeItemList, err := project_board_dao.EdgeDao.List(ctx, shareItem.ProjectId, shareItem.TargetId)
	if err != nil {
		return nil, err
	}

	edgeList := []*project_board_api.Edge{}
	for _, edgeItem := range edgeItemList {
		edgeList = append(edgeList, edgeItem.ToEdge())
	}

	return &project_board_api.ListEdgeByShareResponse{
		Code:     project_board_api.ListEdgeByShareResponse_CODE_OK,
		EdgeList: edgeList,
	}, nil
}
