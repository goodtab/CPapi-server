//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_requirement_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/requirement_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/watch_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_requirement_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_watch_api"
)

func (apiImpl *ProjectRequirementApiImpl) GetRequirementByShare(ctx context.Context, req *project_requirement_api.GetRequirementByShareRequest) (*project_requirement_api.GetRequirementByShareResponse, error) {
	emptyInfo := &project_requirement_api.RequirementInfo{
		BaseInfo:            &project_requirement_api.BaseRequirementInfo{},
		WatchUserList:       []*project_requirement_api.WatchUser{},
		TagInfoList:         []*project_requirement_api.RequirementTag{},
		UserRequirementPerm: &project_requirement_api.UserRequirementPerm{},
	}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_requirement_api.GetRequirementByShareResponse{
			Code:        project_requirement_api.GetRequirementByShareResponse_CODE_WRONG_SECRET,
			ErrMsg:      "错误的访问密钥",
			Requirement: emptyInfo,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_requirement_api.GetRequirementByShareResponse{
			Code:        project_requirement_api.GetRequirementByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg:      "分享已过期",
			Requirement: emptyInfo,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_REQUIRE_MENT) {
		return &project_requirement_api.GetRequirementByShareResponse{
			Code:        project_requirement_api.GetRequirementByShareResponse_CODE_WRONG_TARGET,
			ErrMsg:      "错误的分享目标",
			Requirement: emptyInfo,
		}, nil
	}

	reqItem, err := requirement_dao.RequirementInfoDao.Get(ctx, shareItem.ProjectId, shareItem.TargetId)
	if err != nil {
		return &project_requirement_api.GetRequirementByShareResponse{
			Code:        project_requirement_api.GetRequirementByShareResponse_CODE_NO_TARGET,
			ErrMsg:      "分享目标不存在",
			Requirement: emptyInfo,
		}, nil
	}

	//获取关注信息
	watchItemMap, watchUserIdList, err := watch_dao.MyWatchDao.CalcWatchUserMap(ctx, shareItem.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_REQUIRE_MENT), []string{shareItem.TargetId})
	if err != nil {
		return nil, err
	}
	//补充用户信息
	userIdList := []string{reqItem.CreateUserId, reqItem.UpdateUserId}
	userIdList = append(userIdList, watchUserIdList...)
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//获取标签
	tagItemList, err := project_dao.TagInfoDao.List(ctx, shareItem.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_REQ)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	//生成结果
	info := reqItem.ToRequirementInfo()
	createMember, ok := userItemMap[reqItem.CreateUserId]
	if ok {
		info.CreateDisplayName = createMember.BasicInfo.DisplayName
		info.CreateLogoUri = createMember.BasicInfo.LogoUri
	}
	updateMember, ok := userItemMap[reqItem.UpdateUserId]
	if ok {
		info.UpdateDisplayName = updateMember.BasicInfo.DisplayName
		info.UpdateLogoUri = updateMember.BasicInfo.LogoUri
	}
	tagInfoList := []*project_requirement_api.RequirementTag{}
	for _, tagId := range reqItem.BaseInfo.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			tagInfoList = append(tagInfoList, &project_requirement_api.RequirementTag{
				TagId:   tagId,
				TagName: tagItem.TagName,
				BgColor: tagItem.BgColor,
			})
		}
	}
	info.TagInfoList = tagInfoList
	info.UserRequirementPerm = &project_requirement_api.UserRequirementPerm{}
	watchUserIdList, ok = watchItemMap[reqItem.RequirementId]
	if ok {
		for _, watchUserId := range watchUserIdList {
			userItem, ok := userItemMap[watchUserId]
			if ok {
				info.WatchUserList = append(info.WatchUserList, &project_requirement_api.WatchUser{
					MemberUserId: userItem.UserId,
					DisplayName:  userItem.BasicInfo.DisplayName,
					LogoUri:      userItem.BasicInfo.LogoUri,
				})
			}
		}
	}

	return &project_requirement_api.GetRequirementByShareResponse{
		Code:        project_requirement_api.GetRequirementByShareResponse_CODE_OK,
		Requirement: info,
	}, nil
}

