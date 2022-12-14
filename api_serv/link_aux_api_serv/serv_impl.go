package link_aux_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/link_aux_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/event_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type LinkAuxApiImpl struct {
	link_aux_api.UnimplementedLinkAuxApiServer
}

func (apiImpl *LinkAuxApiImpl) CheckAccessProject(ctx context.Context, req *link_aux_api.CheckAccessProjectRequest) (*link_aux_api.CheckAccessProjectResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &link_aux_api.CheckAccessProjectResponse{
			Code:   link_aux_api.CheckAccessProjectResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查是否是项目成员
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, sessionItem.UserId, true, false)
	if err != nil {
		return nil, err
	}
	return &link_aux_api.CheckAccessProjectResponse{
		Code:      link_aux_api.CheckAccessProjectResponse_CODE_OK,
		CanAccess: exist,
	}, nil
}

func (apiImpl *LinkAuxApiImpl) CheckAccessChannel(ctx context.Context, req *link_aux_api.CheckAccessChannelRequest) (*link_aux_api.CheckAccessChannelResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &link_aux_api.CheckAccessChannelResponse{
			Code:   link_aux_api.CheckAccessChannelResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查是否是频道成员
	exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	return &link_aux_api.CheckAccessChannelResponse{
		Code:      link_aux_api.CheckAccessChannelResponse_CODE_OK,
		CanAccess: exist,
	}, nil
}

func (apiImpl *LinkAuxApiImpl) CheckAccessEvent(ctx context.Context, req *link_aux_api.CheckAccessEventRequest) (*link_aux_api.CheckAccessEventResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &link_aux_api.CheckAccessEventResponse{
			Code:   link_aux_api.CheckAccessEventResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查成员是否在项目中
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, sessionItem.UserId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &link_aux_api.CheckAccessEventResponse{
			Code:      link_aux_api.CheckAccessEventResponse_CODE_OK,
			CanAccess: false,
		}, nil
	}
	//检查是否是特殊类型
	eventIndexItem, err := event_dao.ProjectEventIndexDao.Get(ctx, req.ProjectId, req.EventId)
	if err != nil {
		return &link_aux_api.CheckAccessEventResponse{
			Code:      link_aux_api.CheckAccessEventResponse_CODE_OK,
			CanAccess: false,
		}, nil
	}
	if eventIndexItem.EventType == uint32(events_api.EVENT_TYPE_EVENT_TYPE_WORK_SNAPSHOT) {
		return &link_aux_api.CheckAccessEventResponse{
			Code:      link_aux_api.CheckAccessEventResponse_CODE_OK,
			CanAccess: false,
		}, nil
	}
	return &link_aux_api.CheckAccessEventResponse{
		Code:      link_aux_api.CheckAccessEventResponse_CODE_OK,
		CanAccess: true,
	}, nil
}

func (apiImpl *LinkAuxApiImpl) CheckAccessDoc(ctx context.Context, req *link_aux_api.CheckAccessDocRequest) (*link_aux_api.CheckAccessDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &link_aux_api.CheckAccessDocResponse{
			Code:   link_aux_api.CheckAccessDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &link_aux_api.CheckAccessDocResponse{
			Code:      link_aux_api.CheckAccessDocResponse_CODE_OK,
			CanAccess: false,
		}, nil
	} else if err == utils.ErrNoRole {
		return &link_aux_api.CheckAccessDocResponse{
			Code:      link_aux_api.CheckAccessDocResponse_CODE_OK,
			CanAccess: false,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		return &link_aux_api.CheckAccessDocResponse{
			Code:      link_aux_api.CheckAccessDocResponse_CODE_OK,
			CanAccess: true,
		}, nil
	}
	//检查文档的权限
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, "", req.DocId)
	if err != nil {
		return &link_aux_api.CheckAccessDocResponse{
			Code:      link_aux_api.CheckAccessDocResponse_CODE_OK,
			CanAccess: false,
		}, nil
	}
	allow := false
	if docItem.BaseInfo.DocPerm.ReadForAll {
		allow = true
	} else {
		for _, memberUserId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			if memberUserId == sessionItem.UserId {
				allow = true
				break
			}
		}
	}
	return &link_aux_api.CheckAccessDocResponse{
		Code:      link_aux_api.CheckAccessDocResponse_CODE_OK,
		CanAccess: allow,
	}, nil
}

func (apiImpl *LinkAuxApiImpl) CheckAccessIssue(ctx context.Context, req *link_aux_api.CheckAccessIssueRequest) (*link_aux_api.CheckAccessIssueResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &link_aux_api.CheckAccessIssueResponse{
			Code:   link_aux_api.CheckAccessIssueResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查是否是项目成员
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, sessionItem.UserId, true, false)
	if err != nil {
		return nil, err
	}
	return &link_aux_api.CheckAccessIssueResponse{
		Code:      link_aux_api.CheckAccessIssueResponse_CODE_OK,
		CanAccess: exist,
	}, nil
}

func (apiImpl *LinkAuxApiImpl) CheckAccessAppraise(ctx context.Context, req *link_aux_api.CheckAccessAppraiseRequest) (*link_aux_api.CheckAccessAppraiseResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &link_aux_api.CheckAccessAppraiseResponse{
			Code:   link_aux_api.CheckAccessAppraiseResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查是否是项目成员
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, sessionItem.UserId, true, false)
	if err != nil {
		return nil, err
	}
	return &link_aux_api.CheckAccessAppraiseResponse{
		Code:      link_aux_api.CheckAccessAppraiseResponse_CODE_OK,
		CanAccess: exist,
	}, nil
}

func (apiImpl *LinkAuxApiImpl) CheckAccessUserKb(ctx context.Context, req *link_aux_api.CheckAccessUserKbRequest) (*link_aux_api.CheckAccessUserKbResponse, error) {
	//TODO
	return &link_aux_api.CheckAccessUserKbResponse{
		Code:      link_aux_api.CheckAccessUserKbResponse_CODE_OK,
		CanAccess: false,
	}, nil
}

//是否可以访问机器人监控
func (apiImpl *LinkAuxApiImpl) CheckAccessRobotMetric(ctx context.Context, req *link_aux_api.CheckAccessRobotMetricRequest) (*link_aux_api.CheckAccessRobotMetricResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &link_aux_api.CheckAccessRobotMetricResponse{
			Code:   link_aux_api.CheckAccessRobotMetricResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &link_aux_api.CheckAccessRobotMetricResponse{
			Code:      link_aux_api.CheckAccessRobotMetricResponse_CODE_OK,
			CanAccess: false,
		}, nil
	} else if err == utils.ErrNoRole {
		return &link_aux_api.CheckAccessRobotMetricResponse{
			Code:      link_aux_api.CheckAccessRobotMetricResponse_CODE_OK,
			CanAccess: false,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		return &link_aux_api.CheckAccessRobotMetricResponse{
			Code:      link_aux_api.CheckAccessRobotMetricResponse_CODE_OK,
			CanAccess: true,
		}, nil
	}
	memberUserIdList, err := robot_dao.AccessPermDao.DistinctMemberId(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return nil, err
	}
	canAccess := false
	for _, memberUserId := range memberUserIdList {
		if memberUserId == sessionItem.UserId {
			canAccess = true
			break
		}
	}
	return &link_aux_api.CheckAccessRobotMetricResponse{
		Code:      link_aux_api.CheckAccessRobotMetricResponse_CODE_OK,
		CanAccess: canAccess,
	}, nil
}
