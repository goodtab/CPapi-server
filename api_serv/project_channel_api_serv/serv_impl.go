package project_channel_api_serv

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectChannelApiImpl struct {
	project_channel_api.UnimplementedProjectChannelApiServer
}

func (apiImpl *ProjectChannelApiImpl) Create(ctx context.Context, req *project_channel_api.CreateRequest) (*project_channel_api.CreateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.CreateResponse{
			Code:   project_channel_api.CreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.CreateResponse{
			Code:   project_channel_api.CreateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.CreateResponse{
			Code:   project_channel_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_channel_api.CreateResponse{
			Code:   project_channel_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	channelId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	nowTime := time.Now().UnixNano() / 1e6
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddChannel(sessCtx, false, false, nowTime, sessionItem.UserId, channelId, req.ProjectId, req.BasicInfo, req.MemberUserIdList)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.CreateResponse{
			Code:      project_channel_api.CreateResponse_CODE_OK,
			ChannelId: channelId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	apiImpl.addCreateEvent(req, channelId, sessionItem.UserId, sessionItem.DisplayName, projectItem.BasicInfo.ProjectName, nowTime)
	//skip error check
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, channelId, &notices_project.AddChannelNotice{
		ProjectId: req.ProjectId,
		ChannelId: channelId,
	})
	return ret.(*project_channel_api.CreateResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) Update(ctx context.Context, req *project_channel_api.UpdateRequest) (*project_channel_api.UpdateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.UpdateResponse{
			Code:   project_channel_api.UpdateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.UpdateResponse{
			Code:   project_channel_api.UpdateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.UpdateResponse{
			Code:   project_channel_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	channelItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.UpdateResponse{
			Code:   project_channel_api.UpdateResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || channelItem.OwnerUserId == sessionItem.UserId) {
		return &project_channel_api.UpdateResponse{
			Code:   project_channel_api.UpdateResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		return apiImpl.realUpdateChannel(sessCtx, projectItem, channelItem, req, sessionItem.UserId, sessionItem.DisplayName)
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_channel_api.UpdateResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) realUpdateChannel(ctx context.Context, projectItem *project_dao.ProjectInfoDbItem, channelItem *channel_dao.ChannelInfoDbItem, req *project_channel_api.UpdateRequest, userId, displayName string) (*project_channel_api.UpdateResponse, error) {
	//更新channel
	err := channel_dao.ChannelInfoDao.UpdateBasicInfo(ctx, req.ProjectId, req.ChannelId, &channel_dao.BasicChannelInfoDbItem{
		ChannelName: req.BasicInfo.ChannelName,
		PubChannel:  req.BasicInfo.PubChannel,
	})
	if err != nil {
		return nil, err
	}
	nowTime := time.Now().UnixNano() / 1e6
	if (!channelItem.BasicInfo.PubChannel) && req.BasicInfo.PubChannel {
		//把其他成员加上
		memberItemList, err := project_dao.MemberInfoDao.ListMember(ctx, req.ProjectId, true, false)
		if err != nil {
			return nil, err
		}
		for _, memberItem := range memberItemList {
			exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, memberItem.MemberUserId)
			if err != nil {
				return nil, err
			}
			if !exist {
				err = channel_dao.ChannelMemberInfoDao.Insert(ctx, &channel_dao.ChannelMemberInfoDbItem{
					ChannelId:      req.ChannelId,
					MemberUserId:   memberItem.MemberUserId,
					ProjectId:      req.ProjectId,
					JoinTime:       nowTime,
					UnReadMsgCount: 0,
				})
				if err != nil {
					return nil, err
				}
			}
		}
	} else if channelItem.BasicInfo.PubChannel && (!req.BasicInfo.PubChannel) {
		//清除所有成员
		err = channel_dao.ChannelMemberInfoDao.ClearMember(ctx, req.ProjectId, req.ChannelId)
		if err != nil {
			return nil, err
		}
		memberItem, err := project_dao.MemberInfoDao.Get(ctx, req.ProjectId, userId, true, false)
		if err != nil {
			return nil, err
		}
		//增加自己为成员
		err = channel_dao.ChannelMemberInfoDao.Insert(ctx, &channel_dao.ChannelMemberInfoDbItem{
			ChannelId:      req.ChannelId,
			MemberUserId:   memberItem.MemberUserId,
			ProjectId:      req.ProjectId,
			JoinTime:       nowTime,
			UnReadMsgCount: 0,
		})
		if err != nil {
			return nil, err
		}
	}
	apiImpl.addUpdateEvent(req, projectItem, channelItem, userId, displayName)
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, req.ChannelId, &notices_project.UpdateChannelNotice{
		ProjectId: req.ProjectId,
		ChannelId: req.ChannelId,
	})
	return &project_channel_api.UpdateResponse{
		Code: project_channel_api.UpdateResponse_CODE_OK,
	}, nil
}

func (apiImpl *ProjectChannelApiImpl) Open(ctx context.Context, req *project_channel_api.OpenRequest) (*project_channel_api.OpenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.OpenResponse{
			Code:   project_channel_api.OpenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.OpenResponse{
			Code:   project_channel_api.OpenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.OpenResponse{
			Code:   project_channel_api.OpenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_channel_api.OpenResponse{
			Code:   project_channel_api.OpenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	channelItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.OpenResponse{
			Code:   project_channel_api.OpenResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	if !channelItem.Closed {
		return &project_channel_api.OpenResponse{
			Code:   project_channel_api.OpenResponse_CODE_ALLREADY_OPEN,
			ErrMsg: "频道是打开状态",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || channelItem.OwnerUserId == sessionItem.UserId) {
		return &project_channel_api.OpenResponse{
			Code:   project_channel_api.OpenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := channel_dao.ChannelInfoDao.UpdateCloseFlag(sessCtx, req.ProjectId, req.ChannelId, false)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.OpenResponse{
			Code: project_channel_api.OpenResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	apiImpl.addOpenEvent(sessionItem, req, projectItem, channelItem)
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, req.ChannelId, &notices_project.UpdateChannelNotice{
		ProjectId: req.ProjectId,
		ChannelId: req.ChannelId,
	})
	return ret.(*project_channel_api.OpenResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) Close(ctx context.Context, req *project_channel_api.CloseRequest) (*project_channel_api.CloseResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.CloseResponse{
			Code:   project_channel_api.CloseResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.CloseResponse{
			Code:   project_channel_api.CloseResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.CloseResponse{
			Code:   project_channel_api.CloseResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_channel_api.CloseResponse{
			Code:   project_channel_api.CloseResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	channelItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.CloseResponse{
			Code:   project_channel_api.CloseResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	if channelItem.Closed {
		return &project_channel_api.CloseResponse{
			Code:   project_channel_api.CloseResponse_CODE_ALLREADY_CLOSE,
			ErrMsg: "频道是关闭状态",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || channelItem.OwnerUserId == sessionItem.UserId) {
		return &project_channel_api.CloseResponse{
			Code:   project_channel_api.CloseResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if channelItem.SystemChannel { //不能关闭默认频道
		return &project_channel_api.CloseResponse{
			Code:   project_channel_api.CloseResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := channel_dao.ChannelInfoDao.UpdateCloseFlag(sessCtx, req.ProjectId, req.ChannelId, true)
		if err != nil {
			return nil, err
		}
		err = channel_dao.ChannelInfoDao.SetTop(sessCtx, req.ProjectId, req.ChannelId, false)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.CloseResponse{
			Code: project_channel_api.CloseResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	apiImpl.addCloseEvent(sessionItem, req, projectItem, channelItem)
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, req.ChannelId, &notices_project.UpdateChannelNotice{
		ProjectId: req.ProjectId,
		ChannelId: req.ChannelId,
	})
	return ret.(*project_channel_api.CloseResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) Get(ctx context.Context, req *project_channel_api.GetRequest) (*project_channel_api.GetResponse, error) {
	emptyInfo := &project_channel_api.ChannelInfo{
		BasicInfo:       &project_channel_api.BasicChannelInfo{},
		UserChannelPerm: &project_channel_api.UserChannelPerm{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.GetResponse{
			Code:   project_channel_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_channel_api.GetResponse{
			Code:   project_channel_api.GetResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	}
	memberItem, err := project_dao.MemberInfoDao.Get(ctx, req.ProjectId, sessionItem.UserId, true, false)
	if err != nil {
		return &project_channel_api.GetResponse{
			Code:   project_channel_api.GetResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyInfo,
		}, nil
	}
	roleItem, err := project_dao.MemberRoleDao.Get(ctx, req.ProjectId, memberItem.RoleId)
	if err != nil {
		return nil, err
	}
	chanItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.GetResponse{
			Code:   project_channel_api.GetResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
			Info:   emptyInfo,
		}, nil
	}
	myChanIdMap := map[string]bool{}
	exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if exist {
		myChanIdMap[req.ChannelId] = true
	}
	exist, err = channel_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.ChannelId)
	if err != nil {
		return nil, err
	}
	userChannelPerm := apiImpl.calcUserChannelPerm(projectItem, chanItem, sessionItem.UserId, roleItem, myChanIdMap)
	info := chanItem.ToChannelInfo(userChannelPerm, exist)
	return &project_channel_api.GetResponse{
		Code: project_channel_api.GetResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *ProjectChannelApiImpl) List(ctx context.Context, req *project_channel_api.ListRequest) (*project_channel_api.ListResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.ListResponse{
			Code:     project_channel_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: []*project_channel_api.ChannelInfo{},
		}, nil
	}

	memberItem, err := project_dao.MemberInfoDao.Get(ctx, req.ProjectId, sessionItem.UserId, true, false)
	if err != nil {
		return &project_channel_api.ListResponse{
			Code:     project_channel_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: []*project_channel_api.ChannelInfo{},
		}, nil
	}
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_channel_api.ListResponse{
			Code:     project_channel_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: []*project_channel_api.ChannelInfo{},
		}, nil
	}
	roleItem, err := project_dao.MemberRoleDao.Get(ctx, req.ProjectId, memberItem.RoleId)
	if err != nil {
		return nil, err
	}
	chMemberItemList, err := channel_dao.ChannelMemberInfoDao.ListByMember(ctx, req.ProjectId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	chIdList := []string{}
	myChIdMap := map[string]bool{}
	for _, chMemberItem := range chMemberItemList {
		chIdList = append(chIdList, chMemberItem.ChannelId)
		myChIdMap[chMemberItem.ChannelId] = true
	}
	chItemList, err := channel_dao.ChannelInfoDao.List(ctx, req.ProjectId, &channel_dao.ListChannelInfoParam{
		FilterClosed:      req.FilterByClosed,
		Closed:            req.Closed,
		FilterByChannelId: true,
		ChannelIdList:     chIdList,
	})
	if err != nil {
		return nil, err
	}
	sort.Sort(sort.Reverse(channel_dao.ChannelInfoDbItemList(chItemList)))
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
	//获取我的关注信息
	watchItemList, err := channel_dao.WatchInfoDao.ListByUser(ctx, sessionItem.UserId, req.ProjectId)
	if err != nil {
		return nil, err
	}
	watchMap := map[string]bool{}
	for _, watchItem := range watchItemList {
		watchMap[watchItem.ChannelId] = true
	}

	retChItemList := []*channel_dao.ChannelInfoDbItem{defaultItem, reminderItem}
	retChItemList = append(retChItemList, chItemList...)
	infoList := []*project_channel_api.ChannelInfo{}
	for _, chItem := range retChItemList {
		userChannelPerm := apiImpl.calcUserChannelPerm(projectItem, chItem, sessionItem.UserId, roleItem, myChIdMap)
		infoList = append(infoList, chItem.ToChannelInfo(userChannelPerm, watchMap[chItem.ChannelId]))
	}

	return &project_channel_api.ListResponse{
		Code:     project_channel_api.ListResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *ProjectChannelApiImpl) calcUserChannelPerm(projectItem *project_dao.ProjectInfoDbItem, chItem *channel_dao.ChannelInfoDbItem, userId string, roleItem *project_dao.RoleInfoDbItem, myChannelIdMap map[string]bool) *project_channel_api.UserChannelPerm {
	canSetTop := false
	canUpdate := false
	if roleItem.BasicInfo.Admin || projectItem.OwnerUserId == userId {
		canSetTop = true
		canUpdate = true
	}
	if chItem.SystemChannel {
		canSetTop = false
		canUpdate = false
	}
	if chItem.OwnerUserId == userId || roleItem.BasicInfo.Admin {
		return &project_channel_api.UserChannelPerm{
			CanOpen:         chItem.Closed,
			CanClose:        !chItem.Closed && !chItem.SystemChannel,
			CanUpdate:       canUpdate,
			CanAddMember:    !chItem.Closed && !chItem.SystemChannel,
			CanRemoveMember: !chItem.Closed && !chItem.SystemChannel,
			CanLeave:        !(chItem.BasicInfo.PubChannel || chItem.SystemChannel) && myChannelIdMap[chItem.ChannelId],
			CanSetTop:       !chItem.Closed && canSetTop,
			CanRemove:       chItem.Orphan, //只有无人频道可以删除
		}
	}
	return &project_channel_api.UserChannelPerm{
		CanOpen:         false,
		CanClose:        false,
		CanUpdate:       false,
		CanAddMember:    false,
		CanRemoveMember: false,
		CanLeave:        !(chItem.BasicInfo.PubChannel || chItem.SystemChannel),
		CanSetTop:       !chItem.Closed && canSetTop,
		CanRemove:       false,
	}
}

func (apiImpl *ProjectChannelApiImpl) SetTop(ctx context.Context, req *project_channel_api.SetTopRequest) (*project_channel_api.SetTopResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.SetTopResponse{
			Code:   project_channel_api.SetTopResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.SetTopResponse{
			Code:   project_channel_api.SetTopResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.SetTopResponse{
			Code:   project_channel_api.SetTopResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_channel_api.SetTopResponse{
			Code:   project_channel_api.SetTopResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_channel_api.SetTopResponse{
			Code:   project_channel_api.SetTopResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = channel_dao.ChannelInfoDao.SetTop(sessCtx, req.ProjectId, req.ChannelId, true)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.SetTopResponse{
			Code: project_channel_api.SetTopResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_channel_api.SetTopResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) UnsetTop(ctx context.Context, req *project_channel_api.UnsetTopRequest) (*project_channel_api.UnsetTopResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.UnsetTopResponse{
			Code:   project_channel_api.UnsetTopResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.UnsetTopResponse{
			Code:   project_channel_api.UnsetTopResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.UnsetTopResponse{
			Code:   project_channel_api.UnsetTopResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_channel_api.UnsetTopResponse{
			Code:   project_channel_api.UnsetTopResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_channel_api.UnsetTopResponse{
			Code:   project_channel_api.UnsetTopResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = channel_dao.ChannelInfoDao.SetTop(sessCtx, req.ProjectId, req.ChannelId, false)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.UnsetTopResponse{
			Code: project_channel_api.UnsetTopResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_channel_api.UnsetTopResponse), nil
}
