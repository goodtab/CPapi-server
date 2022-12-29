package events_subscribe

import (
	"jihulab.com/linksaas/proto-gen-go/events/events_project"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processProjectEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error

	createProjectEvent := &events_project.CreateProjectEvent{}
	if event.EventData.MessageIs(createProjectEvent) {
		err = event.EventData.UnmarshalTo(createProjectEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateProject {
				//TODO
			}
		}
		return true, nil
	}

	updateProjectEvent := &events_project.UpdateProjectEvent{}
	if event.EventData.MessageIs(updateProjectEvent) {
		err = event.EventData.UnmarshalTo(updateProjectEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateProject {
				//TODO
			}
		}
		return true, nil
	}

	openProjectEvent := &events_project.OpenProjectEvent{}
	if event.EventData.MessageIs(openProjectEvent) {
		err = event.EventData.UnmarshalTo(openProjectEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.OpenProject {
				//TODO
			}
		}
		return true, nil
	}

	closeProjectEvent := &events_project.CloseProjectEvent{}
	if event.EventData.MessageIs(closeProjectEvent) {
		err = event.EventData.UnmarshalTo(closeProjectEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CloseProject {
				//TODO
			}
		}
		return true, nil
	}

	removeProjectEvent := &events_project.RemoveProjectEvent{}
	if event.EventData.MessageIs(removeProjectEvent) {
		err = event.EventData.UnmarshalTo(removeProjectEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveProject {
				//TODO
			}
		}
		return true, nil
	}

	genInviteEvent := &events_project.GenInviteEvent{}
	if event.EventData.MessageIs(genInviteEvent) {
		err = event.EventData.UnmarshalTo(genInviteEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.GenInvite {
				//TODO
			}
		}
		return true, nil
	}

	joinProjectEvent := &events_project.JoinProjectEvent{}
	if event.EventData.MessageIs(joinProjectEvent) {
		err = event.EventData.UnmarshalTo(joinProjectEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.JoinProject {
				//TODO
			}
		}
		return true, nil
	}

	leaveProjectEvent := &events_project.LeaveProjectEvent{}
	if event.EventData.MessageIs(leaveProjectEvent) {
		err = event.EventData.UnmarshalTo(leaveProjectEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.LeaveProject {
				//TODO
			}
		}
		return true, nil
	}

	createRoleEvent := &events_project.CreateRoleEvent{}
	if event.EventData.MessageIs(createRoleEvent) {
		err = event.EventData.UnmarshalTo(createRoleEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateRole {
				//TODO
			}
		}
		return true, nil
	}

	updateRoleEvent := &events_project.UpdateRoleEvent{}
	if event.EventData.MessageIs(updateRoleEvent) {
		err = event.EventData.UnmarshalTo(updateRoleEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateRole {
				//TODO
			}
		}
		return true, nil
	}

	removeRoleEvent := &events_project.RemoveRoleEvent{}
	if event.EventData.MessageIs(removeRoleEvent) {
		err = event.EventData.UnmarshalTo(removeRoleEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveRole {
				//TODO
			}
		}
		return true, nil
	}

	updateProjectMemberEvent := &events_project.UpdateProjectMemberEvent{}
	if event.EventData.MessageIs(updateProjectMemberEvent) {
		err = event.EventData.UnmarshalTo(updateProjectMemberEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateProjectMember {
				//TODO
			}
		}
		return true, nil
	}

	removeProjectMemberEvent := &events_project.RemoveProjectMemberEvent{}
	if event.EventData.MessageIs(removeProjectMemberEvent) {
		err = event.EventData.UnmarshalTo(removeProjectMemberEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveProjectMember {
				//TODO
			}
		}
		return true, nil
	}

	setProjectMemberRoleEvent := &events_project.SetProjectMemberRoleEvent{}
	if event.EventData.MessageIs(setProjectMemberRoleEvent) {
		err = event.EventData.UnmarshalTo(setProjectMemberRoleEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.SetProjectMemberRole {
				//TODO
			}
		}
		return true, nil
	}

	createChannelEvent := &events_project.CreateChannelEvent{}
	if event.EventData.MessageIs(createChannelEvent) {
		err = event.EventData.UnmarshalTo(createChannelEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateChannel {
				//TODO
			}
		}
		return true, nil
	}

	updateChannelEvent := &events_project.UpdateChannelEvent{}
	if event.EventData.MessageIs(updateChannelEvent) {
		err = event.EventData.UnmarshalTo(updateChannelEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateChannel {
				//TODO
			}
		}
		return true, nil
	}

	openChannelEvent := &events_project.OpenChannelEvent{}
	if event.EventData.MessageIs(openChannelEvent) {
		err = event.EventData.UnmarshalTo(openChannelEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.OpenChannel {
				//TODO
			}
		}
		return true, nil
	}

	closeChannelEvent := &events_project.CloseChannelEvent{}
	if event.EventData.MessageIs(closeChannelEvent) {
		err = event.EventData.UnmarshalTo(closeChannelEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CloseChannel {
				//TODO
			}
		}
		return true, nil
	}

	removeChannelEvent := &events_project.RemoveChannelEvent{}
	if event.EventData.MessageIs(removeChannelEvent) {
		err = event.EventData.UnmarshalTo(removeChannelEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveChannel {
				//TODO
			}
		}
		return true, nil
	}

	addChannelMemberEvent := &events_project.AddChannelMemberEvent{}
	if event.EventData.MessageIs(addChannelMemberEvent) {
		err = event.EventData.UnmarshalTo(addChannelMemberEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.AddChannelMember {
				//TODO
			}
		}
		return true, nil
	}
	removeChannelMemberEvent := &events_project.RemoveChannelMemberEvent{}
	if event.EventData.MessageIs(removeChannelMemberEvent) {
		err = event.EventData.UnmarshalTo(removeChannelMemberEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveChannelMember {
				//TODO
			}
		}
		return true, nil
	}

	createAppraiseEvent := &events_project.CreateAppraiseEvent{}
	if event.EventData.MessageIs(createAppraiseEvent) {
		err = event.EventData.UnmarshalTo(createAppraiseEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateAppraise {
				//TODO
			}
		}
		return true, nil
	}

	updateAppraiseEvent := &events_project.UpdateAppraiseEvent{}
	if event.EventData.MessageIs(updateAppraiseEvent) {
		err = event.EventData.UnmarshalTo(updateAppraiseEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateAppraise {
				//TODO
			}
		}
		return true, nil
	}

	removeAppraiseEvent := &events_project.RemoveAppraiseEvent{}
	if event.EventData.MessageIs(removeAppraiseEvent) {
		err = event.EventData.UnmarshalTo(removeAppraiseEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveAppraise {
				//TODO
			}
		}
		return true, nil
	}

	addProjectAppEvent := &events_project.AddProjectAppEvent{}
	if event.EventData.MessageIs(addProjectAppEvent) {
		err = event.EventData.UnmarshalTo(addProjectAppEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.AddProjectApp {
				//TODO
			}
		}
		return true, nil
	}

	removeProjectAppEvent := &events_project.RemoveProjectAppEvent{}
	if event.EventData.MessageIs(removeProjectAppEvent) {
		err = event.EventData.UnmarshalTo(removeProjectAppEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveProjectApp {
				//TODO
			}
		}
		return true, nil
	}

	createGoalEvent := &events_project.CreateGoalEvent{}
	if event.EventData.MessageIs(createGoalEvent) {
		err = event.EventData.UnmarshalTo(createGoalEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateGoal {
				//TODO
			}
		}
		return true, nil
	}

	updateGoalEvent := &events_project.UpdateGoalEvent{}
	if event.EventData.MessageIs(updateGoalEvent) {
		err = event.EventData.UnmarshalTo(updateGoalEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateGoal {
				//TODO
			}
		}
		return true, nil
	}

	changeOwnerEvent := &events_project.ChangeOwnerEvent{}
	if event.EventData.MessageIs(changeOwnerEvent) {
		err = event.EventData.UnmarshalTo(changeOwnerEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.ChangeOwner {
				//TODO
			}
		}
		return true, nil
	}

	createEventSubscribeEvent := &events_project.CreateEventSubscribeEvent{}
	if event.EventData.MessageIs(createEventSubscribeEvent) {
		err = event.EventData.UnmarshalTo(createEventSubscribeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.CreateSubscribe {
				//TODO
			}
		}
		return true, nil
	}

	updateEventSubscribeEvent := &events_project.UpdateEventSubscribeEvent{}
	if event.EventData.MessageIs(updateEventSubscribeEvent) {
		err = event.EventData.UnmarshalTo(updateEventSubscribeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.UpdateSubscribe {
				//TODO
			}
		}
		return true, nil
	}

	removeEventSubscribeEvent := &events_project.RemoveEventSubscribeEvent{}
	if event.EventData.MessageIs(removeEventSubscribeEvent) {
		err = event.EventData.UnmarshalTo(removeEventSubscribeEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ProjectEvCfg.RemoveSubscribe {
				//TODO
			}
		}
		return true, nil
	}

	return false, nil
}
