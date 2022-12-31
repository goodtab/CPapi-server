package events_subscribe

import (
	"fmt"

	"jihulab.com/linksaas/proto-gen-go/events/events_robot"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processRobotEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createEvent := &events_robot.CreateEvent{}
	if event.EventData.MessageIs(createEvent) {
		err = event.EventData.UnmarshalTo(createEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建机器人 %s。", event.UserDisplayName, event.ProjectName, createEvent.RobotName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.Create {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateEvent := &events_robot.UpdateEvent{}
	if event.EventData.MessageIs(updateEvent) {
		err = event.EventData.UnmarshalTo(updateEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新机器人 %s(原标题 %s)。", event.UserDisplayName, event.ProjectName, updateEvent.NewRobotname, updateEvent.OldRobotName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.Update {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeEvent := &events_robot.RemoveEvent{}
	if event.EventData.MessageIs(removeEvent) {
		err = event.EventData.UnmarshalTo(removeEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除机器人 %s。", event.UserDisplayName, event.ProjectName, removeEvent.RobotName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.Remove {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	addAccessUserEvent := &events_robot.AddAccessUserEvent{}
	if event.EventData.MessageIs(addAccessUserEvent) {
		err = event.EventData.UnmarshalTo(addAccessUserEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对机器人 %s 增加用户 %s 访问权限。", event.UserDisplayName, event.ProjectName,
			addAccessUserEvent.RobotName, addAccessUserEvent.MemberDisplayName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.AddAccessUser {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeAccessUserEvent := &events_robot.RemoveAccessUserEvent{}
	if event.EventData.MessageIs(removeAccessUserEvent) {
		err = event.EventData.UnmarshalTo(removeAccessUserEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对机器人 %s 移除用户 %s 访问权限。", event.UserDisplayName, event.ProjectName,
			removeAccessUserEvent.RobotName, removeAccessUserEvent.MemberDisplayName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.RemoveAccessUser {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	renewTokenEvent := &events_robot.RenewTokenEvent{}
	if event.EventData.MessageIs(renewTokenEvent) {
		err = event.EventData.UnmarshalTo(renewTokenEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新 %s 访问令牌。", event.UserDisplayName, event.ProjectName, renewTokenEvent.RobotName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.RenewToken {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
