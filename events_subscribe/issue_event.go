package events_subscribe

import (
	"jihulab.com/linksaas/proto-gen-go/events/events_issue"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processIssueEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error

	createEvent := &events_issue.CreateEvent{}
	if event.EventData.MessageIs(createEvent) {
		err = event.EventData.UnmarshalTo(createEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.Create {
				//TODO
			}
		}
		return true, nil
	}

	updateEvent := &events_issue.UpdateEvent{}
	if event.EventData.MessageIs(updateEvent) {
		err = event.EventData.UnmarshalTo(updateEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.Update {
				//TODO
			}
		}
		return true, nil
	}

	removeEvent := &events_issue.RemoveEvent{}
	if event.EventData.MessageIs(removeEvent) {
		err = event.EventData.UnmarshalTo(removeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.Remove {
				//TODO
			}
		}
		return true, nil
	}

	assignExecUserEvent := &events_issue.AssignExecUserEvent{}
	if event.EventData.MessageIs(assignExecUserEvent) {
		err = event.EventData.UnmarshalTo(assignExecUserEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.AssignExecUser {
				//TODO
			}
		}
		return true, nil
	}

	assignCheckUserEvent := &events_issue.AssignCheckUserEvent{}
	if event.EventData.MessageIs(assignCheckUserEvent) {
		err = event.EventData.UnmarshalTo(assignCheckUserEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.AssignCheckUser {
				//TODO
			}
		}
		return true, nil
	}

	changeStateEvent := &events_issue.ChangeStateEvent{}
	if event.EventData.MessageIs(changeStateEvent) {
		err = event.EventData.UnmarshalTo(changeStateEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.ChangeState {
				//TODO
			}
		}
		return true, nil
	}

	linkSpritEvent := &events_issue.LinkSpritEvent{}
	if event.EventData.MessageIs(linkSpritEvent) {
		err = event.EventData.UnmarshalTo(linkSpritEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.LinkSprit {
				//TODO
			}
		}
		return true, nil
	}

	cancelLinkSpritEvent := &events_issue.CancelLinkSpritEvent{}
	if event.EventData.MessageIs(cancelLinkSpritEvent) {
		err = event.EventData.UnmarshalTo(cancelLinkSpritEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.CancelLinkSprit {
				//TODO
			}
		}
		return true, nil
	}

	setStartTimeEvent := &events_issue.SetStartTimeEvent{}
	if event.EventData.MessageIs(setStartTimeEvent) {
		err = event.EventData.UnmarshalTo(setStartTimeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.SetStartTime {
				//TODO
			}
		}
		return true, nil
	}

	cancelStartTimeEvent := &events_issue.CancelStartTimeEvent{}
	if event.EventData.MessageIs(cancelStartTimeEvent) {
		err = event.EventData.UnmarshalTo(cancelStartTimeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.CancelStartTime {
				//TODO
			}
		}
		return true, nil
	}

	setEndTimeEvent := &events_issue.SetEndTimeEvent{}
	if event.EventData.MessageIs(setEndTimeEvent) {
		err = event.EventData.UnmarshalTo(setEndTimeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.SetEndTime {
				//TODO
			}
		}
		return true, nil
	}

	cancelEndTimeEvent := &events_issue.CancelEndTimeEvent{}
	if event.EventData.MessageIs(cancelEndTimeEvent) {
		err = event.EventData.UnmarshalTo(cancelEndTimeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.CancelEndTime {
				//TODO
			}
		}
		return true, nil
	}

	setEstimateMinutesEvent := &events_issue.SetEstimateMinutesEvent{}
	if event.EventData.MessageIs(setEstimateMinutesEvent) {
		err = event.EventData.UnmarshalTo(setEstimateMinutesEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.SetEstimateMinutes {
				//TODO
			}
		}
		return true, nil
	}

	cancelEstimateMinutesEvent := &events_issue.CancelEstimateMinutesEvent{}
	if event.EventData.MessageIs(cancelEstimateMinutesEvent) {
		err = event.EventData.UnmarshalTo(cancelEstimateMinutesEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.CancelEstimateMinutes {
				//TODO
			}
		}
		return true, nil
	}

	setRemainMinutesEvent := &events_issue.SetRemainMinutesEvent{}
	if event.EventData.MessageIs(setRemainMinutesEvent) {
		err = event.EventData.UnmarshalTo(setRemainMinutesEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.SetRemainMinutes {
				//TODO
			}
		}
		return true, nil
	}

	cancelRemainMinutesEvent := &events_issue.CancelRemainMinutesEvent{}
	if event.EventData.MessageIs(cancelRemainMinutesEvent) {
		err = event.EventData.UnmarshalTo(cancelRemainMinutesEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.CancelRemainMinutes {
				//TODO
			}
		}
		return true, nil
	}

	createSubIssueEvent := &events_issue.CreateSubIssueEvent{}
	if event.EventData.MessageIs(createSubIssueEvent) {
		err = event.EventData.UnmarshalTo(createSubIssueEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.CreateSubIssue {
				//TODO
			}
		}
		return true, nil
	}

	updateSubIssueEvent := &events_issue.UpdateSubIssueEvent{}
	if event.EventData.MessageIs(updateSubIssueEvent) {
		err = event.EventData.UnmarshalTo(updateSubIssueEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.UpdateSubIssue {
				//TODO
			}
		}
		return true, nil
	}

	updateSubIssueStateEvent := &events_issue.UpdateSubIssueStateEvent{}
	if event.EventData.MessageIs(updateSubIssueStateEvent) {
		err = event.EventData.UnmarshalTo(updateSubIssueStateEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.UpdateSubIssueState {
				//TODO
			}
		}
		return true, nil
	}

	removeSubIssueEvent := &events_issue.RemoveSubIssueEvent{}
	if event.EventData.MessageIs(removeSubIssueEvent) {
		err = event.EventData.UnmarshalTo(removeSubIssueEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.RemoveSubIssue {
				//TODO
			}
		}
		return true, nil
	}

	addDependenceEvent := &events_issue.AddDependenceEvent{}
	if event.EventData.MessageIs(addDependenceEvent) {
		err = event.EventData.UnmarshalTo(addDependenceEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.AddDependence {
				//TODO
			}
		}
		return true, nil
	}

	removeDependenceEvent := &events_issue.RemoveDependenceEvent{}
	if event.EventData.MessageIs(removeDependenceEvent) {
		err = event.EventData.UnmarshalTo(removeDependenceEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.IssueEvCfg.RemoveDependence {
				//TODO
			}
		}
		return true, nil
	}

	return false, nil
}
