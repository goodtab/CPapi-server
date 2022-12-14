package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
)

var fixChannelStateCmd = &cobra.Command{
	Use:  "fixChannelState",
	RunE: fixChannelState,
}

func fixChannelState(cmd *cobra.Command, args []string) error {
	err := initDao()
	if err != nil {
		return err
	}
	chanItemList, err := channel_dao.ChannelInfoDao.ListAll(context.Background())
	if err != nil {
		return err
	}
	for _, chanItem := range chanItemList {
		exist, err := channel_dao.ChannelStateDao.Exist(context.Background(), chanItem.ChannelId)
		if err != nil {
			return err
		}
		if exist {
			continue
		}
		nowTime := time.Now().UnixNano() / 1e6
		msgItemList, err := channel_dao.MsgDao.List(context.Background(), chanItem.ProjectId, chanItem.ChannelId, nowTime, false, project_channel_api.LIST_MSG_TYPE_LIST_MSG_TYPE_BEFORE, 1)
		if err != nil {
			return err
		}
		lastMsgId := ""
		if len(msgItemList) > 0 {
			lastMsgId = msgItemList[0].MsgId
		}
		err = channel_dao.ChannelStateDao.Insert(context.Background(), &channel_dao.ChannelStateDbItem{
			ChannelId: chanItem.ChannelId,
			LastMsgId: lastMsgId,
		})
		if err != nil {
			return err
		}
		fmt.Printf("create channel state ch:%s,msgId:%s\n", chanItem.ChannelId, lastMsgId)
	}
	return nil
}
