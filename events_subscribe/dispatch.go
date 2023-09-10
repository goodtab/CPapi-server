package events_subscribe

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/proto"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/events_subscribe_api"
	"jihulab.com/linksaas/server/api-server/dao/event_dao"
)

type CfgItem struct {
	subItem  *event_dao.SubscribeInfoDbItem
	eventCfg *events_subscribe_api.EventCfg
}

func DispatchEvent(event *events_api.Event) error {

	defer func() {
		err2 := recover()
		fmt.Println(err2)
	}()

	subItemList, err := event_dao.SubscribeDao.List(context.Background(), event.ProjectId)
	if err != nil {
		return err
	}
	cfgItemList := []*CfgItem{}
	for _, subItem := range subItemList {
		eventCfg := &events_subscribe_api.EventCfg{}
		err = proto.Unmarshal(subItem.EventCfgData, eventCfg)
		if err != nil {
			return err
		}
		if eventCfg.ScriptEvCfg == nil {
			eventCfg.ScriptEvCfg = &events_subscribe_api.ScriptEvCfg{}
		}
		cfgItemList = append(cfgItemList, &CfgItem{
			subItem:  subItem,
			eventCfg: eventCfg,
		})
	}
	ok, err := processProjectEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processBookShelfEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processDocEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processEarthlyEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processScriptEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processExtEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processGiteeEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processGitlabEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processIssueEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processRobotEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processSpritEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processTestCaseEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	ok, err = processRequirementEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	ok, err = processCodeEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	ok, err = processIdeaEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	ok, err = processDataAnnoEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	ok, err = processApiCollectionEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	ok, err = processAtomGitEvent(event, cfgItemList)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	return nil
}
