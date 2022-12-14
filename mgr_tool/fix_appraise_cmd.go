package main

import (
	"context"
	"fmt"
	"math"

	"github.com/spf13/cobra"
	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

var fixAppraiseCmd = &cobra.Command{
	Use:  "fixAppraise",
	RunE: fixAppraise,
}

func fixAppraise(cmd *cobra.Command, args []string) error {
	err := initDao()
	if err != nil {
		return err
	}
	userItemList, err := user_dao.UserInfoDao.ListAll(context.Background(), false, 0, 0, math.MaxInt64)
	if err != nil {
		return nil
	}
	for _, userItem := range userItemList {
		exist, err := appraise_dao.UserScoreDao.Exist(context.Background(), userItem.UserId)
		if err != nil {
			return err
		}
		if exist {
			continue
		}
		err = appraise_dao.UserScoreDao.Insert(context.Background(), &appraise_dao.UserScoreDbItem{
			UserId: userItem.UserId,
		})
		if err != nil {
			return err
		}
		fmt.Printf("create user score info for user %s\n", userItem.UserName)
	}
	prjItemList, err := project_dao.ProjectInfoDao.ListAll(context.Background(), 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, prjItem := range prjItemList {
		memberItemList, err := project_dao.MemberInfoDao.ListMember(context.Background(), prjItem.ProjectId, false, false)
		if err != nil {
			return err
		}
		for _, memberItem := range memberItemList {
			exist, err := appraise_dao.AppraiseScoreDao.Exist(context.Background(), memberItem.ProjectId, "", memberItem.MemberId)
			if err != nil {
				return err
			}
			if exist {
				continue
			}
			err = appraise_dao.AppraiseScoreDao.Insert(context.Background(), &appraise_dao.AppraiseScoreDbItem{
				ProjectId:  memberItem.ProjectId,
				AppraiseId: "",
				UserId:     memberItem.MemberUserId,
				MinScore:   99,
				MaxScore:   0,
				TotalScore: 0,
				VoteCount:  0,
			})
			if err != nil {
				return err
			}
			fmt.Printf("create project score info for project:%s user:%s\n", prjItem.BasicInfo.ProjectName, memberItem.MemberUserId)
		}
	}
	return nil
}
