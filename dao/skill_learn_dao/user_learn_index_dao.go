//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_learn_dao

import (
	"context"
	"fmt"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserLearnIndexDbItem struct {
	IndexId   string `bson:"_id"` //自动生成
	UserId    string `bson:"userId"`
	CateId    string `bson:"cateId"`
	PointId   string `bson:"pointId"`
	TimeStamp int64  `bson:"timeStamp"`
}

type _UserLearnIndexDao struct {
	mc *mongo.Collection
}

func newUserLearnIndexDao(db *mongo.Database) (*_UserLearnIndexDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_LEARN + "user_index")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"userId", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"pointId", 1}},
		},
		{
			Keys: bson.D{{"userId", 1}, {"cateId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_UserLearnIndexDao{mc: mc}, nil
}

func (db *_UserLearnIndexDao) Insert(ctx context.Context, dbItem *UserLearnIndexDbItem) error {
	dbItem.IndexId = db.genIndexId(dbItem.UserId, dbItem.PointId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserLearnIndexDao) genIndexId(userId, pointId string) string {
	return fmt.Sprintf("%s:%s", userId, pointId)
}

func (db *_UserLearnIndexDao) Exist(ctx context.Context, userId, pointId string) (bool, error) {
	indexId := db.genIndexId(userId, pointId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": indexId})
	return count > 0, err
}

func (db *_UserLearnIndexDao) Remove(ctx context.Context, userId, pointId string) error {
	indexId := db.genIndexId(userId, pointId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": indexId})
	return err
}

func (db *_UserLearnIndexDao) RemoveByPoint(ctx context.Context, pointId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"pointId": pointId})
	return err
}

func (db *_UserLearnIndexDao) Count(ctx context.Context, userId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"userId": userId})
	return uint32(count), err
}

func (db *_UserLearnIndexDao) List(ctx context.Context, userId string, offset, limit int64) ([]*UserLearnIndexDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"userId": userId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*UserLearnIndexDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_UserLearnIndexDao) DistinctPointId(ctx context.Context, userId, cateId string) ([]string, error) {
	tmpItemList, err := db.mc.Distinct(ctx, "pointId", bson.M{"userId": userId, "cateId": cateId})
	if err != nil {
		return nil, err
	}
	retList := []string{}

	for _, tmpItem := range tmpItemList {
		retList = append(retList, tmpItem.(string))
	}
	return retList, nil
}
