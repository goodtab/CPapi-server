package events_subscribe

import (
	"fmt"
	"strings"

	"atomgit.com/openlinksaas/proto-gen-go.git/events/events_idea"
	"atomgit.com/openlinksaas/proto-gen-go.git/events_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_idea_api"
)

func processIdeaEvent(event *events_api.Event, cfgItemList []*CfgItem) (bool, error) {
	var err error
	var msg string

	{
		createIdeaEvent := &events_idea.CreateIdeaEvent{}
		if event.EventData.MessageIs(createIdeaEvent) {
			err = event.EventData.UnmarshalTo(createIdeaEvent)
			if err != nil {
				return false, err
			}
			tagNameList := []string{}
			for _, tag := range createIdeaEvent.TagList {
				tagNameList = append(tagNameList, tag.TagName)
			}
			msg = fmt.Sprintf("%s 在项目 %s 创建知识点 %s (标签: %s,关键词 %s)。", event.UserDisplayName, event.ProjectName,
				createIdeaEvent.Title, strings.Join(tagNameList, " "), strings.Join(createIdeaEvent.KeywordList, " "))
			for _, cfgItem := range cfgItemList {
				if cfgItem.eventCfg.IdeaEvCfg.CreateIdea {
					sendChatMsg(msg, cfgItem.subItem)
				}
			}
			return true, nil
		}
	}

	{
		updateIdeaContentEvent := &events_idea.UpdateIdeaContentEvent{}
		if event.EventData.MessageIs(updateIdeaContentEvent) {
			err = event.EventData.UnmarshalTo(updateIdeaContentEvent)
			if err != nil {
				return false, err
			}
			msg = fmt.Sprintf("%s 在项目 %s 更新知识点 %s 内容 (原标题 %s)。", event.UserDisplayName, event.ProjectName, updateIdeaContentEvent.NewTitle, updateIdeaContentEvent.OldTitle)
			for _, cfgItem := range cfgItemList {
				if cfgItem.eventCfg.IdeaEvCfg.UpdateIdeaContent {
					sendChatMsg(msg, cfgItem.subItem)
				}
			}
			return true, nil
		}
	}

	{
		updateIdeaTagEvent := &events_idea.UpdateIdeaTagEvent{}
		if event.EventData.MessageIs(updateIdeaTagEvent) {
			err = event.EventData.UnmarshalTo(updateIdeaTagEvent)
			if err != nil {
				return false, err
			}
			oldTagNameList := []string{}
			for _, tag := range updateIdeaTagEvent.OldTagList {
				oldTagNameList = append(oldTagNameList, tag.TagName)
			}
			newTagNameList := []string{}
			for _, tag := range updateIdeaTagEvent.NewTagList {
				newTagNameList = append(newTagNameList, tag.TagName)
			}

			msg = fmt.Sprintf("%s 在项目 %s 更新知识点 %s 标签(新标签 %s,原标签 %s)。", event.UserDisplayName, event.ProjectName,
				updateIdeaTagEvent.Title, strings.Join(newTagNameList, " "), strings.Join(oldTagNameList, " "))
			for _, cfgItem := range cfgItemList {
				if cfgItem.eventCfg.IdeaEvCfg.UpdateIdeaTag {
					sendChatMsg(msg, cfgItem.subItem)
				}
			}
			return true, nil
		}
	}

	{
		updateIdeaKeywordEvent := &events_idea.UpdateIdeaKeywordEvent{}
		if event.EventData.MessageIs(updateIdeaKeywordEvent) {
			err = event.EventData.UnmarshalTo(updateIdeaKeywordEvent)
			if err != nil {
				return false, err
			}
			msg = fmt.Sprintf("%s 在项目 %s 更新知识点 %s 关键词(新关键词 %s,原关键词 %s)。", event.UserDisplayName, event.ProjectName,
				updateIdeaKeywordEvent.Title, strings.Join(updateIdeaKeywordEvent.NewKeywordList, " "), strings.Join(updateIdeaKeywordEvent.OldKeywordList, " "))
			for _, cfgItem := range cfgItemList {
				if cfgItem.eventCfg.IdeaEvCfg.UpdateIdeaKeyword {
					sendChatMsg(msg, cfgItem.subItem)
				}
			}
			return true, nil
		}
	}

	{
		lockIdeaEvent := &events_idea.LockIdeaEvent{}
		if event.EventData.MessageIs(lockIdeaEvent) {
			err = event.EventData.UnmarshalTo(lockIdeaEvent)
			if err != nil {
				return false, err
			}
			msg = fmt.Sprintf("%s 在项目 %s 锁定知识点 %s。", event.UserDisplayName, event.ProjectName, lockIdeaEvent.Title)
			for _, cfgItem := range cfgItemList {
				if cfgItem.eventCfg.IdeaEvCfg.LockIdea {
					sendChatMsg(msg, cfgItem.subItem)
				}
			}
			return true, nil
		}
	}

	{
		unlockIdeaEvent := &events_idea.UnlockIdeaEvent{}
		if event.EventData.MessageIs(unlockIdeaEvent) {
			err = event.EventData.UnmarshalTo(unlockIdeaEvent)
			if err != nil {
				return false, err
			}
			msg = fmt.Sprintf("%s 在项目 %s 解锁知识点 %s。", event.UserDisplayName, event.ProjectName, unlockIdeaEvent.Title)
			for _, cfgItem := range cfgItemList {
				if cfgItem.eventCfg.IdeaEvCfg.UnlockIdea {
					sendChatMsg(msg, cfgItem.subItem)
				}
			}
			return true, nil
		}
	}

	{
		removeIdeaEvent := &events_idea.RemoveIdeaEvent{}
		if event.EventData.MessageIs(removeIdeaEvent) {
			err = event.EventData.UnmarshalTo(removeIdeaEvent)
			if err != nil {
				return false, err
			}
			msg = fmt.Sprintf("%s 在项目 %s 删除知识点 %s。", event.UserDisplayName, event.ProjectName, removeIdeaEvent.Title)
			for _, cfgItem := range cfgItemList {
				if cfgItem.eventCfg.IdeaEvCfg.RemoveIdea {
					sendChatMsg(msg, cfgItem.subItem)
				}
			}
			return true, nil
		}
	}

	{
		setAppraiseEvent := &events_idea.SetAppraiseEvent{}
		if event.EventData.MessageIs(setAppraiseEvent) {
			err = event.EventData.UnmarshalTo(setAppraiseEvent)
			if err != nil {
				return false, err
			}
			appraiseText := "赞同"
			if setAppraiseEvent.AppriaseType == uint32(project_idea_api.APPRAISE_TYPE_APPRAISE_DIS_AGREE) {
				appraiseText = "不赞同"
			}
			msg = fmt.Sprintf("%s 在项目 %s %s 知识点 %s。", event.UserDisplayName, event.ProjectName, appraiseText, setAppraiseEvent.Title)
			for _, cfgItem := range cfgItemList {
				if cfgItem.eventCfg.IdeaEvCfg.SetAppraise {
					sendChatMsg(msg, cfgItem.subItem)
				}
			}
			return true, nil
		}
	}

	{
		cancelAppraiseEvent := &events_idea.CancelAppraiseEvent{}
		if event.EventData.MessageIs(cancelAppraiseEvent) {
			err = event.EventData.UnmarshalTo(cancelAppraiseEvent)
			if err != nil {
				return false, err
			}
			msg = fmt.Sprintf("%s 在项目 %s 取消标记 知识点 %s。", event.UserDisplayName, event.ProjectName, cancelAppraiseEvent.Title)
			for _, cfgItem := range cfgItemList {
				if cfgItem.eventCfg.IdeaEvCfg.CancelAppraise {
					sendChatMsg(msg, cfgItem.subItem)
				}
			}
			return true, nil
		}
	}

	return false, nil
}
