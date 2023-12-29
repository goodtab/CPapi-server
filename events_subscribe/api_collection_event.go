package events_subscribe

import (
	"fmt"

	"atomgit.com/openlinksaas/proto-gen-go.git/events/events_api_collection"
	"atomgit.com/openlinksaas/proto-gen-go.git/events_api"
)

func processApiCollectionEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createApiCollectionEvent := &events_api_collection.CreateApiCollectionEvent{}
	if event.EventData.MessageIs(createApiCollectionEvent) {
		err = event.EventData.UnmarshalTo(createApiCollectionEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建API集合 %s。", event.UserDisplayName, event.ProjectName, createApiCollectionEvent.Name)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ApiCollectionEvCfg.Create {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeApiCollectionEvent := &events_api_collection.RemoveApiCollectionEvent{}
	if event.EventData.MessageIs(removeApiCollectionEvent) {
		err = event.EventData.UnmarshalTo(removeApiCollectionEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除API集合 %s。", event.UserDisplayName, event.ProjectName, removeApiCollectionEvent.Name)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.ApiCollectionEvCfg.Remove {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
