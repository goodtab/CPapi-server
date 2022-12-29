package events_subscribe

import (
	"jihulab.com/linksaas/proto-gen-go/events/events_book_shelf"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processBookShelfEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error

	addBookEvent := &events_book_shelf.AddBookEvent{}
	if event.EventData.MessageIs(addBookEvent) {
		err = event.EventData.UnmarshalTo(addBookEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookShelfEvCfg.AddBook {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.BookShelfEvCfg.RemoveBook {
				//TODO
			}
		}
		return true, nil
	}

	return false, nil
}
