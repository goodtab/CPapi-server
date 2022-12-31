package events_subscribe

import (
	"fmt"

	"jihulab.com/linksaas/proto-gen-go/events/events_test_case"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
)

func getEntryTypeStr(entryType uint32) string {
	if entryType == uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_DIR) {
		return "目录"
	}
	return "测试用例"
}

func processTestCaseEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	createEntryEvent := &events_test_case.CreateEntryEvent{}
	if event.EventData.MessageIs(createEntryEvent) {
		err = event.EventData.UnmarshalTo(createEntryEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 创建 %s %s,父目录 %s。", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(createEntryEvent.EntryType), createEntryEvent.Title, createEntryEvent.ParentTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.CreateEntry {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	moveEntryEvent := &events_test_case.MoveEntryEvent{}
	if event.EventData.MessageIs(moveEntryEvent) {
		err = event.EventData.UnmarshalTo(moveEntryEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 移动 %s %s 到 %s。", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(moveEntryEvent.EntryType), moveEntryEvent.Title, moveEntryEvent.ParentTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.MoveEntry {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateEntryTitleEvent := &events_test_case.UpdateEntryTitleEvent{}
	if event.EventData.MessageIs(updateEntryTitleEvent) {
		err = event.EventData.UnmarshalTo(updateEntryTitleEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 更新 %s %s(原标题 %s)。", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(updateEntryTitleEvent.EntryType), updateEntryTitleEvent.NewTitle, updateEntryTitleEvent.OldTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.UpdateEntryTitle {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeEntryEvent := &events_test_case.RemoveEntryEvent{}
	if event.EventData.MessageIs(removeEntryEvent) {
		err = event.EventData.UnmarshalTo(removeEntryEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 删除 %s %s", event.UserDisplayName, event.ProjectName,
			getEntryTypeStr(removeEntryEvent.EntryType), removeEntryEvent.Title)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.RemoveEntry {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	addRuleEvent := &events_test_case.AddRuleEvent{}
	if event.EventData.MessageIs(addRuleEvent) {
		err = event.EventData.UnmarshalTo(addRuleEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对测试用例 %s 新增验证规则[描述:%s,前置条件:%s,预期结果:%s]。", event.UserDisplayName, event.ProjectName,
			addRuleEvent.EntryTitle, addRuleEvent.RuleInfo.Desc, addRuleEvent.RuleInfo.PreCondition, addRuleEvent.RuleInfo.ExpectResult)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.AddRule {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateRuleEvent := &events_test_case.UpdateRuleEvent{}
	if event.EventData.MessageIs(updateRuleEvent) {
		err = event.EventData.UnmarshalTo(updateRuleEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对测试用例 %s 更新验证规则。新规则:[描述:%s,前置条件:%s,预期结果:%s],旧规则:[描述:%s,前置条件:%s,预期结果:%s]。",
			event.UserDisplayName, event.ProjectName, updateRuleEvent.EntryTitle,
			updateRuleEvent.NewRuleInfo.Desc, updateRuleEvent.NewRuleInfo.PreCondition, updateRuleEvent.NewRuleInfo.ExpectResult,
			updateRuleEvent.OldRuleInfo.Desc, updateRuleEvent.OldRuleInfo.PreCondition, updateRuleEvent.OldRuleInfo.ExpectResult)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.UpdateRule {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeRuleEvent := &events_test_case.RemoveRuleEvent{}
	if event.EventData.MessageIs(removeRuleEvent) {
		err = event.EventData.UnmarshalTo(removeRuleEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对测试用例 %s 删除验证规则[描述:%s,前置条件:%s,预期结果:%s]。", event.UserDisplayName, event.ProjectName, removeRuleEvent.EntryTitle,
			removeRuleEvent.RuleInfo.Desc, removeRuleEvent.RuleInfo.PreCondition, removeRuleEvent.RuleInfo.ExpectResult)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.RemoveRule {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	addMetricEvent := &events_test_case.AddMetricEvent{}
	if event.EventData.MessageIs(addMetricEvent) {
		err = event.EventData.UnmarshalTo(addMetricEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对测试用例 %s 新增测试指标[描述:%s,阈值:%.2f]。", event.UserDisplayName, event.ProjectName, addMetricEvent.EntryTitle,
			addMetricEvent.MetricInfo.Desc, addMetricEvent.MetricInfo.Value)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.AddMetric {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateMetricEvent := &events_test_case.UpdateMetricEvent{}
	if event.EventData.MessageIs(updateMetricEvent) {
		err = event.EventData.UnmarshalTo(updateMetricEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对测试用例 %s 更新测试指标。新测试指标[描述:%s,阈值:%.2f],旧测试指标[描述:%s,阈值:%.2f]。", event.UserDisplayName, event.ProjectName,
			updateMetricEvent.EntryTitle, updateMetricEvent.NewMetricInfo.Desc, updateMetricEvent.NewMetricInfo.Value,
			updateMetricEvent.OldMetricInfo.Desc, updateMetricEvent.OldMetricInfo.Value)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.UpdateMetric {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	removeMetricEvent := &events_test_case.RemoveMetricEvent{}
	if event.EventData.MessageIs(removeMetricEvent) {
		err = event.EventData.UnmarshalTo(removeMetricEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对测试用例 %s 删除测试指标[描述:%s,阈值:%.2f]。", event.UserDisplayName, event.ProjectName,
			removeMetricEvent.EntryTitle, removeMetricEvent.MetricInfo.Desc, removeMetricEvent.MetricInfo.Value)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.RemoveMetric {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	updateContentEvent := &events_test_case.UpdateContentEvent{}
	if event.EventData.MessageIs(updateContentEvent) {
		err = event.EventData.UnmarshalTo(updateContentEvent)
		if err != nil {
			return false, err
		}
		msg = fmt.Sprintf("%s 在项目 %s 对测试用例 %s 更新测试步骤。", event.UserDisplayName, event.ProjectName, updateContentEvent.EntryTitle)
		for _, cfgItem := range cfgItemList {
			if cfgItem.eventCfg.TestCaseEvCfg.UpdateContent {
				sendChatMsg(msg, cfgItem.subItem)
			}
		}
		return true, nil
	}

	return false, nil
}
