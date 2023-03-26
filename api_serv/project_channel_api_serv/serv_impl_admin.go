package project_channel_api_serv

import (
	"context"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectChannelApiImpl) ListByAdmin(ctx context.Context, req *project_channel_api.ListByAdminRequest) (*project_channel_api.ListByAdminResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.ListByAdminResponse{
			Code:   project_channel_api.ListByAdminResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, memberItem, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.ListByAdminResponse{
			Code:   project_channel_api.ListByAdminResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.ListByAdminResponse{
			Code:   project_channel_api.ListByAdminResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_channel_api.ListByAdminResponse{
			Code:   project_channel_api.ListByAdminResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	myChanIdList, err := channel_dao.ChannelMemberInfoDao.ListIdByMember(ctx, []string{req.ProjectId}, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	myChanIdMap := map[string]bool{}
	for _, myChanId := range myChanIdList {
		myChanIdMap[myChanId] = true
	}

	listParam := &channel_dao.ListChannelInfoAdminParam{
		ProjectId:       req.ProjectId,
		FilterByClosed:  req.FilterByClosed,
		Closed:          req.Closed,
		MyChannelIdList: myChanIdList,
		FilterByScope:   req.FilterByScope,
		ScopeList:       req.ScopeList,
	}

	chItemList, err := channel_dao.ChannelInfoDao.ListByAdmin(ctx, listParam)
	if err != nil {
		return nil, err
	}
	sort.Sort(sort.Reverse(channel_dao.ChannelInfoDbItemList(chItemList)))
	addSystemChan := false
	if !req.FilterByScope {
		addSystemChan = true
	}
	for _, scope := range req.ScopeList {
		if scope == project_channel_api.LIST_CHAN_SCOPE_LIST_CHAN_SCOPE_INCLUDE_ME {
			addSystemChan = true
		}
	}
	retChItemList := []*channel_dao.ChannelInfoDbItem{}
	if addSystemChan {
		//加入default channel
		defaultItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, projectItem.DefaultChannelId)
		if err != nil {
			return nil, err
		}
		//加入通知channel
		reminderItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, memberItem.ReminderChannelId)
		if err != nil {
			return nil, err
		}
		retChItemList = append(retChItemList, defaultItem)
		retChItemList = append(retChItemList, reminderItem)
	}
	retChItemList = append(retChItemList, chItemList...)
	infoList := []*project_channel_api.ChannelInfo{}
	for _, chItem := range retChItemList {
		userChannelPerm := apiImpl.calcUserChannelPerm(projectItem, chItem, sessionItem.UserId, roleItem, myChanIdMap)
		infoList = append(infoList, chItem.ToChannelInfo(userChannelPerm, false))
	}
	return &project_channel_api.ListByAdminResponse{
		Code:     project_channel_api.ListByAdminResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *ProjectChannelApiImpl) JoinByAdmin(ctx context.Context, req *project_channel_api.JoinByAdminRequest) (*project_channel_api.JoinByAdminResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.JoinByAdminResponse{
			Code:   project_channel_api.JoinByAdminResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.JoinByAdminResponse{
			Code:   project_channel_api.JoinByAdminResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.JoinByAdminResponse{
			Code:   project_channel_api.JoinByAdminResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_channel_api.JoinByAdminResponse{
			Code:   project_channel_api.JoinByAdminResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := channel_dao.ChannelInfoDao.Exist(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.JoinByAdminResponse{
			Code:   project_channel_api.JoinByAdminResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	exist, err = channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_channel_api.JoinByAdminResponse{
			Code: project_channel_api.JoinByAdminResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = channel_dao.ChannelMemberInfoDao.Insert(sessCtx, &channel_dao.ChannelMemberInfoDbItem{
			ChannelId:      req.ChannelId,
			MemberUserId:   sessionItem.UserId,
			ProjectId:      req.ProjectId,
			JoinTime:       time.Now().UnixNano(),
			UnReadMsgCount: 0,
		})
		if err != nil {
			return nil, err
		}

		return &project_channel_api.JoinByAdminResponse{
			Code: project_channel_api.JoinByAdminResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_channel_api.JoinByAdminResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) RemoveByAdmin(ctx context.Context, req *project_channel_api.RemoveByAdminRequest) (*project_channel_api.RemoveByAdminResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.RemoveByAdminResponse{
			Code:   project_channel_api.RemoveByAdminResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.RemoveByAdminResponse{
			Code:   project_channel_api.RemoveByAdminResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.RemoveByAdminResponse{
			Code:   project_channel_api.RemoveByAdminResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_channel_api.RemoveByAdminResponse{
			Code:   project_channel_api.RemoveByAdminResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	chanItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.RemoveByAdminResponse{
			Code:   project_channel_api.RemoveByAdminResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	//检查是否市孤儿频道
	memberIdList, err := channel_dao.ChannelMemberInfoDao.ListMemberId(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return nil, err
	}
	if len(memberIdList) != 0 {
		return &project_channel_api.RemoveByAdminResponse{
			Code:   project_channel_api.RemoveByAdminResponse_CODE_NOT_ORPHAN,
			ErrMsg: "只能删除无人频道",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		chanItem.Orphan = true
		err = channel_dao.RemoveChannelInfoDao.Insert(sessCtx, chanItem)
		if err != nil {
			return nil, err
		}
		err = channel_dao.ChannelInfoDao.Remove(sessCtx, req.ProjectId, req.ChannelId)
		if err != nil {
			return nil, err
		}
		err = channel_dao.WatchInfoDao.RemoveByChannel(sessCtx, req.ProjectId, req.ChannelId)
		if err != nil {
			return nil, err
		}
		//清除迭代到频道的关联
		err = issue_dao.SpritDao.ClearChannelId(sessCtx, req.ProjectId, req.ChannelId, nowTime, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.RemoveByAdminResponse{
			Code: project_channel_api.RemoveByAdminResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveByAdminEvent(sessionItem, req, projectItem, chanItem)
	//给所有管理人员发邮件
	api_common.SendNoticeToProjectAdminScope(ctx, req.ProjectId, &notices_project.RemoveChannelNotice{
		ProjectId: req.ProjectId,
		ChannelId: req.ChannelId,
	})
	return ret.(*project_channel_api.RemoveByAdminResponse), nil
}
