package events_subscribe

import (
	"jihulab.com/linksaas/proto-gen-go/events/events_robot"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processRobotEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error

	createEvent := &events_robot.CreateEvent{}
	if event.EventData.MessageIs(createEvent) {
		err = event.EventData.UnmarshalTo(createEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.Create {
				//TODO
			}
		}
		return true, nil
	}

	updateEvent := &events_robot.UpdateEvent{}
	if event.EventData.MessageIs(updateEvent) {
		err = event.EventData.UnmarshalTo(updateEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.Update {
				//TODO
			}
		}
		return true, nil
	}

	removeEvent := &events_robot.RemoveEvent{}
	if event.EventData.MessageIs(removeEvent) {
		err = event.EventData.UnmarshalTo(removeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.Remove {
				//TODO
			}
		}
		return true, nil
	}

	addAccessUserEvent := &events_robot.AddAccessUserEvent{}
	if event.EventData.MessageIs(addAccessUserEvent) {
		err = event.EventData.UnmarshalTo(addAccessUserEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.AddAccessUser {
				//TODO
			}
		}
		return true, nil
	}

	removeAccessUserEvent := &events_robot.RemoveAccessUserEvent{}
	if event.EventData.MessageIs(removeAccessUserEvent) {
		err = event.EventData.UnmarshalTo(removeAccessUserEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.RemoveAccessUser {
				//TODO
			}
		}
		return true, nil
	}

	renewTokenEvent := &events_robot.RenewTokenEvent{}
	if event.EventData.MessageIs(renewTokenEvent) {
		err = event.EventData.UnmarshalTo(renewTokenEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.RobotEvCfg.RenewToken {
				//TODO
			}
		}
		return true, nil
	}

	return false, nil
}
