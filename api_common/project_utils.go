package api_common

import (
	"context"

	"github.com/google/uuid"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/proto-gen-go/project_api"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/config"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/restrict_dao"
)

func AddProject(ctx context.Context, projectId, projectName, projectDesc, createUserId string, nowTime int64, restrictCfg *config.RestrictCfg) error {
	//init counter
	err := project_dao.ProjectCounterDao.Insert(ctx, projectId, project_dao.COUNTER_KEY_ISSUE_ID)
	if err != nil {
		return err
	}
	err = project_dao.ProjectCounterDao.Insert(ctx, projectId, project_dao.COUNTER_KEY_TEST_CASE_ID)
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
	//创建默认文档空间
	docSpaceId := uuid.NewString()
	err = project_doc_dao.DocSpaceDao.Insert(ctx, &project_doc_dao.DocSpaceDbItem{
		DocSpaceId: docSpaceId,
		BaseInfo: project_doc_dao.BaseDocSpaceDbItem{
			Title: "项目文档",
		},
		ProjectId:      projectId,
		CreateTime:     nowTime,
		UpdateTime:     nowTime,
		CreateUserId:   createUserId,
		DocCount:       0,
		SystemDocSpace: true,
		Removed:        false,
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
	channelFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      channelFsId,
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
	ebookFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      ebookFsId,
		OwnerType: int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT),
		OwnerId:   projectId,
		Status:    fs_dao.FsStatusDbItem{},
	})
	if err != nil {
		return err
	}
	artifactFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      artifactFsId,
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
	minAppFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      minAppFsId,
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
	//创建项目
	channelId := uuid.NewString()
	projectItem := &project_dao.ProjectInfoDbItem{
		ProjectId: projectId,
		BasicInfo: project_dao.BasicProjectInfoDbItem{
			ProjectName: projectName,
			ProjectDesc: projectDesc,
		},
		CreateTime:        nowTime,
		UpdateTime:        nowTime,
		Closed:            false,
		OwnerUserId:       createUserId,
		DefaultChannelId:  channelId,
		DefaultRoleId:     roleId,
		DefaultDocSpaceId: docSpaceId,
		ChannelFsId:       channelFsId,
		IssueFsId:         issueFsId,
		ProjectFsId:       projectFsId,
		DocFsId:           docFsId,
		EbookFsId:         ebookFsId,
		ArtifactFsId:      artifactFsId,
		TestCaseFsId:      testCaseFsId,
		MinAppFsId:        minAppFsId,
		RequireMentFsId:   requireMentFsId,
		IdeaFsId:          ideaFsId,
		BulletinFsId:      bulletinFsId,
		Setting: project_dao.SettingDbItem{
			LayoutType:            uint32(project_api.LAYOUT_TYPE_LAYOUT_TYPE_CHAT_AND_KB),
			DisableMemberAppraise: false,
			DisableTestCase:       false,
			DisableSprit:          false,
			DisableServerAgent:    false,
			DisableExtEvent:       false,
			DisableAppStore:       false,
			DisableChat:           false,
			DisableKb:             false,
			DisableWorkPlan:       false,
			MinPureTextLenInChat:  0,
			DisableWidgetInChat:   false,
			AllowReplyInDays:      0,
		},
		AiGatewayAddr:   "",
		AiGatewaySecret: "",
		TipList:         []string{},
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
	//创建默认channel
	err = AddChannel(ctx, true, false, nowTime, createUserId, channelId, projectId,
		&project_channel_api.BasicChannelInfo{
			ChannelName: "全体成员",
			PubChannel:  true,
		}, []string{})
	if err != nil {
		return err
	}
	//设置限制
	if restrictCfg != nil {
		if restrictCfg.Project != nil {
			err = restrict_dao.ProjectRestrictDao.Set(ctx, &restrict_dao.ProjectRestrictDbItem{
				ProjectId:        projectId,
				MaxOpenChannel:   restrictCfg.Project.MaxOpenChannel,
				MaxMemberCount:   restrictCfg.Project.MaxMemberCount,
				MaxDocSpaceCount: restrictCfg.Project.MaxDocSpaceCount,
				MaxDocCount:      restrictCfg.Project.MaxDocCount,
			})
			if err != nil {
				return err
			}
		}
		if restrictCfg.ProjectFs != nil {
			err = restrict_dao.FsRestrictDao.Set(ctx, &restrict_dao.FsRestrictDbItem{
				FsId:              projectFsId,
				HasTtl:            restrictCfg.ProjectFs.HasTtl,
				Ttl:               restrictCfg.ProjectFs.TtlValue,
				MaxFileSize:       restrictCfg.ProjectFs.MaxFileSize,
				TotalSize:         restrictCfg.ProjectFs.TotalSize,
				AutoRemoveOldFile: restrictCfg.ProjectFs.AutoRemoveOldFile,
			})
			if err != nil {
				return err
			}
		}

		if restrictCfg.ChannelFs != nil {
			err = restrict_dao.FsRestrictDao.Set(ctx, &restrict_dao.FsRestrictDbItem{
				FsId:              channelFsId,
				HasTtl:            restrictCfg.ChannelFs.HasTtl,
				Ttl:               restrictCfg.ChannelFs.TtlValue,
				MaxFileSize:       restrictCfg.ChannelFs.MaxFileSize,
				TotalSize:         restrictCfg.ChannelFs.TotalSize,
				AutoRemoveOldFile: restrictCfg.ChannelFs.AutoRemoveOldFile,
			})
			if err != nil {
				return err
			}
		}

		if restrictCfg.IssueFs != nil {
			err = restrict_dao.FsRestrictDao.Set(ctx, &restrict_dao.FsRestrictDbItem{
				FsId:              issueFsId,
				HasTtl:            restrictCfg.IssueFs.HasTtl,
				Ttl:               restrictCfg.IssueFs.TtlValue,
				MaxFileSize:       restrictCfg.IssueFs.MaxFileSize,
				TotalSize:         restrictCfg.IssueFs.TotalSize,
				AutoRemoveOldFile: restrictCfg.IssueFs.AutoRemoveOldFile,
			})
			if err != nil {
				return err
			}
		}
		if restrictCfg.DocFs != nil {
			err = restrict_dao.FsRestrictDao.Set(ctx, &restrict_dao.FsRestrictDbItem{
				FsId:              docFsId,
				HasTtl:            restrictCfg.DocFs.HasTtl,
				Ttl:               restrictCfg.DocFs.TtlValue,
				MaxFileSize:       restrictCfg.DocFs.MaxFileSize,
				TotalSize:         restrictCfg.DocFs.TotalSize,
				AutoRemoveOldFile: restrictCfg.DocFs.AutoRemoveOldFile,
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}
