package events_subscribe

import (
	"fmt"
	"time"

	"jihulab.com/linksaas/proto-gen-go/events/events_project"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/events_subscribe_api"
)

func getChatBotStr(chatBotType uint32) string {
	if chatBotType == uint32(events_subscribe_api.CHAT_BOT_TYPE_CHAT_BOT_QYWX) {
		return "企业微信"
	} else if chatBotType == uint32(events_subscribe_api.CHAT_BOT_TYPE_CHAT_BOT_DING) {
		return "钉钉"
	} else if chatBotType == uint32(events_subscribe_api.CHAT_BOT_TYPE_CHAT_BOT_FS) {
		return "飞书"
	}
	return ""
}

func processProjectEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createProjectEvent := &events_project.CreateProjectEvent{}
	if event.EventData.MessageIs(createProjectEvent) {
		err = event.EventData.UnmarshalTo(createProjectEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 创建项目 %s。", event.UserDisplayName, event.ProjectName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateProject {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateProjectEvent := &events_project.UpdateProjectEvent{}
	if event.EventData.MessageIs(updateProjectEvent) {
		err = event.EventData.UnmarshalTo(updateProjectEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 更新项目 %s(原项目名 %s)。", event.UserDisplayName, updateProjectEvent.NewProjectName, event.ProjectName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateProject {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	openProjectEvent := &events_project.OpenProjectEvent{}
	if event.EventData.MessageIs(openProjectEvent) {
		err = event.EventData.UnmarshalTo(openProjectEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 激活项目 %s。", event.UserDisplayName, event.ProjectName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.OpenProject {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	closeProjectEvent := &events_project.CloseProjectEvent{}
	if event.EventData.MessageIs(closeProjectEvent) {
		err = event.EventData.UnmarshalTo(closeProjectEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 关闭项目 %s。", event.UserDisplayName, event.ProjectName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CloseProject {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeProjectEvent := &events_project.RemoveProjectEvent{}
	if event.EventData.MessageIs(removeProjectEvent) {
		err = event.EventData.UnmarshalTo(removeProjectEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 删除项目 %s。", event.UserDisplayName, event.ProjectName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveProject {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	genInviteEvent := &events_project.GenInviteEvent{}
	if event.EventData.MessageIs(genInviteEvent) {
		err = event.EventData.UnmarshalTo(genInviteEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 发送项目邀请。", event.UserDisplayName, event.ProjectName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.GenInvite {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	joinProjectEvent := &events_project.JoinProjectEvent{}
	if event.EventData.MessageIs(joinProjectEvent) {
		err = event.EventData.UnmarshalTo(joinProjectEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 加入项目 %s。", event.UserDisplayName, event.ProjectName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.JoinProject {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	leaveProjectEvent := &events_project.LeaveProjectEvent{}
	if event.EventData.MessageIs(leaveProjectEvent) {
		err = event.EventData.UnmarshalTo(leaveProjectEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 离开项目 %s。", event.UserDisplayName, event.ProjectName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.LeaveProject {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	createRoleEvent := &events_project.CreateRoleEvent{}
	if event.EventData.MessageIs(createRoleEvent) {
		err = event.EventData.UnmarshalTo(createRoleEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建角色 %s。", event.UserDisplayName, event.ProjectName, createRoleEvent.RoleName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateRole {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateRoleEvent := &events_project.UpdateRoleEvent{}
	if event.EventData.MessageIs(updateRoleEvent) {
		err = event.EventData.UnmarshalTo(updateRoleEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新角色 %s(原标题 %s)。", event.UserDisplayName, event.ProjectName,
			updateRoleEvent.NewRoleName, updateRoleEvent.OldRoleName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateRole {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeRoleEvent := &events_project.RemoveRoleEvent{}
	if event.EventData.MessageIs(removeRoleEvent) {
		err = event.EventData.UnmarshalTo(removeRoleEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除角色 %s。", event.UserDisplayName, event.ProjectName, removeRoleEvent.RoleName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveRole {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateProjectMemberEvent := &events_project.UpdateProjectMemberEvent{}
	if event.EventData.MessageIs(updateProjectMemberEvent) {
		err = event.EventData.UnmarshalTo(updateProjectMemberEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新项目成员 %s。", event.UserDisplayName, event.ProjectName, updateProjectMemberEvent.NewMemberDisplayName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateProjectMember {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeProjectMemberEvent := &events_project.RemoveProjectMemberEvent{}
	if event.EventData.MessageIs(removeProjectMemberEvent) {
		err = event.EventData.UnmarshalTo(removeProjectMemberEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除项目成员 %s。", event.UserDisplayName, event.ProjectName, removeProjectMemberEvent.MemberDisplayName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveProjectMember {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	setProjectMemberRoleEvent := &events_project.SetProjectMemberRoleEvent{}
	if event.EventData.MessageIs(setProjectMemberRoleEvent) {
		err = event.EventData.UnmarshalTo(setProjectMemberRoleEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 设置 项目成员 %s 角色 %s。", event.UserDisplayName, event.ProjectName,
			setProjectMemberRoleEvent.MemberDisplayName, setProjectMemberRoleEvent.RoleName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.SetProjectMemberRole {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	createChannelEvent := &events_project.CreateChannelEvent{}
	if event.EventData.MessageIs(createChannelEvent) {
		err = event.EventData.UnmarshalTo(createChannelEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建频道 %s。", event.UserDisplayName, event.ProjectName, createChannelEvent.ChannelName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateChannel {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateChannelEvent := &events_project.UpdateChannelEvent{}
	if event.EventData.MessageIs(updateChannelEvent) {
		err = event.EventData.UnmarshalTo(updateChannelEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新频道 %s(原标题 %s)。", event.UserDisplayName, event.ProjectName,
			updateChannelEvent.NewChannelName, updateChannelEvent.OldChannelName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateChannel {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	openChannelEvent := &events_project.OpenChannelEvent{}
	if event.EventData.MessageIs(openChannelEvent) {
		err = event.EventData.UnmarshalTo(openChannelEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 激活频道 %s。", event.UserDisplayName, event.ProjectName, openChannelEvent.ChannelName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.OpenChannel {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	closeChannelEvent := &events_project.CloseChannelEvent{}
	if event.EventData.MessageIs(closeChannelEvent) {
		err = event.EventData.UnmarshalTo(closeChannelEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 关闭频道 %s。", event.UserDisplayName, event.ProjectName, closeChannelEvent.ChannelName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CloseChannel {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeChannelEvent := &events_project.RemoveChannelEvent{}
	if event.EventData.MessageIs(removeChannelEvent) {
		err = event.EventData.UnmarshalTo(removeChannelEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除频道 %s。", event.UserDisplayName, event.ProjectName, removeChannelEvent.ChannelName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveChannel {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	addChannelMemberEvent := &events_project.AddChannelMemberEvent{}
	if event.EventData.MessageIs(addChannelMemberEvent) {
		err = event.EventData.UnmarshalTo(addChannelMemberEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 在频道 %s 新增成员 %s。", event.UserDisplayName, event.ProjectName,
			addChannelMemberEvent.ChannelName, addChannelMemberEvent.MemberDisplayName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.AddChannelMember {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeChannelMemberEvent := &events_project.RemoveChannelMemberEvent{}
	if event.EventData.MessageIs(removeChannelMemberEvent) {
		err = event.EventData.UnmarshalTo(removeChannelMemberEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 在频道 %s 移除成员 %s。", event.UserDisplayName, event.ProjectName,
			removeChannelMemberEvent.ChannelName, removeChannelMemberEvent.MemberDisplayName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveChannelMember {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	createAppraiseEvent := &events_project.CreateAppraiseEvent{}
	if event.EventData.MessageIs(createAppraiseEvent) {
		err = event.EventData.UnmarshalTo(createAppraiseEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建评估 %s。", event.UserDisplayName, event.ProjectName, createAppraiseEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateAppraise {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateAppraiseEvent := &events_project.UpdateAppraiseEvent{}
	if event.EventData.MessageIs(updateAppraiseEvent) {
		err = event.EventData.UnmarshalTo(updateAppraiseEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 修改评估 %s(原标题 %s)。", event.UserDisplayName, event.ProjectName,
			updateAppraiseEvent.NewTitle, updateAppraiseEvent.OldTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateAppraise {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeAppraiseEvent := &events_project.RemoveAppraiseEvent{}
	if event.EventData.MessageIs(removeAppraiseEvent) {
		err = event.EventData.UnmarshalTo(removeAppraiseEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除评估 %s。", event.UserDisplayName, event.ProjectName, removeAppraiseEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveAppraise {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	addProjectAppEvent := &events_project.AddProjectAppEvent{}
	if event.EventData.MessageIs(addProjectAppEvent) {
		err = event.EventData.UnmarshalTo(addProjectAppEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 增加应用 %s(%s)。", event.UserDisplayName, event.ProjectName, addProjectAppEvent.AppName, addProjectAppEvent.AppUrl)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.AddProjectApp {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeProjectAppEvent := &events_project.RemoveProjectAppEvent{}
	if event.EventData.MessageIs(removeProjectAppEvent) {
		err = event.EventData.UnmarshalTo(removeProjectAppEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除应用 %s。", event.UserDisplayName, event.ProjectName, removeProjectAppEvent.AppName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveProjectApp {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	createGoalEvent := &events_project.CreateGoalEvent{}
	if event.EventData.MessageIs(createGoalEvent) {
		err = event.EventData.UnmarshalTo(createGoalEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建了新目标(%s至%s)。", event.UserDisplayName, event.ProjectName,
			time.Unix(createGoalEvent.FromTime/1000, 0).Format("2006-01-02"), time.Unix(createGoalEvent.ToTime/1000, 0).Format("2006-01-02"))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateGoal {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateGoalEvent := &events_project.UpdateGoalEvent{}
	if event.EventData.MessageIs(updateGoalEvent) {
		err = event.EventData.UnmarshalTo(updateGoalEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新了目标(%s至%s)。", event.UserDisplayName, event.ProjectName,
			time.Unix(updateGoalEvent.FromTime/1000, 0).Format("2006-01-02"), time.Unix(updateGoalEvent.ToTime/1000, 0).Format("2006-01-02"))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateGoal {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeGoalEvent := &events_project.RemoveGoalEvent{}
	if event.EventData.MessageIs(removeGoalEvent) {
		err = event.EventData.UnmarshalTo(removeGoalEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除了目标(%s至%s)，目标用户%s。", event.UserDisplayName, event.ProjectName,
			time.Unix(removeGoalEvent.FromTime/1000, 0).Format("2006-01-02"), time.Unix(removeGoalEvent.ToTime/1000, 0).Format("2006-01-02"),
			removeGoalEvent.MemberDisplayName,
		)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveGoal {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	lockGoalEvent := &events_project.LockGoalEvent{}
	if event.EventData.MessageIs(lockGoalEvent) {
		err = event.EventData.UnmarshalTo(lockGoalEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 锁定了目标(%s至%s)，目标用户%s。", event.UserDisplayName, event.ProjectName,
			time.Unix(lockGoalEvent.FromTime/1000, 0).Format("2006-01-02"), time.Unix(lockGoalEvent.ToTime/1000, 0).Format("2006-01-02"),
			lockGoalEvent.MemberDisplayName,
		)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.LockGoal {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	unlockGoalEvent := &events_project.UnlockGoalEvent{}
	if event.EventData.MessageIs(unlockGoalEvent) {
		err = event.EventData.UnmarshalTo(unlockGoalEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 解锁了目标(%s至%s)，目标用户%s。", event.UserDisplayName, event.ProjectName,
			time.Unix(unlockGoalEvent.FromTime/1000, 0).Format("2006-01-02"), time.Unix(unlockGoalEvent.ToTime/1000, 0).Format("2006-01-02"),
			unlockGoalEvent.MemberDisplayName,
		)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UnlockGoal {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	changeOwnerEvent := &events_project.ChangeOwnerEvent{}
	if event.EventData.MessageIs(changeOwnerEvent) {
		err = event.EventData.UnmarshalTo(changeOwnerEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 转移 超级管理员 给 %s。", event.UserDisplayName, event.ProjectName, changeOwnerEvent.MemberDisplayName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.ChangeOwner {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	createEventSubscribeEvent := &events_project.CreateEventSubscribeEvent{}
	if event.EventData.MessageIs(createEventSubscribeEvent) {
		err = event.EventData.UnmarshalTo(createEventSubscribeEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 增加事件订阅 %s %s。", event.UserDisplayName, event.ProjectName,
			getChatBotStr(createEventSubscribeEvent.ChatBotType), createEventSubscribeEvent.ChatBotName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateSubscribe {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateEventSubscribeEvent := &events_project.UpdateEventSubscribeEvent{}
	if event.EventData.MessageIs(updateEventSubscribeEvent) {
		err = event.EventData.UnmarshalTo(updateEventSubscribeEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新事件订阅 %s %s(原标题 %s)。", event.UserDisplayName, event.ProjectName,
			getChatBotStr(updateEventSubscribeEvent.ChatBotType), updateEventSubscribeEvent.NewChatBotName, updateEventSubscribeEvent.OldChatBotName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateSubscribe {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeEventSubscribeEvent := &events_project.RemoveEventSubscribeEvent{}
	if event.EventData.MessageIs(removeEventSubscribeEvent) {
		err = event.EventData.UnmarshalTo(removeEventSubscribeEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除事件订阅 %s %s。", event.UserDisplayName, event.ProjectName,
			getChatBotStr(removeEventSubscribeEvent.ChatBotType), removeEventSubscribeEvent.ChatBotName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveSubscribe {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	watchChannelEvent := &events_project.WatchChannelEvent{}
	if event.EventData.MessageIs(watchChannelEvent) {
		err = event.EventData.UnmarshalTo(watchChannelEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 关注频道 %s。", event.UserDisplayName, event.ProjectName, watchChannelEvent.ChannelName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.WatchChannel {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	unWatchChannelEvent := &events_project.UnWatchChannelEvent{}
	if event.EventData.MessageIs(unWatchChannelEvent) {
		err = event.EventData.UnmarshalTo(unWatchChannelEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 取消关注频道 %s 。", event.UserDisplayName, event.ProjectName, unWatchChannelEvent.ChannelName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UnWatchChannel {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	setAlarmConfigEvent := &events_project.SetAlarmConfigEvent{}
	if event.EventData.MessageIs(setAlarmConfigEvent) {
		err = event.EventData.UnmarshalTo(setAlarmConfigEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新预警配置 。", event.UserDisplayName, event.ProjectName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.SetAlarmConfig {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	customEvent := &events_project.CustomEvent{}
	if event.EventData.MessageIs(customEvent) {
		err = event.EventData.UnmarshalTo(customEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s %s:%s", event.UserDisplayName, event.ProjectName, customEvent.EventType, customEvent.EventContent)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CustomEvent {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
