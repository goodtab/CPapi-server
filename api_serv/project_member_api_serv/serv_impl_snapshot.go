package project_member_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_member_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectMemberApiImpl) SetWorkSnapShot(ctx context.Context, req *project_member_api.SetWorkSnapShotRequest) (*project_member_api.SetWorkSnapShotResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_member_api.SetWorkSnapShotResponse{
			Code:   project_member_api.SetWorkSnapShotResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, userRoleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_member_api.SetWorkSnapShotResponse{
			Code:   project_member_api.SetWorkSnapShotResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_member_api.SetWorkSnapShotResponse{
			Code:   project_member_api.SetWorkSnapShotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.MemberUserId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_member_api.SetWorkSnapShotResponse{
			Code:   project_member_api.SetWorkSnapShotResponse_CODE_NO_MEMBER,
			ErrMsg: "项目成员不存在",
		}, nil
	}
	if projectItem.Closed {
		return &project_member_api.SetWorkSnapShotResponse{
			Code:   project_member_api.SetWorkSnapShotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(sessionItem.UserId == projectItem.OwnerUserId || userRoleItem.BasicInfo.Admin) {
		return &project_member_api.SetWorkSnapShotResponse{
			Code:   project_member_api.SetWorkSnapShotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//对间隔进行限制,最低10分钟间隔
	if req.Info.Interval < 600 {
		req.Info.Interval = 600
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := project_dao.MemberInfoDao.UpdateWorkSnapShot(sessCtx, req.ProjectId, req.MemberUserId, &project_dao.WorkSnapShotInfoDbItem{
			Enable:   req.Info.Enable,
			Interval: req.Info.Interval,
		})
		if err != nil {
			return nil, err
		}
		return &project_member_api.SetWorkSnapShotResponse{
			Code: project_member_api.SetWorkSnapShotResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToUser(ctx, req.MemberUserId, &notices_project.SetWorkSnapShotNotice{
		ProjectId:    req.ProjectId,
		MemberUserId: req.MemberUserId,
		Enable:       req.Info.Enable,
	})
	return ret.(*project_member_api.SetWorkSnapShotResponse), nil
}

func (apiImpl *ProjectMemberApiImpl) GetWorkSnapShotStatus(ctx context.Context, req *project_member_api.GetWorkSnapShotStatusRequest) (*project_member_api.GetWorkSnapShotStatusResponse, error) {
	emptyWorkSnapShotInfo := &project_member_api.WorkSnapShotInfo{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_member_api.GetWorkSnapShotStatusResponse{
			Code:             project_member_api.GetWorkSnapShotStatusResponse_CODE_WRONG_SESSION,
			ErrMsg:           "会话不存在",
			WorkSnapShotInfo: emptyWorkSnapShotInfo,
		}, nil
	}
	//检测权限
	projectItem, memberItem, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_member_api.GetWorkSnapShotStatusResponse{
			Code:             project_member_api.GetWorkSnapShotStatusResponse_CODE_NO_PROJECT,
			ErrMsg:           "项目不存在",
			WorkSnapShotInfo: emptyWorkSnapShotInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_member_api.GetWorkSnapShotStatusResponse{
			Code:             project_member_api.GetWorkSnapShotStatusResponse_CODE_NO_PERMISSION,
			ErrMsg:           "没有权限",
			WorkSnapShotInfo: emptyWorkSnapShotInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}
	return &project_member_api.GetWorkSnapShotStatusResponse{
		Code: project_member_api.GetWorkSnapShotStatusResponse_CODE_OK,
		WorkSnapShotInfo: &project_member_api.WorkSnapShotInfo{
			Enable:   memberItem.WorkSnapShot.Enable,
			Interval: memberItem.WorkSnapShot.Interval,
		},
		FsId:          projectItem.WorkSnapShotFsId,
		LastTimeStamp: memberItem.LastWorkSnapShot,
	}, nil
}

func (apiImpl *ProjectMemberApiImpl) UploadWorkSnapShot(ctx context.Context, req *project_member_api.UploadWorkSnapShotRequest) (*project_member_api.UploadWorkSnapShotResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_member_api.UploadWorkSnapShotResponse{
			Code:   project_member_api.UploadWorkSnapShotResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_member_api.UploadWorkSnapShotResponse{
			Code:   project_member_api.UploadWorkSnapShotResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_member_api.UploadWorkSnapShotResponse{
			Code:   project_member_api.UploadWorkSnapShotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if projectItem.Closed {
		return &project_member_api.UploadWorkSnapShotResponse{
			Code:   project_member_api.UploadWorkSnapShotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	memberItem, err := project_dao.MemberInfoDao.Get(ctx, req.ProjectId, sessionItem.UserId, true, false)
	if err != nil {
		return nil, err
	}
	if !memberItem.WorkSnapShot.Enable {
		return &project_member_api.UploadWorkSnapShotResponse{
			Code:   project_member_api.UploadWorkSnapShotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := fs_dao.FsFileDao.Exist(ctx, req.FsId, req.FileId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_member_api.UploadWorkSnapShotResponse{
			Code:   project_member_api.UploadWorkSnapShotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err = fs_dao.FsFileDao.Exist(ctx, req.FsId, req.ThumbFileId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_member_api.UploadWorkSnapShotResponse{
			Code:   project_member_api.UploadWorkSnapShotResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	project_dao.MemberInfoDao.UpdateLastWorkSnapShot(ctx, req.ProjectId, sessionItem.UserId) //skip error check
	apiImpl.addUploadWorkSnapShotEvent(sessionItem, req, projectItem)
	return &project_member_api.UploadWorkSnapShotResponse{
		Code: project_member_api.UploadWorkSnapShotResponse_CODE_OK,
	}, nil
}
