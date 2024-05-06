//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package api_common

import (
	"context"
	"math"

	"atomgit.com/openlinksaas/api-server/dao/chat_dao"
	"atomgit.com/openlinksaas/api-server/dao/fs_dao"
	"atomgit.com/openlinksaas/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/fs_api"
	"github.com/google/uuid"
)

func AddProject(ctx context.Context, projectId, projectName, projectDesc, createUserId string, nowTime int64,
	enableEntryDoc, enableEntryPages, enableEntryBoard, enableEntryFile, enableEntryApiColl, enableEntryDataAnno bool) error {
	//init counter
	err := project_dao.ProjectCounterDao.Insert(ctx, projectId, project_dao.COUNTER_KEY_ISSUE_ID)
	if err != nil {
		return err
	}

	//创建默认和管理员角色
	roleId := uuid.NewString()
	err = project_dao.MemberRoleDao.Insert(ctx, &project_dao.RoleInfoDbItem{
		RoleId:    roleId,
		ProjectId: projectId,
		BasicInfo: project_dao.BasicRoleInfoDbItem{
			RoleName: "普通成员",
			Admin:    false,
		},
		CreateTime:  nowTime,
		UpdateTime:  nowTime,
		DefaultRole: true,
	})
	if err != nil {
		return err
	}
	adminRoleId := uuid.NewString()
	err = project_dao.MemberRoleDao.Insert(ctx, &project_dao.RoleInfoDbItem{
		RoleId:    adminRoleId,
		ProjectId: projectId,
		BasicInfo: project_dao.BasicRoleInfoDbItem{
			RoleName: "管理员",
			Admin:    true,
		},
		CreateTime:  nowTime,
		UpdateTime:  nowTime,
		DefaultRole: false,
	})
	if err != nil {
		return err
	}
	//创建项目相关文件存储
	projectFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      projectFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}
	docFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      docFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	issueFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      issueFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	requireMentFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      requireMentFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}
	ideaFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      ideaFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}
	bulletinFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      bulletinFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	apiCollFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      apiCollFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	dataAnnoFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      dataAnnoFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	pagesFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      pagesFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	boardFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      boardFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	fileFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      fileFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	testCaseFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      testCaseFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	testResultFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      testResultFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}

	defaultChatGroupId := uuid.NewString()
	err = chat_dao.GroupDao.Insert(ctx, &chat_dao.ChatGroupInfoDbItem{
		ChatGroupId: defaultChatGroupId,
		ProjectId:   projectId,
		Title:       "全体成员",
		System:      true,
		OwnerUserId: createUserId,
		LastMsgId:   "",
		CreateTime:  nowTime,
	})
	if err != nil {
		return err
	}
	err = chat_dao.GroupMemberDao.Insert(ctx, &chat_dao.MemberDbItem{
		ProjectId:   projectId,
		ChatGroupId: defaultChatGroupId,
		UserId:      createUserId,
		UnreadCount: 0,
		LastMsgTime: nowTime,
		JoinTime:    nowTime,
	})
	if err != nil {
		return err
	}

	defaultIdeaGroupId := uuid.NewString()
	err = idea_dao.IdeaGroupDao.Insert(ctx, &idea_dao.IdeaGroupDbItem{
		IdeaGroupId:  defaultIdeaGroupId,
		Name:         "项目知识点",
		ProjectId:    projectId,
		Weight:       math.MaxUint32,
		IdeaCount:    0,
		CreateUserId: createUserId,
		UpdateUserId: createUserId,
		CreateTime:   nowTime,
		UpdateTime:   nowTime,
	})
	if err != nil {
		return err
	}

	//创建项目
	projectItem := &project_dao.ProjectInfoDbItem{
		ProjectId: projectId,
		BasicInfo: project_dao.BasicProjectInfoDbItem{
			ProjectName: projectName,
			ProjectDesc: projectDesc,
		},
		CreateTime:         nowTime,
		UpdateTime:         nowTime,
		Closed:             false,
		OwnerUserId:        createUserId,
		DefaultRoleId:      roleId,
		IssueFsId:          issueFsId,
		ProjectFsId:        projectFsId,
		DocFsId:            docFsId,
		RequireMentFsId:    requireMentFsId,
		IdeaFsId:           ideaFsId,
		BulletinFsId:       bulletinFsId,
		ApiCollFsId:        apiCollFsId,
		DataAnnoFsId:       dataAnnoFsId,
		PagesFsId:          pagesFsId,
		BoardFsId:          boardFsId,
		FileFsId:           fileFsId,
		TestCaseFsId:       testCaseFsId,
		TestResultFsId:     testResultFsId,
		DefaultChatGroupId: defaultChatGroupId,
		DefaultIdeaGroupId: defaultIdeaGroupId,
		Setting: project_dao.SettingDbItem{
			HideCustomEvent:         false,
			HideCustomEventForAdmin: false,

			K8SProxyAddr:   "",
			SwarmProxyAddr: "",
			TraceProxyAddr: "",
			NetProxyAddr:   "",

			EnableEntryDoc:      enableEntryDoc,
			EnableEntryPages:    enableEntryPages,
			EnableEntryBoard:    enableEntryBoard,
			EnableEntryFile:     enableEntryFile,
			EnableEntryApiColl:  enableEntryApiColl,
			EnableEntryDataAnno: enableEntryDataAnno,
		},
		TipList: []string{},
	}
	err = project_dao.ProjectInfoDao.Insert(ctx, projectItem)
	if err != nil {
		return err
	}
	//增加项目成员
	err = AddMember(ctx, nowTime, projectItem, createUserId, adminRoleId)
	if err != nil {
		return err
	}
	return nil
}
