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

type LearnSummaryItemDbItem struct {
	CateId          string `bson:"cateId"`
	LearnPointCount uint32 `bson:"learnPointCount"`
}

type LearnSummaryInfoDbItem struct {
	UserId   string                   `bson:"_id"`
	Dirty    bool                     `bson:"dirty"`
	ItemList []LearnSummaryItemDbItem `bson:"itemList"`
}

func (summaryItem *LearnSummaryInfoDbItem) ToLearnSummaryInfo() *skill_learn_api.LearnSummaryInfo {
	itemList := []*skill_learn_api.LearnSummaryItem{}
	for _, item := range summaryItem.ItemList {
		itemList = append(itemList, &skill_learn_api.LearnSummaryItem{
			CateId:          item.CateId,
			LearnPointCount: item.LearnPointCount,
		})
	}
	return &skill_learn_api.LearnSummaryInfo{
		UserId:   summaryItem.UserId,
		ItemList: itemList,
	}
}

type _LearnSummaryDao struct {
	mc *mongo.Collection
}

func newLearnSummaryDao(db *mongo.Database) (*_LearnSummaryDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_LEARN + "user_summary")
	return &_LearnSummaryDao{mc: mc}, nil
}

func (db *_LearnSummaryDao) Insert(ctx context.Context, dbItem *LearnSummaryInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_LearnSummaryDao) Exist(ctx context.Context, userId string, filterByDiryty, dirty bool) (bool, error) {
	query := bson.M{"_id": userId}
	if filterByDiryty {
		query["dirty"] = dirty
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return count > 0, err
}

func (db *_LearnSummaryDao) Get(ctx context.Context, userId string) (*LearnSummaryInfoDbItem, error) {
	retItem := &LearnSummaryInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": userId}).Decode(retItem)
	return retItem, err
}

func (db *_LearnSummaryDao) Remove(ctx context.Context, userId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": userId})
	return err
}

func (db *_LearnSummaryDao) SetDirty(ctx context.Context, userId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": userId}, bson.M{"$set": bson.M{"dirty": true}})
	return err
}

func (db *_LearnSummaryDao) UpdateItemList(ctx context.Context, userId string, itemList []LearnSummaryItemDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": userId}, bson.M{"$set": bson.M{"dirty": false, "itemList": itemList}})
	return err
}
