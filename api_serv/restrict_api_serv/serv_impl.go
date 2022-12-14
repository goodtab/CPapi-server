package restrict_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/restrict_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/restrict_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type RestrictApiImpl struct {
	restrict_api.UnimplementedRestrictApiServer
}

func (apiImpl *RestrictApiImpl) GetProjectRestrict(ctx context.Context, req *restrict_api.GetProjectRestrictRequest) (*restrict_api.GetProjectRestrictResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &restrict_api.GetProjectRestrictResponse{
			Code:                   restrict_api.GetProjectRestrictResponse_CODE_WRONG_SESSION,
			ErrMsg:                 "会话不存在",
			ProjectRestrict:        &restrict_api.ProjectRestrict{},
			ProjectFsRestrict:      &restrict_api.FsRestrict{},
			ChannelFsRestrict:      &restrict_api.FsRestrict{},
			WorkSnapShotFsRestrict: &restrict_api.FsRestrict{},
			IssueFsRestrict:        &restrict_api.FsRestrict{},
			DocFsRestrict:          &restrict_api.FsRestrict{},
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &restrict_api.GetProjectRestrictResponse{
			Code:                   restrict_api.GetProjectRestrictResponse_CODE_NO_PROJECT,
			ErrMsg:                 "项目不存在",
			ProjectRestrict:        &restrict_api.ProjectRestrict{},
			ProjectFsRestrict:      &restrict_api.FsRestrict{},
			ChannelFsRestrict:      &restrict_api.FsRestrict{},
			WorkSnapShotFsRestrict: &restrict_api.FsRestrict{},
			IssueFsRestrict:        &restrict_api.FsRestrict{},
			DocFsRestrict:          &restrict_api.FsRestrict{},
		}, nil
	} else if err == utils.ErrNoRole {
		return &restrict_api.GetProjectRestrictResponse{
			Code:                   restrict_api.GetProjectRestrictResponse_CODE_NO_PERMISSION,
			ErrMsg:                 "没有权限",
			ProjectRestrict:        &restrict_api.ProjectRestrict{},
			ProjectFsRestrict:      &restrict_api.FsRestrict{},
			ChannelFsRestrict:      &restrict_api.FsRestrict{},
			WorkSnapShotFsRestrict: &restrict_api.FsRestrict{},
			IssueFsRestrict:        &restrict_api.FsRestrict{},
			DocFsRestrict:          &restrict_api.FsRestrict{},
		}, nil
	} else if err != nil {
		return nil, err
	}

	projectRestrict := &restrict_api.ProjectRestrict{}
	exist, err := restrict_dao.ProjectRestrictDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if exist {
		projectRestrictItem, err := restrict_dao.ProjectRestrictDao.Get(ctx, req.ProjectId)
		if err != nil {
			return nil, err
		}
		projectRestrict = &restrict_api.ProjectRestrict{
			ProjectId:        projectRestrictItem.ProjectId,
			MaxOpenChannel:   projectRestrictItem.MaxOpenChannel,
			MaxMemberCount:   projectRestrictItem.MaxMemberCount,
			MaxDocSpaceCount: projectRestrictItem.MaxDocSpaceCount,
			MaxDocCount:      projectRestrictItem.MaxDocCount,
			HasRestrict:      true,
		}
	}
	fsRestrictItemList, err := restrict_dao.FsRestrictDao.ListById(ctx, []string{projectItem.ChannelFsId, projectItem.DocFsId, projectItem.IssueFsId, projectItem.ProjectFsId, projectItem.WorkSnapShotFsId})
	if err != nil {
		return nil, err
	}
	fsRestrictItemMap := map[string]*restrict_dao.FsRestrictDbItem{}
	for _, fsRestrictItem := range fsRestrictItemList {
		fsRestrictItemMap[fsRestrictItem.FsId] = fsRestrictItem
	}

	projectFsRestrict := &restrict_api.FsRestrict{}
	projectFsRestrictItem, ok := fsRestrictItemMap[projectItem.ProjectFsId]
	if ok {
		projectFsRestrict = toFsRestrict(projectFsRestrictItem)
	}

	channelFsRestrict := &restrict_api.FsRestrict{}
	channelFsRestrictItem, ok := fsRestrictItemMap[projectItem.ChannelFsId]
	if ok {
		channelFsRestrict = toFsRestrict(channelFsRestrictItem)
	}
	workSnapShotFsRestrict := &restrict_api.FsRestrict{}
	workSnapShotFsRestrictItem, ok := fsRestrictItemMap[projectItem.WorkSnapShotFsId]
	if ok {
		workSnapShotFsRestrict = toFsRestrict(workSnapShotFsRestrictItem)
	}
	issueFsRestrict := &restrict_api.FsRestrict{}
	issueFsRestrictItem, ok := fsRestrictItemMap[projectItem.IssueFsId]
	if ok {
		issueFsRestrict = toFsRestrict(issueFsRestrictItem)
	}
	docFsRestrict := &restrict_api.FsRestrict{}
	docFsRestrictItem, ok := fsRestrictItemMap[projectItem.DocFsId]
	if ok {
		docFsRestrict = toFsRestrict(docFsRestrictItem)
	}

	return &restrict_api.GetProjectRestrictResponse{
		Code:                   restrict_api.GetProjectRestrictResponse_CODE_OK,
		ProjectRestrict:        projectRestrict,
		ProjectFsRestrict:      projectFsRestrict,
		ChannelFsRestrict:      channelFsRestrict,
		WorkSnapShotFsRestrict: workSnapShotFsRestrict,
		IssueFsRestrict:        issueFsRestrict,
		DocFsRestrict:          docFsRestrict,
	}, nil
}

func toFsRestrict(item *restrict_dao.FsRestrictDbItem) *restrict_api.FsRestrict {
	return &restrict_api.FsRestrict{
		FsId:        item.FsId,
		HasTtl:      item.HasTtl,
		Ttl:         item.Ttl,
		MaxFileSize: item.MaxFileSize,
		TotalSize:   item.TotalSize,
		HasRestrict: true,
	}
}
