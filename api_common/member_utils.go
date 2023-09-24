package api_common

import (
	"context"

	"github.com/google/uuid"
	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/dao/bulletin_dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/expert_qa_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/dao/short_note_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

func AddMember(ctx context.Context, nowTime int64, projectItem *project_dao.ProjectInfoDbItem, memberUserId, adminRoleId string) error {
	_, err := user_dao.UserInfoDao.Get(ctx, memberUserId)
	if err != nil {
		return err
	}
	exist, err := project_dao.MemberInfoDao.Exist(ctx, projectItem.ProjectId, memberUserId, false, false)
	if err != nil {
		return err
	}
	if exist {
		memberInfo, err := project_dao.MemberInfoDao.Get(ctx, projectItem.ProjectId, memberUserId, false, false)
		if err != nil {
			return err
		}
		if memberInfo.Leaved {
			project_dao.MemberInfoDao.UpdateLeaveFlag(ctx, projectItem.ProjectId, memberUserId, false, projectItem.DefaultRoleId)
		}
	} else {
		roleId := projectItem.DefaultRoleId
		if projectItem.OwnerUserId == memberUserId && adminRoleId != "" {
			roleId = adminRoleId
		}
		reminderChannelId := uuid.NewString()

		err = project_dao.MemberInfoDao.Insert(ctx, &project_dao.MemberInfoDbItem{
			ProjectId:         projectItem.ProjectId,
			MemberUserId:      memberUserId,
			RoleId:            roleId,
			CreateTime:        nowTime,
			UpdateTime:        nowTime,
			Leaved:            false,
			ReminderChannelId: reminderChannelId,
		})
		if err != nil {
			return err
		}
	}
	//处理reminder channel
	memberInfo, err := project_dao.MemberInfoDao.Get(ctx, projectItem.ProjectId, memberUserId, true, false)
	if err != nil {
		return err
	}
	if memberInfo.ReminderChannelId == "" {
		memberInfo.ReminderChannelId = uuid.NewString()
		err = project_dao.MemberInfoDao.UpdateByAdmin(ctx, memberInfo)
		if err != nil {
			return err
		}
	}
	exist, err = channel_dao.ChannelInfoDao.Exist(ctx, projectItem.ProjectId, memberInfo.ReminderChannelId)
	if err != nil {
		return err
	}
	if !exist {
		err = channel_dao.ChannelInfoDao.Insert(ctx, &channel_dao.ChannelInfoDbItem{
			ChannelId: memberInfo.ReminderChannelId,
			ProjectId: projectItem.ProjectId,
			BasicInfo: channel_dao.BasicChannelInfoDbItem{
				ChannelName: "提到我的",
				PubChannel:  false,
			},
			CreateTime:    nowTime,
			UpdateTime:    nowTime,
			Closed:        false,
			OwnerUserId:   memberUserId,
			SystemChannel: true,
			ReadOnly:      true,
			TopWeight:     0,
			Orphan:        false,
		})
		if err != nil {
			return err
		}
	}
	exist, err = channel_dao.ChannelMemberInfoDao.Exist(ctx, projectItem.ProjectId, memberInfo.ReminderChannelId, memberUserId)
	if err != nil {
		return err
	}
	if !exist {
		err = channel_dao.ChannelMemberInfoDao.Insert(ctx, &channel_dao.ChannelMemberInfoDbItem{
			ChannelId:      memberInfo.ReminderChannelId,
			MemberUserId:   memberUserId,
			ProjectId:      projectItem.ProjectId,
			JoinTime:       nowTime,
			UnReadMsgCount: 0,
		})
		if err != nil {
			return err
		}
	}
	exist, err = channel_dao.ChannelStateDao.Exist(ctx, memberInfo.ReminderChannelId)
	if err != nil {
		return nil
	}
	if !exist {
		err = channel_dao.ChannelStateDao.Insert(ctx, &channel_dao.ChannelStateDbItem{
			ChannelId: memberInfo.ReminderChannelId,
			LastMsgId: "",
		})
		if err != nil {
			return nil
		}
	}

	//处理成员状态
	exist, err = project_dao.MemberStateDao.Exit(ctx, projectItem.ProjectId, memberUserId)
	if err != nil {
		return err
	}
	if !exist {
		err = project_dao.MemberStateDao.Insert(ctx, &project_dao.MemberStateDbItem{
			ProjectId:    projectItem.ProjectId,
			MemberUserId: memberUserId,
			TaskIssueState: project_dao.IssueStateDbItem{
				Dirty: false,
			},
			BugIssueState: project_dao.IssueStateDbItem{
				Dirty: false,
			},
		})
		if err != nil {
			return err
		}
	}
	//增加互评项目维度记录
	exist, err = appraise_dao.AppraiseScoreDao.Exist(ctx, projectItem.ProjectId, "", memberUserId)
	if err != nil {
		return err
	}
	if !exist {
		err = appraise_dao.AppraiseScoreDao.Insert(ctx, &appraise_dao.AppraiseScoreDbItem{
			ProjectId:  projectItem.ProjectId,
			AppraiseId: "",
			UserId:     memberUserId,
			MinScore:   99,
			MaxScore:   0,
			TotalScore: 0,
			VoteCount:  0,
		})
		if err != nil {
			return err
		}
	}
	//所有公开频道增加成员
	channelItemList, err := channel_dao.ChannelInfoDao.ListPub(ctx, projectItem.ProjectId)
	if err != nil {
		return err
	}
	for _, channelItem := range channelItemList {
		exist, err = channel_dao.ChannelMemberInfoDao.Exist(ctx, channelItem.ProjectId, channelItem.ChannelId, memberUserId)
		if err != nil {
			return err
		}
		if !exist {
			err = channel_dao.ChannelMemberInfoDao.Insert(ctx, &channel_dao.ChannelMemberInfoDbItem{
				ChannelId:      channelItem.ChannelId,
				MemberUserId:   memberUserId,
				ProjectId:      channelItem.ProjectId,
				JoinTime:       nowTime,
				UnReadMsgCount: 0,
			})
			if err != nil {
				return err
			}
		}
	}
	//创建专家问答状态
	exist, err = expert_qa_dao.MemberStatusDao.Exist(ctx, projectItem.ProjectId, memberUserId)
	if err != nil {
		return err
	}
	if exist {
		err = expert_qa_dao.MemberStatusDao.ClearNeedAnswerCount(ctx, projectItem.ProjectId, memberUserId)
		if err != nil {
			return err
		}
	} else {
		err = expert_qa_dao.MemberStatusDao.Insert(ctx, &expert_qa_dao.MemberStatusDbItem{
			ProjectId:       projectItem.ProjectId,
			MemberUserId:    memberUserId,
			NeedAnswerCount: 0,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

type CommonMemberInfo struct {
	MemberUserId string
	DisplayName  string
	LogoUri      string
	Leaved       bool
}

func ListMemberInfo(ctx context.Context, projectId string, filterLeave, leaveFlag bool) ([]CommonMemberInfo, error) {
	memberItemList, err := project_dao.MemberInfoDao.ListMember(ctx, projectId, filterLeave, leaveFlag)
	if err != nil {
		return nil, err
	}
	userIdList := []string{}
	for _, memberItem := range memberItemList {
		userIdList = append(userIdList, memberItem.MemberUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	retList := []CommonMemberInfo{}
	for _, memberItem := range memberItemList {
		userItem, ok := userItemMap[memberItem.MemberUserId]
		if !ok {
			continue
		}
		retList = append(retList, CommonMemberInfo{
			MemberUserId: memberItem.MemberUserId,
			DisplayName:  userItem.BasicInfo.DisplayName,
			LogoUri:      userItem.BasicInfo.LogoUri,
			Leaved:       memberItem.Leaved,
		})
	}
	return retList, nil
}

func RemoveMember(ctx context.Context, projectId, memberUserId, defaultRoleId string) error {
	//所有频道删除用户
	err := channel_dao.ChannelMemberInfoDao.RemoveByMember(ctx, projectId, memberUserId)
	if err != nil {
		return err
	}
	//取消所有频道关注
	err = channel_dao.WatchInfoDao.RemoveByUser(ctx, memberUserId, projectId)
	if err != nil {
		return err
	}
	//取消所有文档关注
	err = project_doc_dao.WatchInfoDao.RemoveByUser(ctx, memberUserId, projectId)
	if err != nil {
		return err
	}
	//标记为离开状态
	err = project_dao.MemberInfoDao.UpdateLeaveFlag(ctx, projectId, memberUserId, true, defaultRoleId)
	if err != nil {
		return err
	}
	//删除相关的桌面便签
	err = short_note_dao.ShortNoteDao.RemoveByProject(ctx, memberUserId, projectId)
	if err != nil {
		return err
	}
	//删除相关机器人权限
	err = robot_dao.AccessPermDao.RemoveByMember(ctx, projectId, memberUserId)
	if err != nil {
		return err
	}
	//删除公告相关数据
	err = bulletin_dao.UnReadInfoDao.RemoveByMember(ctx, projectId, memberUserId)
	if err != nil {
		return err
	}
	//取消所有工单关注
	err = issue_dao.IssueWatchDao.RemoveByUser(ctx, projectId, memberUserId)
	if err != nil {
		return err
	}
	return nil
}

func ListMemberInfoById(ctx context.Context, projectId string, memberUserIdList []string) ([]CommonMemberInfo, error) {
	if len(memberUserIdList) == 0 {
		return []CommonMemberInfo{}, nil
	}
	memberItemList, err := project_dao.MemberInfoDao.ListMemberById(ctx, projectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, memberUserIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	retList := []CommonMemberInfo{}
	for _, memberItem := range memberItemList {
		userItem, ok := userItemMap[memberItem.MemberUserId]
		if !ok {
			continue
		}

		retList = append(retList, CommonMemberInfo{
			MemberUserId: memberItem.MemberUserId,
			DisplayName:  userItem.BasicInfo.DisplayName,
			LogoUri:      userItem.BasicInfo.LogoUri,
			Leaved:       memberItem.Leaved,
		})
	}
	return retList, nil
}

func ListMemberInfoByUserId(ctx context.Context, userIdList []string) ([]CommonMemberInfo, error) {
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	retList := []CommonMemberInfo{}
	for _, userItem := range userItemList {
		retList = append(retList, CommonMemberInfo{
			MemberUserId: userItem.UserId,
			DisplayName:  userItem.BasicInfo.DisplayName,
			LogoUri:      userItem.BasicInfo.LogoUri,
		})
	}
	return retList, nil
}
