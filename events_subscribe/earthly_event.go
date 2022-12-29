package events_subscribe

import (
	"jihulab.com/linksaas/proto-gen-go/events/events_earthly"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processEarthlyEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error

	addRepoEvent := &events_earthly.AddRepoEvent{}
	if event.EventData.MessageIs(addRepoEvent) {
		err = event.EventData.UnmarshalTo(addRepoEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.AddRepo {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.RemoveRepo {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.CreateAction {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.UpdateAction {
				//TODO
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
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.EarthlyEvCfg.RemoveAction {
				//TODO
			}
		}
		return true, nil
	}

	return false, nil
}
