package events_subscribe

import (
	"fmt"

	"jihulab.com/linksaas/proto-gen-go/events/events_earthly"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processEarthlyEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	addRepoEvent := &events_earthly.AddRepoEvent{}
	if event.EventData.MessageIs(addRepoEvent) {
		err = event.EventData.UnmarshalTo(addRepoEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 增加仓库 %s。", event.UserDisplayName, event.ProjectName, addRepoEvent.RepoUrl)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeRepoEvent := &events_earthly.RemoveRepoEvent{}
	if event.EventData.MessageIs(removeRepoEvent) {
		err = event.EventData.UnmarshalTo(removeRepoEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除仓库 %s。", event.UserDisplayName, event.ProjectName, removeRepoEvent.RepoUrl)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.RemoveRepo {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	createActionEvent := &events_earthly.CreateActionEvent{}
	if event.EventData.MessageIs(createActionEvent) {
		err = event.EventData.UnmarshalTo(createActionEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对仓库 %s 创建命令 %s。", event.UserDisplayName, event.ProjectName,
			createActionEvent.RepoUrl, createActionEvent.ActionName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.CreateAction {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateActionEvent := &events_earthly.UpdateActionEvent{}
	if event.EventData.MessageIs(updateActionEvent) {
		err = event.EventData.UnmarshalTo(updateActionEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对仓库 %s 更新命令 %s。", event.UserDisplayName, event.ProjectName,
			updateActionEvent.RepoUrl, updateActionEvent.ActionName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.UpdateAction {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeActionEvent := &events_earthly.RemoveActionEvent{}
	if event.EventData.MessageIs(removeActionEvent) {
		err = event.EventData.UnmarshalTo(removeActionEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对仓库 %s 删除命令 %s。", event.UserDisplayName, event.ProjectName,
			removeActionEvent.RepoUrl, removeActionEvent.ActionName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.RemoveAction {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
