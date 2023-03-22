package project_channel_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectChannelApiImpl) AddMember(ctx context.Context, req *project_channel_api.AddMemberRequest) (*project_channel_api.AddMemberResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.AddMemberResponse{
			Code:   project_channel_api.AddMemberResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.AddMemberResponse{
			Code:   project_channel_api.AddMemberResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.AddMemberResponse{
			Code:   project_channel_api.AddMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_channel_api.AddMemberResponse{
			Code:   project_channel_api.AddMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查目标用户是否是项目成员
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.MemberUserId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.AddMemberResponse{
			Code:   project_channel_api.AddMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查是否是公开频道
	channelInfo, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.AddMemberResponse{
			Code:   project_channel_api.AddMemberResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	if channelInfo.BasicInfo.PubChannel {
		return &project_channel_api.AddMemberResponse{
			Code:   project_channel_api.AddMemberResponse_CODE_PUB_CHANNEL,
			ErrMsg: "公开频道不能增加成员",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || channelInfo.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_channel_api.AddMemberResponse{
			Code:   project_channel_api.AddMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	nowTime := time.Now().UnixNano() / 1e6
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//增加频道成员
		err := channel_dao.ChannelMemberInfoDao.Insert(sessCtx, &channel_dao.ChannelMemberInfoDbItem{
			ChannelId:      req.ChannelId,
			MemberUserId:   req.MemberUserId,
			ProjectId:      req.ProjectId,
			JoinTime:       nowTime,
			UnReadMsgCount: 0,
		})
		if err != nil {
			return nil, err
		}
		return &project_channel_api.AddMemberResponse{
			Code: project_channel_api.AddMemberResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	userItem, err := user_dao.UserInfoDao.Get(ctx, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	apiImpl.addAddMemberEvent(sessionItem, req, projectItem, channelInfo, userItem, nowTime)
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, req.ChannelId, &notices_project.AddChannelMemberNotice{
		ProjectId:    req.ProjectId,
		ChannelId:    req.ChannelId,
		MemberUserId: req.MemberUserId,
	})
	//更新搜索索引
	//TODO
	return ret.(*project_channel_api.AddMemberResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) RemoveMember(ctx context.Context, req *project_channel_api.RemoveMemberRequest) (*project_channel_api.RemoveMemberResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.RemoveMemberResponse{
			Code:   project_channel_api.RemoveMemberResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.RemoveMemberResponse{
			Code:   project_channel_api.RemoveMemberResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.RemoveMemberResponse{
			Code:   project_channel_api.RemoveMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_channel_api.RemoveMemberResponse{
			Code:   project_channel_api.RemoveMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查是否是公开频道
	channelInfo, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.RemoveMemberResponse{
			Code:   project_channel_api.RemoveMemberResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	if channelInfo.BasicInfo.PubChannel {
		return &project_channel_api.RemoveMemberResponse{
			Code:   project_channel_api.RemoveMemberResponse_CODE_PUB_CHANNEL,
			ErrMsg: "公开频道不能删除成员",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || channelInfo.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_channel_api.RemoveMemberResponse{
			Code:   project_channel_api.RemoveMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if sessionItem.UserId == req.MemberUserId {
		return &project_channel_api.RemoveMemberResponse{
			Code:   project_channel_api.RemoveMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "不能删除自己",
		}, nil
	}
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.MemberUserId, false, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.RemoveMemberResponse{
			Code: project_channel_api.RemoveMemberResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除频道成员
		err = channel_dao.ChannelMemberInfoDao.Remove(sessCtx, req.ProjectId, req.ChannelId, req.MemberUserId)
		if err != nil {
			return nil, err
		}
		//取消关注
		err = channel_dao.WatchInfoDao.Remove(sessCtx, req.MemberUserId, req.ProjectId, req.ChannelId)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.RemoveMemberResponse{
			Code: project_channel_api.RemoveMemberResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	userItem, err := user_dao.UserInfoDao.Get(ctx, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	apiImpl.addRemoveMemberEvent(sessionItem, req, projectItem, channelInfo, userItem)
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, req.ChannelId, &notices_project.RemoveChannelMemberNotice{
		ProjectId:    req.ProjectId,
		ChannelId:    req.ChannelId,
		MemberUserId: req.MemberUserId,
	})
	//单独发送被移除的成员
	api_common.SendNoticeToUser(ctx, req.MemberUserId, &notices_project.RemoveChannelMemberNotice{
		ProjectId:    req.ProjectId,
		ChannelId:    req.ChannelId,
		MemberUserId: req.MemberUserId,
	})
	return ret.(*project_channel_api.RemoveMemberResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) ListMember(ctx context.Context, req *project_channel_api.ListMemberRequest) (*project_channel_api.ListMemberResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.ListMemberResponse{
			Code:     project_channel_api.ListMemberResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: []*project_channel_api.MemberInfo{},
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.ListMemberResponse{
			Code:   project_channel_api.ListMemberResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.ListMemberResponse{
			Code:   project_channel_api.ListMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	channelItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.ListMemberResponse{
			Code:     project_channel_api.ListMemberResponse_CODE_NO_CHANNEL,
			ErrMsg:   "频道不存在",
			InfoList: []*project_channel_api.MemberInfo{},
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_channel_api.ListMemberResponse{
				Code:     project_channel_api.ListMemberResponse_CODE_NO_PERMISSION,
				ErrMsg:   "没有权限",
				InfoList: []*project_channel_api.MemberInfo{},
			}, nil
		}
	}
	chMemberItemList, err := channel_dao.ChannelMemberInfoDao.ListMember(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return nil, err
	}
	infoList := []*project_channel_api.MemberInfo{}
	for _, chMemberItem := range chMemberItemList {
		infoList = append(infoList, chMemberItem.ToChannelMemberInfo())
	}
	//补充频道角色
	for _, info := range infoList {
		if info.MemberUserId == channelItem.OwnerUserId {
			info.ChannelCreater = true
		}
	}

	return &project_channel_api.ListMemberResponse{
		Code:     project_channel_api.ListMemberResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *ProjectChannelApiImpl) Leave(ctx context.Context, req *project_channel_api.LeaveRequest) (*project_channel_api.LeaveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.LeaveResponse{
			Code:   project_channel_api.LeaveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.LeaveResponse{
			Code: project_channel_api.LeaveResponse_CODE_OK,
		}, nil
	}
	chanItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.LeaveResponse{
			Code:   project_channel_api.LeaveResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	if chanItem.BasicInfo.PubChannel {
		return &project_channel_api.LeaveResponse{
			Code:   project_channel_api.LeaveResponse_CODE_PUB_CHANNEL,
			ErrMsg: "不能退出公共频道",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = channel_dao.ChannelMemberInfoDao.Remove(sessCtx, req.ProjectId, req.ChannelId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		err = channel_dao.WatchInfoDao.Remove(sessCtx, sessionItem.UserId, req.ProjectId, req.ChannelId)
		if err != nil {
			return nil, err
		}
		curMemberUserIdList, err := channel_dao.ChannelMemberInfoDao.ListMemberId(sessCtx, req.ProjectId, req.ChannelId)
		if err != nil {
			return nil, err
		}
		if len(curMemberUserIdList) == 0 {
			err = channel_dao.ChannelInfoDao.SetOrphan(sessCtx, req.ProjectId, req.ChannelId, true)
			if err != nil {
				return nil, err
			}
		}
		return &project_channel_api.LeaveResponse{
			Code: project_channel_api.LeaveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_channel_api.LeaveResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) Watch(ctx context.Context, req *project_channel_api.WatchRequest) (*project_channel_api.WatchResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.WatchResponse{
			Code:   project_channel_api.WatchResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_channel_api.WatchResponse{
			Code:   project_channel_api.WatchResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	chanItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.WatchResponse{
			Code:   project_channel_api.WatchResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	//检测是否在频道中
	exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.WatchResponse{
			Code:   project_channel_api.WatchResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//是否已经关注
	exist, err = channel_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.ChannelId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_channel_api.WatchResponse{
			Code: project_channel_api.WatchResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = channel_dao.WatchInfoDao.Insert(sessCtx, &channel_dao.WatchInfoDbItem{
			UserId:    sessionItem.UserId,
			ProjectId: req.ProjectId,
			ChannelId: req.ChannelId,
		})
		if err != nil {
			return nil, err
		}
		return &project_channel_api.WatchResponse{
			Code: project_channel_api.WatchResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addWatchChannelEvent(sessionItem, projectItem, chanItem)
	return ret.(*project_channel_api.WatchResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) UnWatch(ctx context.Context, req *project_channel_api.UnWatchRequest) (*project_channel_api.UnWatchResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.UnWatchResponse{
			Code:   project_channel_api.UnWatchResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_channel_api.UnWatchResponse{
			Code:   project_channel_api.UnWatchResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	chanItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.UnWatchResponse{
			Code:   project_channel_api.UnWatchResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	//检测是否在频道中
	exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.UnWatchResponse{
			Code:   project_channel_api.UnWatchResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//是否已经关注
	exist, err = channel_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.ChannelId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.UnWatchResponse{
			Code: project_channel_api.UnWatchResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = channel_dao.WatchInfoDao.Remove(sessCtx, sessionItem.UserId, req.ProjectId, req.ChannelId)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.UnWatchResponse{
			Code: project_channel_api.UnWatchResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUnWatchChannelEvent(sessionItem, projectItem, chanItem)
	return ret.(*project_channel_api.UnWatchResponse), nil
}
