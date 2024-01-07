package project_chat_api_serv

import (
	"context"
	"math"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/chat_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/api-server/dao/user_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/notices/notices_chat"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_chat_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *ProjectChatApiImpl) CreateGroup(ctx context.Context, req *project_chat_api.CreateGroupRequest) (*project_chat_api.CreateGroupResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_chat_api.CreateGroupResponse{
			Code:   project_chat_api.CreateGroupResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_chat_api.CreateGroupResponse{
			Code:   project_chat_api.CreateGroupResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_chat_api.CreateGroupResponse{
			Code:   project_chat_api.CreateGroupResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	memberUserIdMap := map[string]bool{sessionItem.UserId: true}
	for _, memberUserId := range req.MemberUserIdList {
		memberUserIdMap[memberUserId] = true
	}

	for memberUserId := range memberUserIdMap {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, memberUserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_chat_api.CreateGroupResponse{
				Code:   project_chat_api.CreateGroupResponse_CODE_NO_MEMBER,
				ErrMsg: "项目成员不存在",
			}, nil
		}
	}

	chatGroupId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = chat_dao.GroupDao.Insert(sessCtx, &chat_dao.ChatGroupInfoDbItem{
			ChatGroupId: chatGroupId,
			ProjectId:   req.ProjectId,
			Title:       req.Title,
			System:      false,
			OwnerUserId: sessionItem.UserId,
			LastMsgId:   "",
			CreateTime:  nowTime,
		})
		if err != nil {
			return nil, err
		}
		for memberUserId := range memberUserIdMap {
			err = chat_dao.GroupMemberDao.Insert(sessCtx, &chat_dao.MemberDbItem{
				ProjectId:   req.ProjectId,
				ChatGroupId: chatGroupId,
				UserId:      memberUserId,
				UnreadCount: 0,
				LastMsgTime: nowTime,
				JoinTime:    nowTime,
			})
			if err != nil {
				return nil, err
			}
		}
		return &project_chat_api.CreateGroupResponse{
			Code:        project_chat_api.CreateGroupResponse_CODE_OK,
			ChatGroupId: chatGroupId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	for memberUserId := range memberUserIdMap {
		api_common.SendNoticeToUser(ctx, memberUserId, &notices_chat.UpdateGroupMemberNotice{
			ProjectId:   req.ProjectId,
			ChatGroupId: chatGroupId,
		})
	}

	return ret.(*project_chat_api.CreateGroupResponse), nil
}

func (apiImpl *ProjectChatApiImpl) UpdateGroup(ctx context.Context, req *project_chat_api.UpdateGroupRequest) (*project_chat_api.UpdateGroupResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_chat_api.UpdateGroupResponse{
			Code:   project_chat_api.UpdateGroupResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_chat_api.UpdateGroupResponse{
			Code:   project_chat_api.UpdateGroupResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_chat_api.UpdateGroupResponse{
			Code:   project_chat_api.UpdateGroupResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	groupItem, err := chat_dao.GroupDao.Get(ctx, req.ProjectId, req.ChatGroupId)
	if err != nil {
		return &project_chat_api.UpdateGroupResponse{
			Code:   project_chat_api.UpdateGroupResponse_CODE_NO_CHAT_GROUP,
			ErrMsg: "沟通群不存在",
		}, nil
	}
	userPerm := apiImpl.calcUserPerm(groupItem, sessionItem.UserId, projectItem, roleItem)
	if !userPerm.CanUpdate {
		return &project_chat_api.UpdateGroupResponse{
			Code:   project_chat_api.UpdateGroupResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = chat_dao.GroupDao.UpdateTitle(sessCtx, req.ProjectId, req.ChatGroupId, req.Title)
		if err != nil {
			return nil, err
		}
		return &project_chat_api.UpdateGroupResponse{
			Code: project_chat_api.UpdateGroupResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	memberItemList, err := chat_dao.GroupMemberDao.ListMember(ctx, req.ProjectId, req.ChatGroupId)
	if err == nil {
		for _, memberItem := range memberItemList {
			api_common.SendNoticeToUser(ctx, memberItem.UserId, &notices_chat.UpdateGroupNotice{
				ProjectId:   req.ProjectId,
				ChatGroupId: req.ChatGroupId,
			})
		}
	}
	return ret.(*project_chat_api.UpdateGroupResponse), nil
}

func (apiImpl *ProjectChatApiImpl) RemoveGroup(ctx context.Context, req *project_chat_api.RemoveGroupRequest) (*project_chat_api.RemoveGroupResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_chat_api.RemoveGroupResponse{
			Code:   project_chat_api.RemoveGroupResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_chat_api.RemoveGroupResponse{
			Code:   project_chat_api.RemoveGroupResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_chat_api.RemoveGroupResponse{
			Code:   project_chat_api.RemoveGroupResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	groupItem, err := chat_dao.GroupDao.Get(ctx, req.ProjectId, req.ChatGroupId)
	if err != nil {
		return &project_chat_api.RemoveGroupResponse{
			Code: project_chat_api.RemoveGroupResponse_CODE_OK,
		}, nil
	}
	userPerm := apiImpl.calcUserPerm(groupItem, sessionItem.UserId, projectItem, roleItem)
	if !userPerm.CanRemove {
		return &project_chat_api.RemoveGroupResponse{
			Code:   project_chat_api.RemoveGroupResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//只移除项目成员
		err = chat_dao.GroupMemberDao.RemoveByChatGroup(sessCtx, req.ProjectId, req.ChatGroupId)
		if err != nil {
			return nil, err
		}
		return &project_chat_api.RemoveGroupResponse{
			Code: project_chat_api.RemoveGroupResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_chat.LeaveGroupNotice{
		ProjectId:   req.ProjectId,
		ChatGroupId: req.ChatGroupId,
	})
	return ret.(*project_chat_api.RemoveGroupResponse), nil
}

func (apiImpl *ProjectChatApiImpl) GetGroup(ctx context.Context, req *project_chat_api.GetGroupRequest) (*project_chat_api.GetGroupResponse, error) {
	emptyInfo := &project_chat_api.ChatGroupInfo{
		LastMsgList: []*project_chat_api.ChatMsgInfo{},
		UserPerm:    &project_chat_api.UserPerm{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_chat_api.GetGroupResponse{
			Code:      project_chat_api.GetGroupResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			ChatGroup: emptyInfo,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_chat_api.GetGroupResponse{
			Code:      project_chat_api.GetGroupResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			ChatGroup: emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_chat_api.GetGroupResponse{
			Code:      project_chat_api.GetGroupResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			ChatGroup: emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	memberItem, _ := chat_dao.GroupMemberDao.Get(ctx, req.ProjectId, req.ChatGroupId, sessionItem.UserId) //skip error check

	if !(sessionItem.UserId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin) {
		if memberItem == nil {
			return &project_chat_api.GetGroupResponse{
				Code:      project_chat_api.GetGroupResponse_CODE_NO_PERMISSION,
				ErrMsg:    "没有权限",
				ChatGroup: emptyInfo,
			}, nil
		}
	}
	groupItem, err := chat_dao.GroupDao.Get(ctx, req.ProjectId, req.ChatGroupId)
	if err != nil {
		return &project_chat_api.GetGroupResponse{
			Code:      project_chat_api.GetGroupResponse_CODE_NO_CHAT_GROUP,
			ErrMsg:    "沟通群不存在",
			ChatGroup: emptyInfo,
		}, nil
	}

	lastMsgList := []*project_chat_api.ChatMsgInfo{}
	if groupItem.LastMsgId != "" {
		msgItem, err := dao.MsgDataDao.Get(ctx, groupItem.LastMsgId)
		if err != nil {
			return nil, err
		}
		msgInfo := &project_chat_api.ChatMsgInfo{
			ChatMsgId:  msgItem.MsgId,
			Content:    msgItem.Content,
			SendUserId: msgItem.CreateUserId,
			SendTime:   msgItem.CreateTime,
		}
		lastMsgList = append(lastMsgList, msgInfo)
	}

	userIdList := []string{groupItem.OwnerUserId}
	for _, lastMsg := range lastMsgList {
		userIdList = append(userIdList, lastMsg.SendUserId)
	}

	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}

	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	for _, lastMsg := range lastMsgList {
		userItem, ok := userItemMap[lastMsg.SendUserId]
		if ok {
			lastMsg.SendDisplayName = userItem.BasicInfo.DisplayName
			lastMsg.SendLogoUri = userItem.BasicInfo.LogoUri
		}
	}
	groupInfo := groupItem.ToChatGroupInfo(apiImpl.calcUserPerm(groupItem, sessionItem.UserId, projectItem, roleItem), lastMsgList)

	userItem, ok := userItemMap[groupItem.OwnerUserId]
	if ok {
		groupInfo.OwnerDisplayName = userItem.BasicInfo.DisplayName
		groupInfo.OwnerLogoUri = userItem.BasicInfo.LogoUri
	}
	//调整sortValue
	if projectItem.DefaultChatGroupId == groupInfo.ChatGroupId {
		groupInfo.SortValue = math.MaxInt64
	} else {
		if len(groupInfo.LastMsgList) > 0 {
			groupInfo.SortValue = groupInfo.LastMsgList[0].SendTime
		}
	}
	return &project_chat_api.GetGroupResponse{
		Code:      project_chat_api.GetGroupResponse_CODE_OK,
		ChatGroup: groupInfo,
	}, nil
}

func (apiImpl *ProjectChatApiImpl) ListGroup(ctx context.Context, req *project_chat_api.ListGroupRequest) (*project_chat_api.ListGroupResponse, error) {
	emptyList := []*project_chat_api.ChatGroupInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_chat_api.ListGroupResponse{
			Code:   project_chat_api.ListGroupResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_chat_api.ListGroupResponse{
			Code:          project_chat_api.ListGroupResponse_CODE_NO_PROJECT,
			ErrMsg:        "项目不存在",
			ChatGroupList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_chat_api.ListGroupResponse{
			Code:          project_chat_api.ListGroupResponse_CODE_NO_PERMISSION,
			ErrMsg:        "没有权限",
			ChatGroupList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	skipChatGroupId := ""
	if req.SkipSystemGroup {
		skipChatGroupId = projectItem.DefaultChatGroupId
	}

	memberItemList, err := chat_dao.GroupMemberDao.ListChatGroup(ctx, req.ProjectId, sessionItem.UserId, skipChatGroupId)
	if err != nil {
		return nil, err
	}

	groupIdList := []string{}
	for _, memberItem := range memberItemList {
		groupIdList = append(groupIdList, memberItem.ChatGroupId)
	}
	groupItemList, err := chat_dao.GroupDao.ListById(ctx, req.ProjectId, groupIdList)
	if err != nil {
		return nil, err
	}
	groupItemMap := map[string]*chat_dao.ChatGroupInfoDbItem{}
	for _, groupItem := range groupItemList {
		groupItemMap[groupItem.ChatGroupId] = groupItem
	}
	//获取lastMsg
	msgIdList := []string{}
	for _, groupItem := range groupItemList {
		if groupItem.LastMsgId != "" {
			msgIdList = append(msgIdList, groupItem.LastMsgId)
		}
	}
	msgItemList, err := dao.MsgDataDao.ListById(ctx, msgIdList)
	if err != nil {
		return nil, err
	}

	msgItemMap := map[string]*dao.MsgDataDBItem{}
	for _, msgItem := range msgItemList {
		msgItemMap[msgItem.MsgId] = msgItem
	}
	//获取用户信息
	userIdList := []string{}
	for _, msgItem := range msgItemList {
		userIdList = append(userIdList, msgItem.CreateUserId)
	}
	for _, groupItem := range groupItemList {
		userIdList = append(userIdList, groupItem.OwnerUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//生成结果
	groupInfoList := []*project_chat_api.ChatGroupInfo{}
	for _, memberItem := range memberItemList {
		groupItem, ok := groupItemMap[memberItem.ChatGroupId]
		if !ok {
			continue
		}
		groupInfo := groupItem.ToChatGroupInfo(apiImpl.calcUserPerm(groupItem, sessionItem.UserId, projectItem, roleItem), []*project_chat_api.ChatMsgInfo{})
		userItem, ok := userItemMap[groupItem.OwnerUserId]
		if ok {
			groupInfo.OwnerDisplayName = userItem.BasicInfo.DisplayName
			groupInfo.OwnerLogoUri = userItem.BasicInfo.LogoUri
		}
		if groupItem.LastMsgId != "" {
			msgItem, ok := msgItemMap[groupItem.LastMsgId]
			if ok {
				msgInfo := &project_chat_api.ChatMsgInfo{
					ChatMsgId:  msgItem.MsgId,
					Content:    msgItem.Content,
					SendUserId: msgItem.CreateUserId,
					SendTime:   msgItem.CreateTime,
				}
				userItem, ok = userItemMap[msgItem.CreateUserId]
				if ok {
					msgInfo.SendDisplayName = userItem.BasicInfo.DisplayName
					msgInfo.SendLogoUri = userItem.BasicInfo.LogoUri
				}
				groupInfo.LastMsgList = append(groupInfo.LastMsgList, msgInfo)
			}
		}
		//调整sortValue
		if projectItem.DefaultChatGroupId == groupInfo.ChatGroupId {
			groupInfo.SortValue = math.MaxInt64
		} else {
			if len(groupInfo.LastMsgList) > 0 {
				groupInfo.SortValue = groupInfo.LastMsgList[0].SendTime
			}
		}
		groupInfoList = append(groupInfoList, groupInfo)
	}
	return &project_chat_api.ListGroupResponse{
		Code:          project_chat_api.ListGroupResponse_CODE_OK,
		ChatGroupList: groupInfoList,
	}, nil
}
