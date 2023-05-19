package events_subscribe

import (
	"fmt"
	"time"

	"jihulab.com/linksaas/proto-gen-go/events/events_sprit"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processSpritEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createEvent := &events_sprit.CreateEvent{}
	if event.EventData.MessageIs(createEvent) {
		err = event.EventData.UnmarshalTo(createEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建迭代 %s,从 %s 至 %s。", event.UserDisplayName, event.ProjectName, createEvent.Title,
			time.Unix(createEvent.StartTime/1000, 0).Format("2006-01-02"), time.Unix(createEvent.EndTime/1000, 0).Format("2006-01-02"))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.Create {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateEvent := &events_sprit.UpdateEvent{}
	if event.EventData.MessageIs(updateEvent) {
		err = event.EventData.UnmarshalTo(updateEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新迭代 %s(原标题 %s),开始时间从%s调整到%s,结束时间从%s调整到%s。", event.UserDisplayName, event.ProjectName,
			updateEvent.NewTitle, updateEvent.OldTitle,
			time.Unix(updateEvent.OldStartTime/1000, 0).Format("2006-01-02"), time.Unix(updateEvent.NewStartTime/1000, 0).Format("2006-01-02"),
			time.Unix(updateEvent.OldEndTime/1000, 0).Format("2006-01-02"), time.Unix(updateEvent.NewEndTime/1000, 0).Format("2006-01-02"))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.Update {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeEvent := &events_sprit.RemoveEvent{}
	if event.EventData.MessageIs(removeEvent) {
		err = event.EventData.UnmarshalTo(removeEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除迭代 %s(%s至%s)。", event.UserDisplayName, event.ProjectName, removeEvent.Title,
			time.Unix(removeEvent.StartTime/1000, 0).Format("2006-01-02"), time.Unix(removeEvent.EndTime/1000, 0).Format("2006-01-02"))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.Remove {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	watchEvent := &events_sprit.WatchEvent{}
	if event.EventData.MessageIs(watchEvent) {
		err = event.EventData.UnmarshalTo(watchEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 关注迭代 %s(%s至%s)。", event.UserDisplayName, event.ProjectName, watchEvent.Title,
			time.Unix(watchEvent.StartTime/1000, 0).Format("2006-01-02"), time.Unix(watchEvent.EndTime/1000, 0).Format("2006-01-02"))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.Watch {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	unWatchEvent := &events_sprit.UnWatchEvent{}
	if event.EventData.MessageIs(unWatchEvent) {
		err = event.EventData.UnmarshalTo(unWatchEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 取消关注迭代 %s(%s至%s)。", event.UserDisplayName, event.ProjectName, unWatchEvent.Title,
			time.Unix(unWatchEvent.StartTime/1000, 0).Format("2006-01-02"), time.Unix(unWatchEvent.EndTime/1000, 0).Format("2006-01-02"))
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.UnWatch {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	linkDocEvent := &events_sprit.LinkDocEvent{}
	if event.EventData.MessageIs(linkDocEvent) {
		err = event.EventData.UnmarshalTo(linkDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 关联迭代 %s 和文档 %s。", event.UserDisplayName, event.ProjectName, linkDocEvent.SpritTitle, linkDocEvent.DocTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.LinkDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	cancelLinkDocEvent := &events_sprit.CancelLinkDocEvent{}
	if event.EventData.MessageIs(cancelLinkDocEvent) {
		err = event.EventData.UnmarshalTo(cancelLinkDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 取消迭代 %s 和文档 %s 关联。", event.UserDisplayName, event.ProjectName, cancelLinkDocEvent.SpritTitle, cancelLinkDocEvent.DocTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.CancelLinkDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	linkChannelEvent := &events_sprit.LinkChannelEvent{}
	if event.EventData.MessageIs(linkChannelEvent) {
		err = event.EventData.UnmarshalTo(linkChannelEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 关联迭代 %s 和频道 %s。", event.UserDisplayName, event.ProjectName, linkChannelEvent.SpritTitle, linkChannelEvent.ChannelTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.LinkChannel {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	cancelLinkChannelEvent := &events_sprit.CancelLinkChannelEvent{}
	if event.EventData.MessageIs(cancelLinkChannelEvent) {
		err = event.EventData.UnmarshalTo(cancelLinkChannelEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 取消迭代 %s 和频道 %s 关联。", event.UserDisplayName, event.ProjectName, cancelLinkChannelEvent.SpritTitle, cancelLinkChannelEvent.ChannelTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.CancelLinkChannel {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
