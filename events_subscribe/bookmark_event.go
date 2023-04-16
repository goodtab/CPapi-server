package events_subscribe

import (
	"fmt"

	"jihulab.com/linksaas/proto-gen-go/events/events_bookmark"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processBookMarkEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createCateEvent := &events_bookmark.CreateCateEvent{}
	if event.EventData.MessageIs(createCateEvent) {
		err = event.EventData.UnmarshalTo(createCateEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建书签分类 %s。", event.UserDisplayName, event.ProjectName, createCateEvent.CateName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookMarkEvCfg.CreateCate {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateCateEvent := &events_bookmark.UpdateCateEvent{}
	if event.EventData.MessageIs(updateCateEvent) {
		err = event.EventData.UnmarshalTo(updateCateEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新书签分类(原分类 %s,新分类 %s)。", event.UserDisplayName, event.ProjectName, updateCateEvent.OldCateName, updateCateEvent.NewCatename)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookMarkEvCfg.UpdateCate {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeCateEvent := &events_bookmark.RemoveCateEvent{}
	if event.EventData.MessageIs(removeCateEvent) {
		err = event.EventData.UnmarshalTo(removeCateEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除书签分类 %s。", event.UserDisplayName, event.ProjectName, removeCateEvent.CateName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookMarkEvCfg.RemoveCate {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	createBookMarkEvent := &events_bookmark.CreateBookMarkEvent{}
	if event.EventData.MessageIs(createBookMarkEvent) {
		err = event.EventData.UnmarshalTo(createBookMarkEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 在书签分类 %s 中创建书签 %s。", event.UserDisplayName, event.ProjectName, createBookMarkEvent.CateName, createBookMarkEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookMarkEvCfg.CreateBookMark {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeBookMarkEvent := &events_bookmark.RemoveBookMarkEvent{}
	if event.EventData.MessageIs(removeBookMarkEvent) {
		err = event.EventData.UnmarshalTo(removeBookMarkEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 在书签分类 %s 中删除书签 %s。", event.UserDisplayName, event.ProjectName, removeBookMarkEvent.CateName, removeBookMarkEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookMarkEvCfg.RemoveBookMark {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	setBookMarkCateEvent := &events_bookmark.SetBookMarkCateEvent{}
	if event.EventData.MessageIs(setBookMarkCateEvent) {
		err = event.EventData.UnmarshalTo(setBookMarkCateEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 变更书签 %s 分类(原分类 %s,新分类 %s)。", event.UserDisplayName, event.ProjectName, setBookMarkCateEvent.Title, setBookMarkCateEvent.OldCateName, setBookMarkCateEvent.NewCateName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookMarkEvCfg.SetBookMarkCate {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