func (apiImpl *ProjectRequirementApiImpl) GetKanoInfoByShare(ctx context.Context, req *project_requirement_api.GetKanoInfoByShareRequest) (*project_requirement_api.GetKanoInfoByShareResponse, error) {
	emptyInfo := &project_requirement_api.KanoInfo{
		LikeVsRow:     &project_requirement_api.KanoRow{},
		ExpectVsRow:   &project_requirement_api.KanoRow{},
		NeutralVsRow:  &project_requirement_api.KanoRow{},
		TolerateVsRow: &project_requirement_api.KanoRow{},
		DislikeVsRow:  &project_requirement_api.KanoRow{},
	}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_requirement_api.GetKanoInfoByShareResponse{
			Code:     project_requirement_api.GetKanoInfoByShareResponse_CODE_WRONG_SECRET,
			ErrMsg:   "错误的访问密钥",
			KanoInfo: emptyInfo,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_requirement_api.GetKanoInfoByShareResponse{
			Code:     project_requirement_api.GetKanoInfoByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg:   "分享已过期",
			KanoInfo: emptyInfo,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_REQUIRE_MENT) {
		return &project_requirement_api.GetKanoInfoByShareResponse{
			Code:     project_requirement_api.GetKanoInfoByShareResponse_CODE_WRONG_TARGET,
			ErrMsg:   "错误的分享目标",
			KanoInfo: emptyInfo,
		}, nil
	}

	exist, err := requirement_dao.RequirementInfoDao.Exist(ctx, shareItem.ProjectId, shareItem.TargetId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_requirement_api.GetKanoInfoByShareResponse{
			Code:     project_requirement_api.GetKanoInfoByShareResponse_CODE_NO_TARGET,
			ErrMsg:   "分享目标不存在",
			KanoInfo: emptyInfo,
		}, nil
	}

	kanoItem, err := requirement_dao.KanoInfoDao.Get(ctx, shareItem.TargetId)
	if err != nil {
		return &project_requirement_api.GetKanoInfoByShareResponse{
			Code:     project_requirement_api.GetKanoInfoByShareResponse_CODE_OK,
			KanoInfo: emptyInfo,
		}, nil
	}

	return &project_requirement_api.GetKanoInfoByShareResponse{
		Code:     project_requirement_api.GetKanoInfoByShareResponse_CODE_OK,
		KanoInfo: kanoItem.ToKanoInfo(),
	}, nil
}

func (apiImpl *ProjectRequirementApiImpl) GetFourQInfoByShare(ctx context.Context, req *project_requirement_api.GetFourQInfoByShareRequest) (*project_requirement_api.GetFourQInfoByShareResponse, error) {
	emptyInfo := &project_requirement_api.FourQInfo{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_requirement_api.GetFourQInfoByShareResponse{
			Code:      project_requirement_api.GetFourQInfoByShareResponse_CODE_WRONG_SECRET,
			ErrMsg:    "错误的访问密钥",
			FourQInfo: emptyInfo,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_requirement_api.GetFourQInfoByShareResponse{
			Code:      project_requirement_api.GetFourQInfoByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg:    "分享已过期",
			FourQInfo: emptyInfo,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_REQUIRE_MENT) {
		return &project_requirement_api.GetFourQInfoByShareResponse{
			Code:      project_requirement_api.GetFourQInfoByShareResponse_CODE_WRONG_TARGET,
			ErrMsg:    "错误的分享目标",
			FourQInfo: emptyInfo,
		}, nil
	}

	exist, err := requirement_dao.RequirementInfoDao.Exist(ctx, shareItem.ProjectId, shareItem.TargetId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_requirement_api.GetFourQInfoByShareResponse{
			Code:      project_requirement_api.GetFourQInfoByShareResponse_CODE_NO_TARGET,
			ErrMsg:    "分享目标不存在",
			FourQInfo: emptyInfo,
		}, nil
	}

	fourQItem, err := requirement_dao.FourQInfoDao.Get(ctx, shareItem.TargetId)
	if err != nil {
		return &project_requirement_api.GetFourQInfoByShareResponse{
			Code:      project_requirement_api.GetFourQInfoByShareResponse_CODE_OK,
			FourQInfo: emptyInfo,
		}, nil
	}
	return &project_requirement_api.GetFourQInfoByShareResponse{
		Code:      project_requirement_api.GetFourQInfoByShareResponse_CODE_OK,
		FourQInfo: fourQItem.ToFourQInfo(),
	}, nil
}
