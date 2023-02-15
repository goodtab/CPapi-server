package main

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"jihulab.com/linksaas/proto-gen-go/user_kb_api"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_kb_dao"
)

var fixUserKbCmd = &cobra.Command{
	Use:  "fixUserKb",
	RunE: fixUserKb,
}

func fixUserKb(cmd *cobra.Command, args []string) error {
	err := initDao()
	if err != nil {
		return err
	}
	userItemList, err := user_dao.UserInfoDao.ListAll(context.Background(), false, 0, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, userItem := range userItemList {
		spaceItemList, err := user_kb_dao.UserKbSpaceInfoDao.List(context.Background(), userItem.UserId)
		if err != nil {
			return err
		}
		hasDefaultKb := false
		for _, spaceItem := range spaceItemList {
			if spaceItem.Default {
				hasDefaultKb = true
			}
		}
		nowTime := time.Now().UnixNano() / 1e6
		if !hasDefaultKb {
			err = user_kb_dao.UserKbSpaceInfoDao.Insert(context.Background(), &user_kb_dao.KbSpaceInfoDbItem{
				SpaceId: uuid.NewString(),
				BasicInfo: user_kb_dao.BasicKbSpaceInfoDbItem{
					SpaceName: "我的文档",
				},
				CreateTime:  nowTime,
				UpdateTime:  nowTime,
				Default:     true,
				OwnerUserId: userItem.UserId,
				KbSpaceType: uint32(user_kb_api.KB_SPACE_TYPE_KB_SPACE_PRIVATE),
				SshPubKey:   "",
				DocCount:    0,
			})
			if err != nil {
				return err
			}
			fmt.Println("create user kb space for user ", userItem.UserName)
		}
	}
	return nil
}
