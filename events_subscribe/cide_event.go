package events_subscribe

import (
	"fmt"

	"jihulab.com/linksaas/proto-gen-go/events/events_cicd"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processCiCdEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createPipeLineEvent := &events_cicd.CreatePipeLineEvent{}
	if event.EventData.MessageIs(createPipeLineEvent) {
		err = event.EventData.UnmarshalTo(createPipeLineEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建流水线 %s。", event.UserDisplayName, event.ProjectName, createPipeLineEvent.PipeLineName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.CiCdEvCfg.CreatePipeLine {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removePipeLineEvent := &events_cicd.RemovePipeLineEvent{}
	if event.EventData.MessageIs(removePipeLineEvent) {
		err = event.EventData.UnmarshalTo(removePipeLineEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除流水线 %s。", event.UserDisplayName, event.ProjectName, removePipeLineEvent.PipeLineName)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.CiCdEvCfg.RemovePipeLine {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
