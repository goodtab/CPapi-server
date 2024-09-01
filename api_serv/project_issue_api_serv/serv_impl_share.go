//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_issue_api_serv

import (
	"context"
	"math"
	"strings"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao/issue_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_board_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_doc_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/requirement_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_board_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_issue_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
)

func (apiImpl *ProjectIssueApiImpl) GetByShare(ctx context.Context, req *project_issue_api.GetByShareRequest) (*project_issue_api.GetByShareResponse, error) {
	emptyInfo := &project_issue_api.IssueInfo{
		BasicInfo: &project_issue_api.BasicIssueInfo{},
		ExtraInfo: &project_issue_api.IssueInfo_ExtraTaskInfo{
			ExtraTaskInfo: &project_issue_api.ExtraTaskInfo{},
		},
		UserIssuePerm: &project_issue_api.UserIssuePerm{
			NextStateList: []project_issue_api.ISSUE_STATE{},
		},
		WatchUserList: []*project_issue_api.WatchUser{},
	}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_issue_api.GetByShareResponse{
			Code:   project_issue_api.GetByShareResponse_CODE_WRONG_SECRET,
			ErrMsg: "错误的访问密钥",
			Info:   emptyInfo,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_issue_api.GetByShareResponse{
			Code:   project_issue_api.GetByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg: "分享已过期",
			Info:   emptyInfo,
		}, nil
	}
	if !(shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_TASK) || shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_BUG)) {
		return &project_issue_api.GetByShareResponse{
			Code:   project_issue_api.GetByShareResponse_CODE_WRONG_TARGET,
			ErrMsg: "错误的分享目标",
			Info:   emptyInfo,
		}, nil
	}

	issueItem, err := issue_dao.IssueDao.Get(ctx, shareItem.ProjectId, shareItem.TargetId)
	if err != nil {
		return &project_issue_api.GetByShareResponse{
			Code:   project_issue_api.GetByShareResponse_CODE_NO_TARGET,
			ErrMsg: "分享目标不存在",
			Info:   emptyInfo,
		}, nil
	}
	infoList, err := apiImpl.listIssue(ctx, nil, &project_dao.ProjectInfoDbItem{
		ProjectId: shareItem.ProjectId,
	}, nil, []*issue_dao.IssueInfoDbItem{issueItem})
	if err != nil {
		return nil, err
	}
	if len(infoList) != 1 {
		return &project_issue_api.GetByShareResponse{
			Code:   project_issue_api.GetByShareResponse_CODE_NO_TARGET,
			ErrMsg: "分享目标不存在",
			Info:   emptyInfo,
		}, nil
	}

	return &project_issue_api.GetByShareResponse{
		Code: project_issue_api.GetByShareResponse_CODE_OK,
		Info: infoList[0],
	}, nil
}

