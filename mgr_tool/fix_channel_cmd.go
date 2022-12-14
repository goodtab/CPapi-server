package main

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

var fixChannelCmd = &cobra.Command{
	Use:  "fixChannel",
	RunE: fixChannel,
}

func fixChannel(cmd *cobra.Command, args []string) error {
	err := initDao()
	if err != nil {
		return err
	}
	projectItemList, err := project_dao.ProjectInfoDao.ListAll(context.Background(), 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, projectItem := range projectItemList {
		err = createDefaultChanIfNeed(projectItem)
		if err != nil {
			return err
		}
		memberItemList, err := project_dao.MemberInfoDao.ListMember(context.Background(), projectItem.ProjectId, true, false)
		if err != nil {
			return err
		}
		err = fixChannelMember(projectItem.ProjectId, projectItem.DefaultChannelId, memberItemList)
		if err != nil {
			return err
		}
		for _, memberItem := range memberItemList {
			err = createReminderChanIfNeed(memberItem)
			if err != nil {
				return err
			}
			err = fixChannelMember(projectItem.ProjectId, memberItem.ReminderChannelId, []*project_dao.MemberInfoDbItem{memberItem})
			if err != nil {
				return err
			}
		}

	}
	return nil
}

func fixChannelMember(projectId, channelId string, memberItemList []*project_dao.MemberInfoDbItem) error {
	nowTime := time.Now().UnixNano() / 1e6
	for _, memberItem := range memberItemList {
		exist, err := channel_dao.ChannelMemberInfoDao.Exist(context.Background(), projectId, channelId, memberItem.MemberUserId)
		if err != nil {
			return err
		}
		if exist {
			continue
		}
		err = channel_dao.ChannelMemberInfoDao.Insert(context.Background(), &channel_dao.ChannelMemberInfoDbItem{
			ChannelId:      channelId,
			MemberUserId:   memberItem.MemberUserId,
			ProjectId:      projectId,
			JoinTime:       nowTime,
			UnReadMsgCount: 0,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func createDefaultChanIfNeed(projectItem *project_dao.ProjectInfoDbItem) error {
	//创建默认频道
	if projectItem.DefaultChannelId == "" {
		projectItem.DefaultChannelId = uuid.NewString()
		err := project_dao.ProjectInfoDao.UpdateByAdmin(context.Background(), projectItem)
		if err != nil {
			return err
		}
	}
	exist, err := channel_dao.ChannelInfoDao.Exist(context.Background(), projectItem.ProjectId, projectItem.DefaultChannelId)
	if err != nil {
		return err
	}
	if exist {
		return nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	err = channel_dao.ChannelInfoDao.Insert(context.Background(), &channel_dao.ChannelInfoDbItem{
		ChannelId: projectItem.DefaultChannelId,
		ProjectId: projectItem.ProjectId,
		BasicInfo: channel_dao.BasicChannelInfoDbItem{
			ChannelName: "全体成员",
			PubChannel:  true,
		},
		CreateTime:    nowTime,
		UpdateTime:    nowTime,
		Closed:        false,
		OwnerUserId:   projectItem.OwnerUserId,
		SystemChannel: true,
		ReadOnly:      false,
		TopWeight:     0,
		Orphan:        false,
	})
	if err != nil {
		return err
	}
	fmt.Println("create default channel for project ", projectItem.BasicInfo.ProjectName)
	return nil
}

func createReminderChanIfNeed(memberItem *project_dao.MemberInfoDbItem) error {
	if memberItem.ReminderChannelId == "" {
		memberItem.ReminderChannelId = uuid.NewString()
		err := project_dao.MemberInfoDao.UpdateByAdmin(context.Background(), memberItem)
		if err != nil {
			return err
		}
	}
	exist, err := channel_dao.ChannelInfoDao.Exist(context.Background(), memberItem.ProjectId, memberItem.ReminderChannelId)
	if err != nil {
		return err
	}
	if exist {
		return nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	err = channel_dao.ChannelInfoDao.Insert(context.Background(), &channel_dao.ChannelInfoDbItem{
		ChannelId: memberItem.ReminderChannelId,
		ProjectId: memberItem.ProjectId,
		BasicInfo: channel_dao.BasicChannelInfoDbItem{
			ChannelName: "提到我的",
			PubChannel:  false,
		},
		CreateTime:    nowTime,
		UpdateTime:    nowTime,
		Closed:        false,
		OwnerUserId:   memberItem.MemberUserId,
		SystemChannel: true,
		ReadOnly:      true,
		TopWeight:     0,
		Orphan:        false,
	})
	if err != nil {
		return err
	}
	fmt.Println("create reminder channel for member ", memberItem.ProjectId, memberItem.MemberUserId)
	return nil
}
