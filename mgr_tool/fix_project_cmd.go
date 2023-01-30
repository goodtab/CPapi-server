package main

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
)

var fixProjectCmd = &cobra.Command{
	Use:  "fixProject",
	RunE: fixProject,
}

func fixProject(cmd *cobra.Command, args []string) error {
	err := initDao()
	if err != nil {
		return err
	}
	projectItemList, err := project_dao.ProjectInfoDao.ListAll(context.Background(), 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, projectItem := range projectItemList {
		err = addDefaultDocSpaceIfNeed(projectItem)
		if err != nil {
			return err
		}
		err = removeOwnerIfNeed(projectItem)
		if err != nil {
			return err
		}
	}
	return nil
}

func addDefaultDocSpaceIfNeed(projectItem *project_dao.ProjectInfoDbItem) error {
	if projectItem.DefaultDocSpaceId != "" {
		return nil
	}
	projectItem.DefaultDocSpaceId = uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	err := project_doc_dao.DocSpaceDao.Insert(context.Background(), &project_doc_dao.DocSpaceDbItem{
		DocSpaceId: projectItem.DefaultDocSpaceId,
		BaseInfo: project_doc_dao.BaseDocSpaceDbItem{
			Title: "项目文档",
		},
		ProjectId:      projectItem.ProjectId,
		CreateTime:     nowTime,
		UpdateTime:     nowTime,
		CreateUserId:   projectItem.OwnerUserId,
		DocCount:       0,
		SystemDocSpace: true,
		Removed:        false,
	})
	if err != nil {
		return err
	}
	err = project_dao.ProjectInfoDao.UpdateProject(context.Background(), projectItem)
	if err != nil {
		return err
	}
	fmt.Println("fix default doc space for project", projectItem.BasicInfo.ProjectName)
	return nil
}

func removeOwnerIfNeed(projectItem *project_dao.ProjectInfoDbItem) error {
	if !projectItem.Closed {
		return nil
	}
	memberItemList, err := project_dao.MemberInfoDao.ListMember(context.Background(), projectItem.ProjectId, true, false)
	if err != nil {
		return err
	}
	if len(memberItemList) > 0 {
		return nil
	}
	return project_dao.ProjectInfoDao.ClearOwner(context.Background(), projectItem.ProjectId)
}
