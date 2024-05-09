//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package appstore_dao

import (
	"context"
	"fmt"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type CommentCounterDbItem struct {
	CounterId string `bson:"_id"`
	UserId    string `bson:"userId"`
	Day       string `bson:"day"`
	Count     uint32 `bson:"count"`
}

type _CommentCounterDao struct {
	mc *mongo.Collection
}

func newCommentCounterDao(db *mongo.Database) (*_CommentCounterDao, error) {
	mc := db.Collection(db_ns.DB_NS_APP_STORE + "counter")
	return &_CommentCounterDao{mc: mc}, nil
}

func (db *_CommentCounterDao) Insert(ctx context.Context, dbItem *CommentCounterDbItem) error {
	dbItem.CounterId = db.genCounterId(dbItem.UserId, dbItem.Day)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_CommentCounterDao) genCounterId(userId, day string) string {
	return fmt.Sprintf("%s:%s", userId, day)
}

func (db *_CommentCounterDao) Exist(ctx context.Context, userId, day string) (bool, error) {
	counterId := db.genCounterId(userId, day)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": counterId})
	return count > 0, err
}

func (db *_CommentCounterDao) Get(ctx context.Context, userId, day string) (*CommentCounterDbItem, error) {
	retItem := &CommentCounterDbItem{}
	counterId := db.genCounterId(userId, day)
	err := db.mc.FindOne(ctx, bson.M{"_id": counterId}).Decode(retItem)
	return retItem, err
}

func (db *_CommentCounterDao) IncCount(ctx context.Context, userId, day string) error {
	counterId := db.genCounterId(userId, day)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": counterId}, bson.M{"$inc": bson.M{"count": 1}})
	return err
}
