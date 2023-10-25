package events_subscribe

import (
	"fmt"

	"jihulab.com/linksaas/proto-gen-go/events/events_entry"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_entry_api"
)

func getEntryTypeStr(entryType uint32) string {
	if entryType == uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC) {
		return "文档"
	} else if entryType == uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_SPRIT) {
		return "工作计划"
	} else if entryType == uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_PAGES) {
		return "静态网页"
	} else if entryType == uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_BOARD) {
		return "白板"
	}
	return ""
}

func processEntryEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createEvent := &events_entry.CreateEvent{}
	if event.EventData.MessageIs(createEvent) {
		err = event.EventData.UnmarshalTo(createEvent)
		if err != nil {
			return false, err
		}

		msg = fmt.Sprintf("%s 在项目 %s 创建 %s %s。", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(createEvent.EntryType), createEvent.EntryTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EntryEvCfg.Create {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	openEvent := &events_entry.OpenEvent{}
	if event.EventData.MessageIs(openEvent) {
		err = event.EventData.UnmarshalTo(openEvent)
		if err != nil {
			return false, err
		}

		msg = fmt.Sprintf("%s 在项目 %s 打开 %s %s。", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(openEvent.EntryType), openEvent.EntryTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EntryEvCfg.Open {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	closeEvent := &events_entry.CloseEvent{}
	if event.EventData.MessageIs(closeEvent) {
		err = event.EventData.UnmarshalTo(closeEvent)
		if err != nil {
			return false, err
		}

		msg = fmt.Sprintf("%s 在项目 %s 关闭 %s %s。", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(closeEvent.EntryType), closeEvent.EntryTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EntryEvCfg.Close {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeEvent := &events_entry.RemoveEvent{}
	if event.EventData.MessageIs(removeEvent) {
		err = event.EventData.UnmarshalTo(removeEvent)
		if err != nil {
			return false, err
		}

		msg = fmt.Sprintf("%s 在项目 %s 删除 %s %s。", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(removeEvent.EntryType), removeEvent.EntryTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EntryEvCfg.Remove {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	watchEvent := &events_entry.WatchEvent{}
	if event.EventData.MessageIs(watchEvent) {
		err = event.EventData.UnmarshalTo(watchEvent)
		if err != nil {
			return false, err
		}

		msg = fmt.Sprintf("%s 在项目 %s 关注 %s %s。", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(watchEvent.EntryType), watchEvent.EntryTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EntryEvCfg.Watch {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	unwatchEvent := &events_entry.UnwatchEvent{}
	if event.EventData.MessageIs(unwatchEvent) {
		err = event.EventData.UnmarshalTo(unwatchEvent)
		if err != nil {
			return false, err
		}

		msg = fmt.Sprintf("%s 在项目 %s 取消关注 %s %s。", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(unwatchEvent.EntryType), unwatchEvent.EntryTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EntryEvCfg.Unwatch {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
