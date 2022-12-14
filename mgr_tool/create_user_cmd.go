package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

var createUserCmd = &cobra.Command{
	Use: "createUser",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 2 {
			return fmt.Errorf("need params:[username] [passwd]")
		}
		return nil
	},
	RunE: createUser,
}

func createUser(cmd *cobra.Command, args []string) error {
	err := initDao()
	if err != nil {
		return err
	}

	userId := uuid.NewString()
	userName := args[0]
	passwd := args[1]
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return err
	}
	defer dao.EndSession(dbSess)
	_, err = dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := user_dao.UserInfoDao.Insert(sessCtx, &user_dao.UserInfoDbItem{
			UserId:   userId,
			UserName: userName,
			BasicInfo: user_dao.BasicUserInfoDbItem{
				DisplayName: userName,
			},
			CreateTime: nowTime,
			UpdateTime: nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = user_dao.UserPasswdDao.Set(sessCtx, userId, passwd)
		if err != nil {
			return nil, err
		}
		return nil, nil
	})
	return err
}
