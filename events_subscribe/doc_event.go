package events_subscribe

import (
	"jihulab.com/linksaas/proto-gen-go/events/events_doc"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processDocEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error

	createSpaceEvent := &events_doc.CreateSpaceEvent{}
	if event.EventData.MessageIs(createSpaceEvent) {
		err = event.EventData.UnmarshalTo(createSpaceEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.CreateSpace {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.UpdateSpace {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.RemoveSpace {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.CreateDoc {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.UpdateDoc {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.MoveDocToRecycle {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.RemoveDoc {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.RecoverDoc {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.WatchDoc {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.UnWatchDoc {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.DocEvCfg.MoveDoc {
				//TODO
			}
		}
		return true, nil
	}

	return false, nil
}
