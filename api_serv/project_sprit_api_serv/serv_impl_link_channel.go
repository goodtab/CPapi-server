package project_sprit_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_sprit_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectSpritApiImpl) LinkChannel(ctx context.Context, req *project_sprit_api.LinkChannelRequest) (*project_sprit_api.LinkChannelResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.LinkChannelResponse{
			Code:   project_sprit_api.LinkChannelResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.LinkChannelResponse{
			Code:   project_sprit_api.LinkChannelResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.LinkChannelResponse{
			Code:   project_sprit_api.LinkChannelResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_sprit_api.LinkChannelResponse{
			Code:   project_sprit_api.LinkChannelResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_sprit_api.LinkChannelResponse{
			Code:   project_sprit_api.LinkChannelResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.LinkChannelResponse{
			Code:   project_sprit_api.LinkChannelResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}

	chanItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_sprit_api.LinkChannelResponse{
			Code:   project_sprit_api.LinkChannelResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.SpritDao.SetLinkChannelId(sessCtx, req.ProjectId, req.SpritId, req.ChannelId, nowTime, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_sprit_api.LinkChannelResponse{
			Code: project_sprit_api.LinkChannelResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addLinkChannelEvent(sessionItem, projectItem, spritItem, chanItem)
	return ret.(*project_sprit_api.LinkChannelResponse), nil

}

func (apiImpl *ProjectSpritApiImpl) CancelLinkChannel(ctx context.Context, req *project_sprit_api.CancelLinkChannelRequest) (*project_sprit_api.CancelLinkChannelResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.CancelLinkChannelResponse{
			Code:   project_sprit_api.CancelLinkChannelResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.CancelLinkChannelResponse{
			Code:   project_sprit_api.CancelLinkChannelResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.CancelLinkChannelResponse{
			Code:   project_sprit_api.CancelLinkChannelResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_sprit_api.CancelLinkChannelResponse{
			Code:   project_sprit_api.CancelLinkChannelResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_sprit_api.CancelLinkChannelResponse{
			Code:   project_sprit_api.CancelLinkChannelResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.CancelLinkChannelResponse{
			Code:   project_sprit_api.CancelLinkChannelResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}

	if spritItem.LinkChannelId == "" {
		return &project_sprit_api.CancelLinkChannelResponse{
			Code: project_sprit_api.CancelLinkChannelResponse_CODE_OK,
		}, nil
	}
	chanItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, spritItem.LinkChannelId)
	if err != nil {
		return &project_sprit_api.CancelLinkChannelResponse{
			Code:   project_sprit_api.CancelLinkChannelResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.SpritDao.SetLinkChannelId(sessCtx, req.ProjectId, req.SpritId, "", nowTime, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_sprit_api.CancelLinkChannelResponse{
			Code: project_sprit_api.CancelLinkChannelResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCancelLinkChannelEvent(sessionItem, projectItem, spritItem, chanItem)
	return ret.(*project_sprit_api.CancelLinkChannelResponse), nil
}
