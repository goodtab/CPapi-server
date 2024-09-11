//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_entry_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/user_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/watch_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_entry_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_watch_api"
)

func (apiImpl *ProjectEntryApiImpl) GetByShare(ctx context.Context, req *project_entry_api.GetByShareRequest) (*project_entry_api.GetByShareResponse, error) {
	emptyInfo := &project_entry_api.EntryInfo{
		TagList: []*project_entry_api.EntryTag{},
		EntryPerm: &project_entry_api.EntryPerm{
			ExtraUpdateUserIdList: []string{},
		},
	}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_entry_api.GetByShareResponse{
			Code:   project_entry_api.GetByShareResponse_CODE_WRONG_SECRET,
			ErrMsg: "错误的访问密钥",
			Entry:  emptyInfo,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_entry_api.GetByShareResponse{
			Code:   project_entry_api.GetByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg: "分享已过期",
			Entry:  emptyInfo,
		}, nil
	}
	if !(shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_DOC) ||
		shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_BOARD) ||
		shareItem.TargetType == uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_WORK_PLAN)) {
		return &project_entry_api.GetByShareResponse{
			Code:   project_entry_api.GetByShareResponse_CODE_WRONG_TARGET,
			ErrMsg: "错误的分享目标",
			Entry:  emptyInfo,
		}, nil
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, shareItem.TargetId, shareItem.ProjectId)
	if err != nil {
		return &project_entry_api.GetByShareResponse{
			Code:   project_entry_api.GetByShareResponse_CODE_NO_TARGET,
			ErrMsg: "分享目标不存在",
			Entry:  emptyInfo,
		}, nil
	}

	//获取标签信息
	tagItemList, err := project_dao.TagInfoDao.List(ctx, shareItem.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_ENTRY)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}

	//获取关注信息
	watchItemMap, watchUserIdList, err := watch_dao.MyWatchDao.CalcWatchUserMap(ctx, shareItem.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_ENTRY), []string{shareItem.TargetId})
	if err != nil {
		return nil, err
	}

	//补充用户信息
	userIdList := []string{entryItem.CreateUserId, entryItem.UpdateUserId}
	userIdList = append(userIdList, watchUserIdList...)
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	tagList := []*project_entry_api.EntryTag{}
	for _, tagId := range entryItem.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			tagList = append(tagList, &project_entry_api.EntryTag{
				TagId:   tagItem.TagId,
				TagName: tagItem.TagName,
				BgColor: tagItem.BgColor,
			})
		}
	}

	//生成结果
	entry := entryItem.ToEntryInfo(tagList)
	createUser, ok := userItemMap[entryItem.CreateUserId]
	if ok {
		entry.CreateDisplayName = createUser.BasicInfo.DisplayName
		entry.CreateLogoUri = createUser.BasicInfo.LogoUri
	}
	updateUser, ok := userItemMap[entryItem.UpdateUserId]
	if ok {
		entry.UpdateDisplayName = updateUser.BasicInfo.DisplayName
		entry.UpdateLogoUri = updateUser.BasicInfo.LogoUri
	}
	entry.CanUpdate = false
	entry.CanRemove = false
	watchUserIdList, ok = watchItemMap[entryItem.EntryId]
	if ok {
		for _, watchUserId := range watchUserIdList {
			userItem, ok := userItemMap[watchUserId]
			if ok {
				entry.WatchUserList = append(entry.WatchUserList, &project_entry_api.WatchUser{
					MemberUserId: userItem.UserId,
					DisplayName:  userItem.BasicInfo.DisplayName,
					LogoUri:      userItem.BasicInfo.LogoUri,
				})
			}
		}
	}

	return &project_entry_api.GetByShareResponse{
		Code:  project_entry_api.GetByShareResponse_CODE_OK,
		Entry: entry,
	}, nil
}
