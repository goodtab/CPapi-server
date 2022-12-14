package project_channel_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/expert_qa_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/dao/search_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectChannelApiImpl) insertMsg(ctx context.Context, projectId, msgId, sendUserId string,
	chanItem *channel_dao.ChannelInfoDbItem, basicMsg *project_channel_api.BasicMsg, nowTime int64) ([]*project_dao.MemberInfoDbItem, error) {
	//创建msgData
	err := dao.MsgDataDao.Insert(ctx, &dao.MsgDataDBItem{
		MsgId:          msgId,
		Content:        basicMsg.MsgData,
		CreateUserId:   sendUserId,
		CreateUserType: int32(project_channel_api.SENDER_TYPE_SENDER_TYPE_MEMBER),
		CreateTime:     nowTime,
	})
	if err != nil {
		return nil, err
	}
	reminderInfo := channel_dao.MsgReminderInfoDbItem{
		ReminderAll:       basicMsg.RemindInfo.ReminderAll,
		ExtraReminderList: basicMsg.RemindInfo.ExtraReminderList,
	}
	err = channel_dao.MsgDao.Insert(ctx, &channel_dao.MsgDbItem{
		MsgId:     msgId,
		ProjectId: projectId,
		ChannelId: chanItem.ChannelId,
		BasicMsg: channel_dao.BasicMsgDbItem{
			RefMsgId:   basicMsg.RefMsgId,
			RemindInfo: reminderInfo,
			LinkType:   int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_NONE),
			LinkDestId: "",
		},
		SenderUserId:  sendUserId,
		SenderType:    int32(project_channel_api.SENDER_TYPE_SENDER_TYPE_MEMBER),
		SendTime:      nowTime,
		HasUpdateTime: false,
		UpdateTime:    0,
	})
	if err != nil {
		return nil, err
	}
	//增加未读数量
	err = channel_dao.ChannelMemberInfoDao.IncUnReadMsgCount(ctx, projectId, chanItem.ChannelId)
	if err != nil {
		return nil, err
	}
	//更新lastMsgId
	err = channel_dao.ChannelStateDao.UpdateLastMsgId(ctx, chanItem.ChannelId, msgId)
	if err != nil {
		return nil, err
	}
	//处理提到我的
	memberUserIdList := []string{}
	if basicMsg.RemindInfo.ReminderAll {
		memberItemList, err := channel_dao.ChannelMemberInfoDao.ListMember(ctx, projectId, chanItem.ChannelId)
		if err != nil {
			return nil, err
		}
		for _, memberItem := range memberItemList {
			memberUserIdList = append(memberUserIdList, memberItem.MemberUserId)
		}
	} else {
		memberUserIdList = basicMsg.RemindInfo.ExtraReminderList
	}
	//发送消息到每个成员的通知频道
	memberItemList, err := project_dao.MemberInfoDao.ListMemberById(ctx, projectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	err = api_common.AddReminderMsg(ctx, msgId, sendUserId, memberItemList, reminderInfo, project_channel_api.MSG_LINK_TYPE_MSG_LINK_CHANNEL, chanItem.ChannelId, false)
	if err != nil {
		return nil, err
	}
	return memberItemList, nil
}

