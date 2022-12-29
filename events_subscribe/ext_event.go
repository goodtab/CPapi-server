package events_subscribe

import (
	"jihulab.com/linksaas/proto-gen-go/events/events_external_event"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processExtEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error

	createEvent := &events_external_event.CreateEvent{}
	if event.EventData.MessageIs(createEvent) {
		err = event.EventData.UnmarshalTo(createEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ExtEvCfg.Create {
				//TODO
			}
		}
		return true, nil
	}

	updateEvent := &events_external_event.UpdateEvent{}
	if event.EventData.MessageIs(updateEvent) {
		err = event.EventData.UnmarshalTo(updateEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ExtEvCfg.Update {
				//TODO
			}
		}
		return true, nil
	}

	getSecretEvent := &events_external_event.GetSecretEvent{}
	if event.EventData.MessageIs(getSecretEvent) {
		err = event.EventData.UnmarshalTo(getSecretEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ExtEvCfg.GetSecret {
				//TODO
			}
		}
		return true, nil
	}

	removeEvent := &events_external_event.RemoveEvent{}
	if event.EventData.MessageIs(removeEvent) {
		err = event.EventData.UnmarshalTo(removeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ExtEvCfg.Remove {
				//TODO
			}
		}
		return true, nil
	}

	setSourceUserPolicyEvent := &events_external_event.SetSourceUserPolicyEvent{}
	if event.EventData.MessageIs(setSourceUserPolicyEvent) {
		err = event.EventData.UnmarshalTo(setSourceUserPolicyEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ExtEvCfg.SetSourceUserPolicy {
				//TODO
			}
		}
		return true, nil
	}

	return false, nil
}
