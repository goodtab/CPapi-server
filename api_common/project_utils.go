package api_common

import (
	"context"

	"github.com/google/uuid"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

func AddProject(ctx context.Context, projectId, projectName, projectDesc, createUserId string, nowTime int64) error {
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

	ciCdFsId := uuid.NewString()
	err = fs_dao.FsInfoDao.Insert(ctx, &fs_dao.FsInfoDbItem{
		FsId:      ciCdFsId,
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

	//创建项目
	projectItem := &project_dao.ProjectInfoDbItem{
		ProjectId: projectId,
		BasicInfo: project_dao.BasicProjectInfoDbItem{
			ProjectName: projectName,
			ProjectDesc: projectDesc,
		},
		CreateTime:      nowTime,
		UpdateTime:      nowTime,
		Closed:          false,
		OwnerUserId:     createUserId,
		DefaultRoleId:   roleId,
		IssueFsId:       issueFsId,
		ProjectFsId:     projectFsId,
		DocFsId:         docFsId,
		RequireMentFsId: requireMentFsId,
		IdeaFsId:        ideaFsId,
		BulletinFsId:    bulletinFsId,
		DataAnnoFsId:    dataAnnoFsId,
		ApiCollFsId:     apiCollFsId,
		CiCdFsId:        ciCdFsId,
		PagesFsId:       pagesFsId,
		BoardFsId:       boardFsId,
		Setting: project_dao.SettingDbItem{
			DisableMemberAppraise:   false,
			DisableExtEvent:         false,
			DisableDataAnno:         false,
			DisableApiCollection:    false,
			DisableCodeComment:      false,
			DisableCiCd:             false,
			HideCustomEvent:         false,
			HideCustomEventForAdmin: false,
			HideProjectInfo:         false,
			HideBulletin:            false,
			HideExtraInfo:           false,
			HideWatchTask:           false,
			HideWatchBug:            false,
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
