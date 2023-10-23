package events_subscribe

import (
	"fmt"

	"jihulab.com/linksaas/proto-gen-go/events/events_sprit"
	"jihulab.com/linksaas/proto-gen-go/events_api"
)

func processSpritEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	linkDocEvent := &events_sprit.LinkDocEvent{}
	if event.EventData.MessageIs(linkDocEvent) {
		err = event.EventData.UnmarshalTo(linkDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 关联迭代 %s 和文档 %s。", event.UserDisplayName, event.ProjectName, linkDocEvent.SpritTitle, linkDocEvent.DocTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.LinkDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	cancelLinkDocEvent := &events_sprit.CancelLinkDocEvent{}
	if event.EventData.MessageIs(cancelLinkDocEvent) {
		err = event.EventData.UnmarshalTo(cancelLinkDocEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 取消迭代 %s 和文档 %s 关联。", event.UserDisplayName, event.ProjectName, cancelLinkDocEvent.SpritTitle, cancelLinkDocEvent.DocTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.SpritEvCfg.CancelLinkDoc {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
