package events_subscribe

import (
	"jihulab.com/linksaas/proto-gen-go/events/events_gitlab"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processGitlabEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error

	buildEvent := &events_gitlab.BuildEvent{}
	if event.EventData.MessageIs(buildEvent) {
		err = event.EventData.UnmarshalTo(buildEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GitlabEvCfg.Build {
				//TODO
			}
		}
		return true, nil
	}

	commentEvent := &events_gitlab.CommentEvent{}
	if event.EventData.MessageIs(commentEvent) {
		err = event.EventData.UnmarshalTo(commentEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GitlabEvCfg.Comment {
				//TODO
			}
		}
		return true, nil
	}

	issueEvent := &events_gitlab.IssueEvent{}
	if event.EventData.MessageIs(issueEvent) {
		err = event.EventData.UnmarshalTo(issueEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GitlabEvCfg.Issue {
				//TODO
			}
		}
		return true, nil
	}

	jobEvent := &events_gitlab.JobEvent{}
	if event.EventData.MessageIs(jobEvent) {
		err = event.EventData.UnmarshalTo(jobEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GitlabEvCfg.Job {
				//TODO
			}
		}
		return true, nil
	}

	mergeRequestEvent := &events_gitlab.MergeRequestEvent{}
	if event.EventData.MessageIs(mergeRequestEvent) {
		err = event.EventData.UnmarshalTo(mergeRequestEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GitlabEvCfg.MergeRequest {
				//TODO
			}
		}
		return true, nil
	}

	pipelineEvent := &events_gitlab.PipelineEvent{}
	if event.EventData.MessageIs(pipelineEvent) {
		err = event.EventData.UnmarshalTo(pipelineEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GitlabEvCfg.Pipeline {
				//TODO
			}
		}
		return true, nil
	}

	pushEvent := &events_gitlab.PushEvent{}
	if event.EventData.MessageIs(pushEvent) {
		err = event.EventData.UnmarshalTo(pushEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GitlabEvCfg.Push {
				//TODO
			}
		}
		return true, nil
	}

	tagEvent := &events_gitlab.TagEvent{}
	if event.EventData.MessageIs(tagEvent) {
		err = event.EventData.UnmarshalTo(tagEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GitlabEvCfg.Tag {
				//TODO
			}
		}
		return true, nil
	}

	wikiEvent := &events_gitlab.WikiEvent{}
	if event.EventData.MessageIs(wikiEvent) {
		err = event.EventData.UnmarshalTo(wikiEvent)
		if err != nil {
			return false, err
		}
		//TODO
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.GitlabEvCfg.Wiki {
				//TODO
			}
		}
		return true, nil
	}

	return false, nil
}