func (apiImpl *ProjectChannelApiImpl) SendMsg(ctx context.Context, req *project_channel_api.SendMsgRequest) (*project_channel_api.SendMsgResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.SendMsgResponse{
			Code:   project_channel_api.SendMsgResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_channel_api.SendMsgResponse{
			Code:   project_channel_api.SendMsgResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	chanItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.SendMsgResponse{
			Code:   project_channel_api.SendMsgResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	//检测是否在频道中
	exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.SendMsgResponse{
			Code:   project_channel_api.SendMsgResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if req.Msg.RefMsgId != "" {
		exist, err = channel_dao.MsgDao.Exist(ctx, req.ProjectId, req.ChannelId, req.Msg.RefMsgId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_channel_api.SendMsgResponse{
				Code:   project_channel_api.SendMsgResponse_CODE_NO_REF_MSG,
				ErrMsg: "引用消息不存在",
			}, nil
		}
	}

	nowTime := time.Now().UnixNano() / 1e6
	msgId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	remindMemberItemList := []*project_dao.MemberInfoDbItem{}
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		remindMemberItemList, err = apiImpl.insertMsg(sessCtx, req.ProjectId, msgId, sessionItem.UserId, chanItem, req.Msg, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.SendMsgResponse{
			Code:  project_channel_api.SendMsgResponse_CODE_OK,
			MsgId: msgId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, req.ChannelId, &notices_project.NewMsgNotice{
		ProjectId: req.ProjectId,
		ChannelId: req.ChannelId,
	})

	//发送reminder信息
	for _, remindMemberItem := range remindMemberItemList {
		api_common.SendNoticeToUser(ctx, remindMemberItem.MemberUserId, &notices_project.NewMsgNotice{
			ProjectId: remindMemberItem.ProjectId,
			ChannelId: remindMemberItem.ReminderChannelId,
		})
		api_common.SendNoticeToUser(ctx, remindMemberItem.MemberUserId, &notices_project.ReminderNotice{
			ProjectName: projectItem.BasicInfo.ProjectName,
			LinkType:    int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_CHANNEL),
			LinkTitle:   chanItem.BasicInfo.ChannelName,
		})
	}

	//更新搜索索引
	go search_dao.ChannelMsgIndexDao.Update(msgId, &search_dao.ChannelMsgIndexDbItem{
		ProjectId: req.ProjectId,
		TimeStamp: nowTime,
		Content:   req.Msg.MsgData,
		ChannelId: req.ChannelId,
	})

	return ret.(*project_channel_api.SendMsgResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) updateMsg(ctx context.Context, projectId, msgId, sendUserId string,
	chanItem *channel_dao.ChannelInfoDbItem, basicMsg *project_channel_api.BasicMsg, nowTime int64) ([]*project_dao.MemberInfoDbItem, error) {
	err := dao.MsgDataDao.Update(ctx, msgId, basicMsg.MsgData)
	if err != nil {
		return nil, err
	}
	reminderInfo := channel_dao.MsgReminderInfoDbItem{
		ReminderAll:       basicMsg.RemindInfo.ReminderAll,
		ExtraReminderList: basicMsg.RemindInfo.ExtraReminderList,
	}
	err = channel_dao.MsgDao.Update(ctx, projectId, chanItem.ChannelId, msgId, &channel_dao.BasicMsgDbItem{
		RefMsgId:   basicMsg.RefMsgId,
		RemindInfo: reminderInfo,
		LinkType:   int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_NONE),
		LinkDestId: "",
	}, nowTime)
	if err != nil {
		return nil, err
	}
	//处理提到我的
	memberUserIdList := []string{}
	if basicMsg.RemindInfo.ReminderAll {
		memberItemList, err := channel_dao.ChannelMemberInfoDao.ListMember(ctx, projectId, chanItem.ChannelId)
		if err != nil {
			return nil, err
		}
		for _, memberItem := range memberItemList {
			memberUserIdList = append(memberUserIdList, memberItem.MemberUserId)
		}
	} else {
		memberUserIdList = basicMsg.RemindInfo.ExtraReminderList
	}
	//发送消息到每个成员的通知频道
	memberItemList, err := project_dao.MemberInfoDao.ListMemberById(ctx, projectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	err = api_common.AddReminderMsg(ctx, msgId, sendUserId, memberItemList, reminderInfo, project_channel_api.MSG_LINK_TYPE_MSG_LINK_CHANNEL, chanItem.ChannelId, true)
	if err != nil {
		return nil, err
	}
	return memberItemList, nil
}

func (apiImpl *ProjectChannelApiImpl) UpdateMsg(ctx context.Context, req *project_channel_api.UpdateMsgRequest) (*project_channel_api.UpdateMsgResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.UpdateMsgResponse{
			Code:   project_channel_api.UpdateMsgResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.UpdateMsgResponse{
			Code:   project_channel_api.UpdateMsgResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	chanItem, err := channel_dao.ChannelInfoDao.Get(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return &project_channel_api.UpdateMsgResponse{
			Code:   project_channel_api.UpdateMsgResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	//检测是否在频道中
	exist, err = channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.UpdateMsgResponse{
			Code:   project_channel_api.UpdateMsgResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if req.Msg.RefMsgId != "" {
		exist, err = channel_dao.MsgDao.Exist(ctx, req.ProjectId, req.ChannelId, req.Msg.RefMsgId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_channel_api.UpdateMsgResponse{
				Code:   project_channel_api.UpdateMsgResponse_CODE_NO_REF_MSG,
				ErrMsg: "引用消息不存在",
			}, nil
		}
	}
	//检查消息是否存在
	msgItem, err := channel_dao.MsgDao.GetMsg(ctx, req.ProjectId, req.ChannelId, req.MsgId)
	if err != nil {
		return &project_channel_api.UpdateMsgResponse{
			Code:   project_channel_api.UpdateMsgResponse_CODE_NO_MSG,
			ErrMsg: "消息不存在",
		}, nil
	}
	if msgItem.SenderUserId != sessionItem.UserId {
		return &project_channel_api.UpdateMsgResponse{
			Code:   project_channel_api.UpdateMsgResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if (time.Now().UnixNano()/1e6)-msgItem.SendTime > 1800*1000 { //半个小时
		return &project_channel_api.UpdateMsgResponse{
			Code:   project_channel_api.UpdateMsgResponse_CODE_TOO_OLD_MSG,
			ErrMsg: "只能修改最新的消息",
		}, nil
	}
	oldMemberItemList := []*project_dao.MemberInfoDbItem{}
	if msgItem.BasicMsg.RemindInfo.ReminderAll {
		oldMemberItemList, err = project_dao.MemberInfoDao.ListMember(ctx, req.ProjectId, false, false)
		if err != nil {
			return nil, err
		}
	} else if len(msgItem.BasicMsg.RemindInfo.ExtraReminderList) > 0 {
		oldMemberItemList, err = project_dao.MemberInfoDao.ListMemberById(ctx, req.ProjectId, msgItem.BasicMsg.RemindInfo.ExtraReminderList)
		if err != nil {
			return nil, err
		}
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	remindMemberItemList := []*project_dao.MemberInfoDbItem{}
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		if len(oldMemberItemList) > 0 {
			err = api_common.RemoveReminderMsg(sessCtx, req.MsgId, oldMemberItemList)
			if err != nil {
				return nil, err
			}
		}
		remindMemberItemList, err = apiImpl.updateMsg(sessCtx, req.ProjectId, req.MsgId, sessionItem.UserId, chanItem, req.Msg, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.UpdateMsgResponse{
			Code: project_channel_api.UpdateMsgResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, req.ChannelId, &notices_project.UpdateMsgNotice{
		ProjectId: req.ProjectId,
		ChannelId: req.ChannelId,
		MsgId:     req.MsgId,
	})
	//发送reminder信息
	for _, remindMemberItem := range remindMemberItemList {
		api_common.SendNoticeToUser(ctx, remindMemberItem.MemberUserId, &notices_project.UpdateMsgNotice{
			ProjectId: remindMemberItem.ProjectId,
			ChannelId: remindMemberItem.ReminderChannelId,
			MsgId:     req.MsgId,
		})
	}
	//更新搜索索引
	go search_dao.ChannelMsgIndexDao.Update(req.MsgId, &search_dao.ChannelMsgIndexDbItem{
		ProjectId: req.ProjectId,
		TimeStamp: msgItem.SendTime,
		Content:   req.Msg.MsgData,
		ChannelId: req.ChannelId,
	})
	return ret.(*project_channel_api.UpdateMsgResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) GetMsg(ctx context.Context, req *project_channel_api.GetMsgRequest) (*project_channel_api.GetMsgResponse, error) {
	emptyMsg := &project_channel_api.Msg{
		BasicMsg: &project_channel_api.BasicMsg{
			RemindInfo: &project_channel_api.MsgReminderInfo{
				ExtraReminderList: []string{},
			},
		},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.GetMsgResponse{
			Code:   project_channel_api.GetMsgResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Msg:    emptyMsg,
		}, nil
	}
	//检测是否在频道中
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.GetMsgResponse{
			Code:   project_channel_api.GetMsgResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Msg:    emptyMsg,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.GetMsgResponse{
			Code:   project_channel_api.GetMsgResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Msg:    emptyMsg,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_channel_api.GetMsgResponse{
				Code:   project_channel_api.GetMsgResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
				Msg:    emptyMsg,
			}, nil
		}
	}
	msgItem, err := channel_dao.MsgDao.GetMsg(ctx, req.ProjectId, req.ChannelId, req.MsgId)
	if err != nil {
		return &project_channel_api.GetMsgResponse{
			Code:   project_channel_api.GetMsgResponse_CODE_NO_MSG,
			ErrMsg: "消息不存在",
			Msg:    emptyMsg,
		}, nil
	}
	msgList, err := apiImpl.extendMsgInfo(ctx, req.ProjectId, []*channel_dao.MsgDbItem{msgItem})
	if err != nil {
		return nil, err
	}
	if len(msgList) == 0 {
		return &project_channel_api.GetMsgResponse{
			Code:   project_channel_api.GetMsgResponse_CODE_NO_MSG,
			ErrMsg: "消息不存在",
			Msg:    emptyMsg,
		}, nil
	}
	return &project_channel_api.GetMsgResponse{
		Code: project_channel_api.GetMsgResponse_CODE_OK,
		Msg:  msgList[0],
	}, nil
}

func (apiImpl *ProjectChannelApiImpl) ListMsg(ctx context.Context, req *project_channel_api.ListMsgRequest) (*project_channel_api.ListMsgResponse, error) {
	emptyList := []*project_channel_api.Msg{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.ListMsgResponse{
			Code:    project_channel_api.ListMsgResponse_CODE_WRONG_SESSION,
			ErrMsg:  "会话不存在",
			MsgList: emptyList,
		}, nil
	}
	//检测是否在频道中
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.ListMsgResponse{
			Code:    project_channel_api.ListMsgResponse_CODE_NO_PROJECT,
			ErrMsg:  "项目不存在",
			MsgList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.ListMsgResponse{
			Code:    project_channel_api.ListMsgResponse_CODE_NO_PERMISSION,
			ErrMsg:  "没有权限",
			MsgList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_channel_api.ListMsgResponse{
				Code:    project_channel_api.ListMsgResponse_CODE_NO_PERMISSION,
				ErrMsg:  "没有权限",
				MsgList: emptyList,
			}, nil
		}
	}
	var referSendTime int64
	if req.ReferMsgId == "" {
		if req.ListMsgType == project_channel_api.LIST_MSG_TYPE_LIST_MSG_TYPE_AFTER {
			referSendTime = time.Now().Add(-72*time.Hour).UnixNano() / 1e6
		} else if req.ListMsgType == project_channel_api.LIST_MSG_TYPE_LIST_MSG_TYPE_BEFORE {
			referSendTime = time.Now().UnixNano() / 1e6
		}
	} else {
		referMsgItem, err := channel_dao.MsgDao.GetMsg(ctx, req.ProjectId, req.ChannelId, req.ReferMsgId)
		if err != nil {
			return nil, err
		}
		referSendTime = referMsgItem.SendTime
	}
	msgItemList, err := channel_dao.MsgDao.List(ctx, req.ProjectId, req.ChannelId, referSendTime, req.IncludeRefMsg, req.ListMsgType, int64(req.Limit))
	if err != nil {
		return nil, err
	}
	msgList, err := apiImpl.extendMsgInfo(ctx, req.ProjectId, msgItemList)
	if err != nil {
		return nil, err
	}
	//获取lastMsgId
	stateItem, err := channel_dao.ChannelStateDao.Get(ctx, req.ChannelId)
	if err != nil {
		return nil, err
	}

	return &project_channel_api.ListMsgResponse{
		Code:      project_channel_api.ListMsgResponse_CODE_OK,
		MsgList:   msgList,
		LastMsgId: stateItem.LastMsgId,
	}, nil
}

func (apiImpl *ProjectChannelApiImpl) extendMsgInfo(ctx context.Context, projectId string, msgItemList []*channel_dao.MsgDbItem) ([]*project_channel_api.Msg, error) {
	//获取msg data
	msgIdList := []string{}
	linkIssueIdList := []string{}
	linkChannelIdList := []string{}
	linkExpertQuestionIdList := []string{}
	linkRobotIdList := []string{}
	for _, msgItem := range msgItemList {
		msgIdList = append(msgIdList, msgItem.MsgId)
		if msgItem.BasicMsg.RefMsgId != "" {
			msgIdList = append(msgIdList, msgItem.BasicMsg.RefMsgId)
		}
		if msgItem.BasicMsg.LinkDestId == "" {
			continue
		}
		if msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_TASK) {
			linkIssueIdList = append(linkIssueIdList, msgItem.BasicMsg.LinkDestId)
		} else if msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_BUG) {
			linkIssueIdList = append(linkIssueIdList, msgItem.BasicMsg.LinkDestId)
		} else if msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_CHANNEL) {
			linkChannelIdList = append(linkChannelIdList, msgItem.BasicMsg.LinkDestId)
		} else if msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_EXPERT_QA) {
			linkExpertQuestionIdList = append(linkExpertQuestionIdList, msgItem.BasicMsg.LinkDestId)
		} else if msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_ROBOT_METRIC) {
			linkRobotIdList = append(linkRobotIdList, msgItem.BasicMsg.LinkDestId)
		}
	}
	tmpMap, err := dao.MsgDataDao.ListById(ctx, msgIdList)
	if err != nil {
		return nil, err
	}
	memberUserIdList := []string{}
	for _, msgDataItem := range tmpMap {
		memberUserIdList = append(memberUserIdList, msgDataItem.CreateUserId)
	}
	//获取link相关信息
	issueItemMap, err := apiImpl.getIssueItemMap(ctx, projectId, linkIssueIdList)
	if err != nil {
		return nil, err
	}
	channelItemMap, err := apiImpl.getChannelItemMap(ctx, projectId, linkChannelIdList)
	if err != nil {
		return nil, err
	}
	questionItemMap, err := apiImpl.getExpertQuestionItemMap(ctx, projectId, linkExpertQuestionIdList)
	if err != nil {
		return nil, err
	}
	//获取成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, projectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//获取机器人信息
	robotItemMap, err := apiImpl.getRobotItemMap(ctx, projectId, linkRobotIdList)
	msgList := []*project_channel_api.Msg{}
	for _, msgItem := range msgItemList {
		msgContent := ""
		msgDataItem := tmpMap[msgItem.MsgId]
		if msgDataItem != nil {
			msgContent = msgDataItem.Content
		}
		logoUri := ""
		displayName := ""
		memberInfo, ok := memberInfoMap[msgItem.SenderUserId]
		if ok {
			logoUri = memberInfo.LogoUri
			displayName = memberInfo.DisplayName
		}
		msgInfo := msgItem.ToMsg(msgContent, logoUri, displayName)
		//补充ref相关内容
		if msgItem.BasicMsg.RefMsgId != "" {
			refMsgDataItem, ok := tmpMap[msgItem.BasicMsg.RefMsgId]
			if ok {
				msgInfo.RefMsgData = refMsgDataItem.Content
				memberInfo, ok = memberInfoMap[refMsgDataItem.CreateUserId]
				if ok {
					msgInfo.RefUserLogoUri = memberInfo.LogoUri
					msgInfo.RefUserDisplayName = memberInfo.DisplayName
				}
			}
		}
		if msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_TASK) || msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_BUG) {
			destIssueItem, ok := issueItemMap[msgItem.BasicMsg.LinkDestId]
			if ok {
				msgInfo.LinkDestTitle = destIssueItem.BasicInfo.Title
			}
		} else if msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_CHANNEL) {
			destChannelItem, ok := channelItemMap[msgItem.BasicMsg.LinkDestId]
			if ok {
				msgInfo.LinkDestTitle = destChannelItem.BasicInfo.ChannelName
			}
		} else if msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_EXPERT_QA) {
			destQuestionItem, ok := questionItemMap[msgItem.BasicMsg.LinkDestId]
			if ok {
				msgInfo.LinkDestTitle = destQuestionItem.Title
			}
		} else if msgItem.BasicMsg.LinkType == int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_ROBOT_METRIC) {
			destRobotItem, ok := robotItemMap[msgItem.BasicMsg.LinkDestId]
			if ok {
				msgInfo.LinkDestTitle = destRobotItem.BasicInfo.Name
			}
		}
		msgList = append(msgList, msgInfo)
	}
	return msgList, nil
}

func (apiImpl *ProjectChannelApiImpl) getIssueItemMap(ctx context.Context, projectId string, linkIssueIdList []string) (map[string]*issue_dao.IssueInfoDbItem, error) {
	issueItemList, err := issue_dao.IssueDao.ListById(ctx, projectId, linkIssueIdList)
	if err != nil {
		return nil, err
	}
	retMap := map[string]*issue_dao.IssueInfoDbItem{}
	for _, issueItem := range issueItemList {
		retMap[issueItem.IssueId] = issueItem
	}
	return retMap, nil
}

func (apiImpl *ProjectChannelApiImpl) getChannelItemMap(ctx context.Context, projectId string, linkChannelIdList []string) (map[string]*channel_dao.ChannelInfoDbItem, error) {
	channelItemList, err := channel_dao.ChannelInfoDao.ListById(ctx, projectId, linkChannelIdList)
	if err != nil {
		return nil, err
	}
	retMap := map[string]*channel_dao.ChannelInfoDbItem{}
	for _, channelItem := range channelItemList {
		retMap[channelItem.ChannelId] = channelItem
	}
	return retMap, nil
}

func (apiImpl *ProjectChannelApiImpl) getRobotItemMap(ctx context.Context, projectId string, linkRobotIdList []string) (map[string]*robot_dao.RobotInfoDbItem, error) {
	robotItemList, err := robot_dao.RobotInfoDao.ListById(ctx, projectId, linkRobotIdList, 0, 99999)
	if err != nil {
		return nil, err
	}
	retMap := map[string]*robot_dao.RobotInfoDbItem{}
	for _, robotItem := range robotItemList {
		retMap[robotItem.RobotId] = robotItem
	}
	return retMap, nil
}

func (apiImpl *ProjectChannelApiImpl) getExpertQuestionItemMap(ctx context.Context, projectId string, linkExpertQuestionIdList []string) (map[string]*expert_qa_dao.QuestionInfoDbItem, error) {
	questionItemList, err := expert_qa_dao.QuestionInfoDao.ListById(ctx, projectId, linkExpertQuestionIdList)
	if err != nil {
		return nil, err
	}
	retMap := map[string]*expert_qa_dao.QuestionInfoDbItem{}
	for _, questionItem := range questionItemList {
		retMap[questionItem.QuestionId] = questionItem
	}
	return retMap, nil
}

func (apiImpl *ProjectChannelApiImpl) ListReadMsgStat(ctx context.Context, req *project_channel_api.ListReadMsgStatRequest) (*project_channel_api.ListReadMsgStatResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.ListReadMsgStatResponse{
			Code:     project_channel_api.ListReadMsgStatResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			StatList: []*project_channel_api.ReadMsgStat{},
		}, nil
	}

	chanMemberItemList, err := channel_dao.ChannelMemberInfoDao.ListByMember(ctx, req.ProjectId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}

	statList := []*project_channel_api.ReadMsgStat{}
	for _, chanMemberItem := range chanMemberItemList {
		statList = append(statList, chanMemberItem.ToReadMsgStat())
	}
	return &project_channel_api.ListReadMsgStatResponse{
		Code:     project_channel_api.ListReadMsgStatResponse_CODE_OK,
		StatList: statList,
	}, nil
}

func (apiImpl *ProjectChannelApiImpl) GetReadMsgStat(ctx context.Context, req *project_channel_api.GetReadMsgStatRequest) (*project_channel_api.GetReadMsgStatResponse, error) {
	emptyStat := &project_channel_api.ReadMsgStat{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.GetReadMsgStatResponse{
			Code:   project_channel_api.GetReadMsgStatResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Stat:   emptyStat,
		}, nil
	}
	memberItem, err := channel_dao.ChannelMemberInfoDao.Get(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return &project_channel_api.GetReadMsgStatResponse{
			Code:   project_channel_api.GetReadMsgStatResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Stat:   emptyStat,
		}, nil
	}

	return &project_channel_api.GetReadMsgStatResponse{
		Code: project_channel_api.GetReadMsgStatResponse_CODE_OK,
		Stat: memberItem.ToReadMsgStat(),
	}, nil
}

func (apiImpl *ProjectChannelApiImpl) ClearUnReadCount(ctx context.Context, req *project_channel_api.ClearUnReadCountRequest) (*project_channel_api.ClearUnReadCountResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.ClearUnReadCountResponse{
			Code:   project_channel_api.ClearUnReadCountResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.ClearUnReadCountResponse{
			Code:   project_channel_api.ClearUnReadCountResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := channel_dao.ChannelMemberInfoDao.ClearUnReadMsgCount(sessCtx, req.ProjectId, req.ChannelId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.ClearUnReadCountResponse{
			Code: project_channel_api.ClearUnReadCountResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_channel_api.ClearUnReadCountResponse), nil
}
