package events_subscribe

import (
	"fmt"
	"strings"

	"jihulab.com/linksaas/proto-gen-go/events/events_doc"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processDocEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createSpaceEvent := &events_doc.CreateSpaceEvent{}
	if event.EventData.MessageIs(createSpaceEvent) {
		err = event.EventData.UnmarshalTo(createSpaceEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建文档空间 %s。", event.UserDisplayName, event.ProjectName, createSpaceEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.CreateSpace {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateSpaceEvent := &events_doc.UpdateSpaceEvent{}
	if event.EventData.MessageIs(updateSpaceEvent) {
		err = event.EventData.UnmarshalTo(updateSpaceEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新文档空间 %s(原标题 %s)。", event.UserDisplayName, event.ProjectName,
			updateSpaceEvent.NewTitle, updateSpaceEvent.OldTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.UpdateSpace {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeSpaceEvent := &events_doc.RemoveSpaceEvent{}
	if event.EventData.MessageIs(removeSpaceEvent) {
		err = event.EventData.UnmarshalTo(removeSpaceEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除文档空间 %s。", event.UserDisplayName, event.ProjectName, removeSpaceEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.RemoveSpace {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	createDocEvent := &events_doc.CreateDocEvent{}
	if event.EventData.MessageIs(createDocEvent) {
		err = event.EventData.UnmarshalTo(createDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 在文档空间 %s 创建文档 %s。", event.UserDisplayName, event.ProjectName,
			createDocEvent.DocSpaceName, createDocEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.CreateDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateDocEvent := &events_doc.UpdateDocEvent{}
	if event.EventData.MessageIs(updateDocEvent) {
		err = event.EventData.UnmarshalTo(updateDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 在文档空间 %s 更新文档 %s(原标题 %s)。", event.UserDisplayName, event.ProjectName,
			updateDocEvent.DocSpaceName, updateDocEvent.NewTitle, updateDocEvent.OldTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.UpdateDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateTagEvent := &events_doc.UpdateTagEvent{}
	if event.EventData.MessageIs(updateTagEvent) {
		err = event.EventData.UnmarshalTo(updateTagEvent)
		if err != nil {
			return false, err
		}
		oldTagList := []string{}
		newTagList := []string{}
		for _, tag := range updateTagEvent.OldTagList {
			oldTagList = append(oldTagList, tag.TagName)
		}
		for _, tag := range updateTagEvent.NewTagList {
			newTagList = append(newTagList, tag.TagName)
		}
		msg = fmt.Sprintf("%s 在项目 %s 在文档空间 %s 更新文档 %s 标签 %s (原标签 %s)。", event.UserDisplayName, event.ProjectName,
			updateTagEvent.DocSpaceName, updateTagEvent.Title, strings.Join(newTagList, ","), strings.Join(oldTagList, ","),
		)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.UpdateTag {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	moveDocToRecycleEvent := &events_doc.MoveDocToRecycleEvent{}
	if event.EventData.MessageIs(moveDocToRecycleEvent) {
		err = event.EventData.UnmarshalTo(moveDocToRecycleEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 在文档空间 %s 删除文件 %s。", event.UserDisplayName, event.ProjectName,
			moveDocToRecycleEvent.DocSpaceName, moveDocToRecycleEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.MoveDocToRecycle {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeDocEvent := &events_doc.RemoveDocEvent{}
	if event.EventData.MessageIs(removeDocEvent) {
		err = event.EventData.UnmarshalTo(removeDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 从回收站清除文档 %s。", event.UserDisplayName, event.ProjectName, removeDocEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.RemoveDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	recoverDocEvent := &events_doc.RecoverDocEvent{}
	if event.EventData.MessageIs(recoverDocEvent) {
		err = event.EventData.UnmarshalTo(recoverDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 恢复文档 %s(文档空间 %s)。", event.UserDisplayName, event.ProjectName,
			recoverDocEvent.Title, recoverDocEvent.DocSpaceName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.RecoverDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	watchDocEvent := &events_doc.WatchDocEvent{}
	if event.EventData.MessageIs(watchDocEvent) {
		err = event.EventData.UnmarshalTo(watchDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 在文档空间 %s 关注 文档 %s。", event.UserDisplayName, event.ProjectName,
			watchDocEvent.DocSpaceName, watchDocEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.WatchDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	unWatchDocEvent := &events_doc.UnWatchDocEvent{}
	if event.EventData.MessageIs(unWatchDocEvent) {
		err = event.EventData.UnmarshalTo(unWatchDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 在文档空间 %s 取消关注 文档 %s。", event.UserDisplayName, event.ProjectName,
			unWatchDocEvent.DocSpaceName, unWatchDocEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.UnWatchDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	moveDocEvent := &events_doc.MoveDocEvent{}
	if event.EventData.MessageIs(moveDocEvent) {
		err = event.EventData.UnmarshalTo(moveDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目  %s 移动文档 %s ,从 文档空间 %s 到 文档空间 %s。", event.UserDisplayName, event.ProjectName,
			moveDocEvent.Title, moveDocEvent.SrcDocSpaceName, moveDocEvent.DestDocSpaceName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.MoveDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