// linksaas://comment/Bw7wmBwlhak0YeRj0wyhf
func (apiImpl *ProjectIssueApiImpl) ListByShare(ctx context.Context, req *project_issue_api.ListByShareRequest) (*project_issue_api.ListByShareResponse, error) {
	emptyList := []*project_issue_api.IssueInfo{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_issue_api.ListByShareResponse{
			Code:     project_issue_api.ListByShareResponse_CODE_WRONG_SECRET,
			ErrMsg:   "错误的访问密钥",
			InfoList: emptyList,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_issue_api.ListByShareResponse{
			Code:     project_issue_api.ListByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg:   "分享已过期",
			InfoList: emptyList,
		}, nil
	}
	issueItemList := []*issue_dao.IssueInfoDbItem{}

	if shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_WORK_PLAN) {
		tmpItemList, err := issue_dao.IssueDao.List(ctx, shareItem.ProjectId, &project_issue_api.ListParam{
			FilterBySpritId: true,
			SpritIdList:     []string{shareItem.TargetId},
		},
			[]string{}, project_issue_api.SORT_KEY_SORT_KEY_UPDATE_TIME, project_issue_api.SORT_TYPE_SORT_TYPE_DSC, 0, math.MaxInt64)
		if err != nil {
			return nil, err
		}
		issueItemList = append(issueItemList, tmpItemList...)
	} else if shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_REQUIRE_MENT) {
		linkItemList, err := requirement_dao.LinkIssueInfoDao.List(ctx, shareItem.ProjectId, shareItem.TargetId)
		if err != nil {
			return nil, err
		}
		issueIdList := []string{}
		for _, linkItem := range linkItemList {
			issueIdList = append(issueIdList, linkItem.IssueId)
		}
		tmpItemList, err := issue_dao.IssueDao.ListById(ctx, shareItem.ProjectId, issueIdList)
		if err != nil {
			return nil, err
		}
		issueItemList = append(issueItemList, tmpItemList...)
	} else if shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_BOARD) {
		nodeItemList, err := project_board_dao.NodeDao.List(ctx, shareItem.ProjectId, shareItem.TargetId)
		if err != nil {
			return nil, err
		}
		issueIdList := []string{}
		for _, nodeItem := range nodeItemList {
			if nodeItem.NodeType == uint32(project_board_api.NODE_TYPE_NODE_TYPE_REF) {
				if nodeItem.NodeRefData != nil &&
					(nodeItem.NodeRefData.RefType == uint32(project_board_api.NODE_REF_TYPE_NODE_REF_TYPE_TASK) || nodeItem.NodeRefData.RefType == uint32(project_board_api.NODE_REF_TYPE_NODE_REF_TYPE_BUG)) {
					issueIdList = append(issueIdList, nodeItem.NodeRefData.RefTargetId)
				}
			}
		}
		tmpItemList, err := issue_dao.IssueDao.ListById(ctx, shareItem.ProjectId, issueIdList)
		if err != nil {
			return nil, err
		}
		issueItemList = append(issueItemList, tmpItemList...)
	} else {
		return &project_issue_api.ListByShareResponse{
			Code:     project_issue_api.ListByShareResponse_CODE_WRONG_TARGET,
			ErrMsg:   "错误的目标类型",
			InfoList: emptyList,
		}, nil
	}

	infoList, err := apiImpl.listIssue(ctx, nil, &project_dao.ProjectInfoDbItem{
		ProjectId: shareItem.ProjectId,
	}, nil, issueItemList)
	if err != nil {
		return nil, err
	}

	return &project_issue_api.ListByShareResponse{
		Code:     project_issue_api.ListByShareResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

// linksaas://comment/C3gkCMYDo5a7YS43ZMEhK
func (apiImpl *ProjectIssueApiImpl) ListByShareAndId(ctx context.Context, req *project_issue_api.ListByShareAndIdRequest) (*project_issue_api.ListByShareAndIdResponse, error) {
	emptyList := []*project_issue_api.IssueInfo{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_issue_api.ListByShareAndIdResponse{
			Code:     project_issue_api.ListByShareAndIdResponse_CODE_WRONG_SECRET,
			ErrMsg:   "错误的访问密钥",
			InfoList: emptyList,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_issue_api.ListByShareAndIdResponse{
			Code:     project_issue_api.ListByShareAndIdResponse_CODE_TIME_EXPIRED,
			ErrMsg:   "分享已过期",
			InfoList: emptyList,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_DOC) {
		return &project_issue_api.ListByShareAndIdResponse{
			Code:     project_issue_api.ListByShareAndIdResponse_CODE_WRONG_TARGET,
			ErrMsg:   "错误的目标类型",
			InfoList: emptyList,
		}, nil
	}

	contentItem, err := project_doc_dao.DocContentDao.Get(ctx, shareItem.TargetId)
	if err != nil {
		return &project_issue_api.ListByShareAndIdResponse{
			Code:     project_issue_api.ListByShareAndIdResponse_CODE_NO_TARGET,
			ErrMsg:   "分享目标不存在",
			InfoList: emptyList,
		}, nil
	}

	issueIdList := []string{}
	for _, issueId := range req.IssueIdList {
		if strings.Contains(contentItem.Content, issueId) {
			issueIdList = append(issueIdList, issueId)
		}
	}

	issueItemList, err := issue_dao.IssueDao.ListById(ctx, shareItem.ProjectId, issueIdList)
	if err != nil {
		return nil, err
	}
	infoList, err := apiImpl.listIssue(ctx, nil, &project_dao.ProjectInfoDbItem{
		ProjectId: shareItem.ProjectId,
	}, nil, issueItemList)
	if err != nil {
		return nil, err
	}

	return &project_issue_api.ListByShareAndIdResponse{
		Code:     project_issue_api.ListByShareAndIdResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}
