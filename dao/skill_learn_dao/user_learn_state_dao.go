//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_learn_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_learn_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserLearnStateDbItem struct {
	UserId          string `bson:"_id"`
	LearnPointCount uint32 `bson:"learnPointCount"`
	LastLearnTime   int64  `bson:"lastLearnTime"`
}

func (item *UserLearnStateDbItem) ToMyLearnStateInfo() *skill_learn_api.MyLearnStateInfo {
	return &skill_learn_api.MyLearnStateInfo{
		LearnPointCount: item.LearnPointCount,
		LastLearnTime:   item.LastLearnTime,
	}
}

type _UserLearnStateDao struct {
	mc *mongo.Collection
}

func newUserLearnStateDao(db *mongo.Database) (*_UserLearnStateDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_LEARN + "user_state")
	return &_UserLearnStateDao{mc: mc}, nil
}

func (db *_UserLearnStateDao) Insert(ctx context.Context, dbItem *UserLearnStateDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserLearnStateDao) Exist(ctx context.Context, userId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": userId})
	return count > 0, err
}

func (db *_UserLearnStateDao) Get(ctx context.Context, userId string) (*UserLearnStateDbItem, error) {
	retItem := &UserLearnStateDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": userId}).Decode(retItem)
	return retItem, err
}

func (db *_UserLearnStateDao) Update(ctx context.Context, userId string, learnPointCount uint32, lastLearnTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": userId},
		bson.M{"$set": bson.M{
			"learnPointCount": learnPointCount,
			"lastLearnTime":   lastLearnTime,
		}})
	return err
}
