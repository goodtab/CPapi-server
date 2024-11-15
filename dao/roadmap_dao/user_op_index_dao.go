//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserOpIndexDbItem struct {
	OpId      string `bson:"_id"`
	UserId    string `bson:"userId"`
	TimeStamp int64  `bson:"timeStamp"`
}

type _UserOpIndexDao struct {
	mc *mongo.Collection
}

func newUserOpIndexDao(db *mongo.Database) (*_UserOpIndexDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROADMAP + "user_op_index")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"userId", 1}, {"timeStamp", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_UserOpIndexDao{mc: mc}, nil
}
