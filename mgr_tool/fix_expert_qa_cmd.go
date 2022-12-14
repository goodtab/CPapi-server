package main

import (
	"context"
	"fmt"
	"math"

	"github.com/spf13/cobra"
	"jihulab.com/linksaas/server/api-server/dao/expert_qa_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

var fixExpertQaCmd = &cobra.Command{
	Use:  "fixExpertQa",
	RunE: fixExpertQa,
}

func fixExpertQa(cmd *cobra.Command, args []string) error {
	err := initDao()
	if err != nil {
		return err
	}
	projectItemList, err := project_dao.ProjectInfoDao.ListAll(context.Background(), 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, projectItem := range projectItemList {
		memberItemList, err := project_dao.MemberInfoDao.ListMember(context.Background(), projectItem.ProjectId, false, false)
		if err != nil {
			return err
		}
		for _, memberItem := range memberItemList {
			exist, err := expert_qa_dao.MemberStatusDao.Exist(context.Background(), memberItem.ProjectId, memberItem.MemberUserId)
			if err != nil {
				return err
			}
			if !exist {
				err = expert_qa_dao.MemberStatusDao.Insert(context.Background(), &expert_qa_dao.MemberStatusDbItem{
					ProjectId:       memberItem.ProjectId,
					MemberUserId:    memberItem.MemberUserId,
					NeedAnswerCount: 0,
				})
				if err != nil {
					return err
				}
				fmt.Printf("create expert qa member status for project %s member %s\n", projectItem.BasicInfo.ProjectName, memberItem.MemberUserId)
			}
		}
	}
	return nil
}
