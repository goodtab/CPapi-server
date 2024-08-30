//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ShareInfoDbItem struct {
	ShareId     string `bson:"_id"`
	ProjectId   string `bson:"projectId"`
	TargetType  uint32 `bson:"targetType"`
	TargetId    string `bson:"targetId"`
	ExpireTime  int64  `bson:"expireTime"`
	ShareSecret string `bson:"shareSecret"`
	ShareUserId string `bson:"shareUserId"`
	ShareTime   int64  `bson:"shareTime"`
}

func (item *ShareInfoDbItem) ToShareInfo() *project_share_api.ShareInfo {
	return &project_share_api.ShareInfo{
		ShareId:     item.ShareId,
		ProjectId:   item.ProjectId,
		TargetType:  project_share_api.SHARE_TARGET_TYPE(item.TargetType),
		TargetId:    item.TargetId,
		ExpireTime:  item.ExpireTime,
		ShareSecret: item.ShareSecret,
		ShareUserId: item.ShareUserId,
		ShareTime:   item.ShareTime,
	}
}

type _ShareDao struct {
	mc *mongo.Collection
}

func newShareDao(db *mongo.Database) (*_ShareDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT + "share")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"shareTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ShareDao{mc: mc}, nil
}

func (db *_ShareDao) Insert(ctx context.Context, dbItem *ShareInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ShareDao) Exist(ctx context.Context, projectId, shareId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": shareId, "projectId": projectId})
	return count > 0, err
}

func (db *_ShareDao) Get(ctx context.Context, projectId, shareId string) (*ShareInfoDbItem, error) {
	retItem := &ShareInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": shareId, "projectId": projectId}).Decode(&retItem)
	if err != nil {
		return nil, err
	}
	return retItem, nil
}

func (db *_ShareDao) GetBySecret(ctx context.Context, shareId, shareSecret string) (*ShareInfoDbItem, error) {
	retItem := &ShareInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": shareId, "shareSecret": shareSecret}).Decode(&retItem)
	if err != nil {
		return nil, err
	}
	return retItem, nil
}

func (db *_ShareDao) Remove(ctx context.Context, projectId, shareId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": shareId, "projectId": projectId})
	return err
}

func (db *_ShareDao) RemoveByTarget(ctx context.Context, projectId, targetId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "targetId": targetId})
	return err
}

func (db *_ShareDao) RemoveByProject(ctx context.Context, projectId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId})
	return err
}

func (db *_ShareDao) Count(ctx context.Context, projectId string, filterByTargetType bool, targetType uint32, filterByTargetId bool, targetId string) (uint32, error) {
	query := bson.M{"projectId": projectId}
	if filterByTargetType {
		query["targetType"] = targetType
	}
	if filterByTargetId {
		query["targetId"] = targetId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_ShareDao) List(ctx context.Context, projectId string, filterByTargetType bool, targetType uint32, filterByTargetId bool, targetId string, offset, limit int64) ([]*ShareInfoDbItem, error) {
	query := bson.M{"projectId": projectId}
	if filterByTargetType {
		query["targetType"] = targetType
	}
	if filterByTargetId {
		query["targetId"] = targetId
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"shareTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ShareInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
