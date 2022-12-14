package main

import (
	"context"
	"fmt"
	"math"

	"github.com/spf13/cobra"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/search_dao"
)

var rebuildSearchCmd = &cobra.Command{
	Use: "rebuildSearch",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("need params:[index] index values:doc,chatMsg,issue")
		}
		return nil
	},
	RunE: rebuildSearch,
}

func rebuildSearch(cmd *cobra.Command, args []string) error {
	err := initDao()
	if err != nil {
		return err
	}
	projectItemList, err := project_dao.ProjectInfoDao.ListAll(context.Background(), 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, projectItem := range projectItemList {
		if args[0] == "doc" {
			err = rebuildSearchDoc(projectItem.ProjectId)
			if err != nil {
				return err
			}
		} else if args[0] == "chatMsg" {
			err = rebuildSearchChatMsg(projectItem.ProjectId)
			if err != nil {
				return err
			}
		} else if args[0] == "issue" {
			err = rebuildSearchIssue(projectItem.ProjectId)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func rebuildSearchDoc(projectId string) error {
	docItemList, err := project_doc_dao.DocDao.ListByProject(context.Background(), projectId)
	if err != nil {
		return err
	}
	for _, docItem := range docItemList {
		contentItem, err := project_doc_dao.DocContentDao.Get(context.Background(), docItem.DocId)
		if err != nil {
			return err
		}
		err = search_dao.DocIndexDao.Update(docItem.DocId, &search_dao.DocIndexDbItem{
			ProjectId:     projectId,
			TimeStamp:     docItem.UpdateTime,
			Title:         docItem.BaseInfo.Title,
			Content:       contentItem.Content,
			DocSpaceId:    docItem.DocSpaceId,
			ReadForAll:    docItem.BaseInfo.DocPerm.ReadForAll,
			ExtraUserList: docItem.BaseInfo.DocPerm.ExtraReadUserIdList,
		})
		if err != nil {
			return err
		}
		fmt.Println("update doc index", docItem.DocId, docItem.BaseInfo.Title)
	}
	return nil
}

func rebuildSearchChatMsg(projectId string) error {
	chItemList, err := channel_dao.ChannelInfoDao.List(context.Background(), projectId, &channel_dao.ListChannelInfoParam{})
	if err != nil {
		return err
	}
	for _, chItem := range chItemList {
		if chItem.SystemChannel && chItem.ReadOnly { //不处理 提到我的
			continue
		}
		msgItemList, err := channel_dao.MsgDao.ListByChannelId(context.Background(), projectId, chItem.ChannelId)
		if err != nil {
			return err
		}
		for _, msgItem := range msgItemList {
			dataItem, err := dao.MsgDataDao.Get(context.Background(), msgItem.MsgId)
			if err != nil {
				return err
			}
			err = search_dao.ChannelMsgIndexDao.Update(msgItem.MsgId, &search_dao.ChannelMsgIndexDbItem{
				ProjectId: projectId,
				TimeStamp: msgItem.SendTime,
				Content:   dataItem.Content,
				ChannelId: msgItem.ChannelId,
			})
			if err != nil {
				return err
			}
			fmt.Println("update chat msg index", chItem.ChannelId, msgItem.MsgId)
		}
	}
	return nil
}

func rebuildSearchIssue(projectId string) error {
	issueItemList, err := issue_dao.IssueDao.ListByProjectId(context.Background(), projectId)
	if err != nil {
		return err
	}
	for _, issueItem := range issueItemList {
		err = search_dao.IssueIndexDao.Update(issueItem.IssueId, &search_dao.IssueIndexDbItem{
			ProjectId: projectId,
			TimeStamp: issueItem.UpdateTime,
			Title:     issueItem.BasicInfo.Title,
			Content:   issueItem.BasicInfo.Content,
			IssueType: int8(issueItem.IssueType),
		})
		if nil != err {
			return err
		}
		fmt.Println("update issue index", issueItem.IssueId, issueItem.BasicInfo.Title)
	}
	return nil
}
