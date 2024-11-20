//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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

func (db *_UserOpIndexDao) Insert(ctx context.Context, dbItem *UserOpIndexDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserOpIndexDao) Count(ctx context.Context, userId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"userId": userId})
	return uint32(count), err
}

func (db *_UserOpIndexDao) List(ctx context.Context, userId string, offset, limit int64) ([]string, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"userId": userId},
		options.Find().SetSkip(offset).SetLimit(limit).SetProjection(bson.M{"_id": 1}).SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	tmpList := []*UserOpIndexDbItem{}
	err = cursor.All(ctx, &tmpList)
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, item := range tmpList {
		retList = append(retList, item.OpId)
	}
	return retList, nil
}
