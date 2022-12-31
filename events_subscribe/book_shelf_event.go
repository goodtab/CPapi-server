package events_subscribe

import (
	"fmt"

	"jihulab.com/linksaas/proto-gen-go/events/events_book_shelf"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processBookShelfEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	addBookEvent := &events_book_shelf.AddBookEvent{}
	if event.EventData.MessageIs(addBookEvent) {
		err = event.EventData.UnmarshalTo(addBookEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 增加书本 %s。", event.UserDisplayName, event.ProjectName, addBookEvent.BookTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookShelfEvCfg.AddBook {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeBookEvent := &events_book_shelf.RemoveBookEvent{}
	if event.EventData.MessageIs(removeBookEvent) {
		err = event.EventData.UnmarshalTo(removeBookEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除书本 %s。", event.UserDisplayName, event.ProjectName, removeBookEvent.BookTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookShelfEvCfg.RemoveBook {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
