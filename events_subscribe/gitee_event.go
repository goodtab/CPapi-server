package events_subscribe

import (
	"jihulab.com/linksaas/proto-gen-go/events/events_gitee"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processGiteeEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error

	pushEvent := &events_gitee.PushEvent{}
	if event.EventData.MessageIs(pushEvent) {
		err = event.EventData.UnmarshalTo(pushEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GiteeEvCfg.Push {
				//TODO
			}
		}
		return true, nil
	}

	issueEvent := &events_gitee.IssueEvent{}
	if event.EventData.MessageIs(issueEvent) {
		err = event.EventData.UnmarshalTo(issueEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GiteeEvCfg.Issue {
				//TODO
			}
		}
		return true, nil
	}

	pullRequestEvent := &events_gitee.PullRequestEvent{}
	if event.EventData.MessageIs(pullRequestEvent) {
		err = event.EventData.UnmarshalTo(pullRequestEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GiteeEvCfg.PullRequest {
				//TODO
			}
		}
		return true, nil
	}

	noteEvent := &events_gitee.NoteEvent{}
	if event.EventData.MessageIs(noteEvent) {
		err = event.EventData.UnmarshalTo(noteEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GiteeEvCfg.Note {
				//TODO
			}
		}
		return true, nil
	}

	return false, nil
}
