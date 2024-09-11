//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_sprit_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao/issue_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_sprit_api"
)

func (apiImpl *ProjectSpritApiImpl) GetByShare(ctx context.Context, req *project_sprit_api.GetByShareRequest) (*project_sprit_api.GetByShareResponse, error) {
	emptyInfo := &project_sprit_api.SpritInfo{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_sprit_api.GetByShareResponse{
			Code:   project_sprit_api.GetByShareResponse_CODE_WRONG_SECRET,
			ErrMsg: "错误的访问密钥",
			Info:   emptyInfo,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_sprit_api.GetByShareResponse{
			Code:   project_sprit_api.GetByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg: "分享已过期",
			Info:   emptyInfo,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_WORK_PLAN) {
		return &project_sprit_api.GetByShareResponse{
			Code:   project_sprit_api.GetByShareResponse_CODE_WRONG_TARGET,
			ErrMsg: "错误的分享目标",
			Info:   emptyInfo,
		}, nil
	}

	spritItem, err := issue_dao.SpritDao.Get(ctx, shareItem.ProjectId, shareItem.TargetId)
	if err != nil {
		return &project_sprit_api.GetByShareResponse{
			Code:   project_sprit_api.GetByShareResponse_CODE_NO_TARGET,
			ErrMsg: "分享目标不存在",
			Info:   emptyInfo,
		}, nil
	}

	stateItemList, err := apiImpl.listState(ctx, shareItem.ProjectId, []string{shareItem.TargetId})
	if err != nil {
		return nil, err
	}

	taskCount := uint32(0)
	bugCount := uint32(0)
	if len(stateItemList) > 0 {
		taskCount = stateItemList[0].TaskCount
		bugCount = stateItemList[0].BugCount
	}

	return &project_sprit_api.GetByShareResponse{
		Code: project_sprit_api.GetByShareResponse_CODE_OK,
		Info: spritItem.ToSpritInfo(taskCount, bugCount),
	}, nil
}

func (apiImpl *ProjectSpritApiImpl) ListBurnDownByShare(ctx context.Context, req *project_sprit_api.ListBurnDownByShareRequest) (*project_sprit_api.ListBurnDownByShareResponse, error) {
	emptyList := []*project_sprit_api.BurnDownInfo{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_sprit_api.ListBurnDownByShareResponse{
			Code:     project_sprit_api.ListBurnDownByShareResponse_CODE_WRONG_SECRET,
			ErrMsg:   "错误的访问密钥",
			InfoList: emptyList,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_sprit_api.ListBurnDownByShareResponse{
			Code:     project_sprit_api.ListBurnDownByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg:   "分享已过期",
			InfoList: emptyList,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_WORK_PLAN) {
		return &project_sprit_api.ListBurnDownByShareResponse{
			Code:     project_sprit_api.ListBurnDownByShareResponse_CODE_WRONG_TARGET,
			ErrMsg:   "错误的分享目标",
			InfoList: emptyList,
		}, nil
	}

	exist, err := issue_dao.SpritDao.Exist(ctx, shareItem.ProjectId, shareItem.TargetId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_sprit_api.ListBurnDownByShareResponse{
			Code:     project_sprit_api.ListBurnDownByShareResponse_CODE_NO_TARGET,
			ErrMsg:   "分享目标不存在",
			InfoList: emptyList,
		}, nil
	}

	itemList, err := issue_dao.BurnDownInfoDao.ListBySprit(ctx, shareItem.TargetId)
	if err != nil {
		return nil, err
	}

	//补充用户信息
	userIdList := []string{}
	for _, item := range itemList {
		userIdList = append(userIdList, item.MemberUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	infoList := []*project_sprit_api.BurnDownInfo{}
	for _, item := range itemList {
		info := item.ToBurnDownInfo()
		userItem, ok := userItemMap[item.MemberUserId]
		if ok {
			info.MemberDisplayName = userItem.BasicInfo.DisplayName
			info.MemberLogoUri = userItem.BasicInfo.LogoUri
		}
		infoList = append(infoList, info)
	}

	return &project_sprit_api.ListBurnDownByShareResponse{
		Code:     project_sprit_api.ListBurnDownByShareResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *ProjectSpritApiImpl) ListSummaryItemByShare(ctx context.Context, req *project_sprit_api.ListSummaryItemByShareRequest) (*project_sprit_api.ListSummaryItemByShareResponse, error) {
	emptyList := []*project_sprit_api.SummaryItemInfo{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_sprit_api.ListSummaryItemByShareResponse{
			Code:     project_sprit_api.ListSummaryItemByShareResponse_CODE_WRONG_SECRET,
			ErrMsg:   "错误的访问密钥",
			ItemList: emptyList,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_sprit_api.ListSummaryItemByShareResponse{
			Code:     project_sprit_api.ListSummaryItemByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg:   "分享已过期",
			ItemList: emptyList,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_WORK_PLAN) {
		return &project_sprit_api.ListSummaryItemByShareResponse{
			Code:     project_sprit_api.ListSummaryItemByShareResponse_CODE_WRONG_TARGET,
			ErrMsg:   "错误的分享目标",
			ItemList: emptyList,
		}, nil
	}

	exist, err := issue_dao.SpritDao.Exist(ctx, shareItem.ProjectId, shareItem.TargetId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_sprit_api.ListSummaryItemByShareResponse{
			Code:     project_sprit_api.ListSummaryItemByShareResponse_CODE_NO_TARGET,
			ErrMsg:   "分享目标不存在",
			ItemList: emptyList,
		}, nil
	}

	itemList, err := issue_dao.SummaryItemDao.List(ctx, shareItem.TargetId, false, "",
		false, "")
	if err != nil {
		return nil, err
	}
	//补全成员信息
	userIdList := []string{}
	for _, item := range itemList {
		userIdList = append(userIdList, item.CreateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//获取标签信息
	tagItemList, err := project_dao.TagInfoDao.List(ctx, shareItem.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_SPRIT_SUMMARY)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	//生成结果
	infoList := []*project_sprit_api.SummaryItemInfo{}
	for _, item := range itemList {
		info := item.ToSummaryItem()
		userItem, ok := userItemMap[item.CreateUserId]
		if ok {
			info.CreateDisplayName = userItem.BasicInfo.DisplayName
			info.CreateLogoUri = userItem.BasicInfo.LogoUri
		}
		//设置标签
		tagItem, ok := tagItemMap[item.TagId]
		if ok {
			info.TagInfo = &project_sprit_api.SummaryTag{
				TagId:   tagItem.TagId,
				TagName: tagItem.TagName,
				BgColor: tagItem.BgColor,
			}
		} else {
			info.TagInfo = &project_sprit_api.SummaryTag{}
		}
		infoList = append(infoList, info)
	}

	return &project_sprit_api.ListSummaryItemByShareResponse{
		Code:     project_sprit_api.ListSummaryItemByShareResponse_CODE_OK,
		ItemList: infoList,
	}, nil
}
