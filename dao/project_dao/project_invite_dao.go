//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_member_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProjectInviteDbItem struct {
	InviteCode   string `bson:"_id"`
	ProjectId    string `bson:"projectId"`
	CreateUserId string `bson:"createUserId"`
	CreateTime   int64  `bson:"createTime"`
	ExpireTime   int64  `bson:"expireTime"`
}

func (item *ProjectInviteDbItem) ToInviteInfo() *project_member_api.InviteInfo {
	return &project_member_api.InviteInfo{
		InviteCode:   item.InviteCode,
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		ExpireTime:   item.ExpireTime,
	}
}

type _ProjectInviteDao struct {
	mc *mongo.Collection
}

func newProjectInviteDao(db *mongo.Database) (*_ProjectInviteDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT + "invite")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ProjectInviteDao{mc: mc}, nil
}

func (db *_ProjectInviteDao) Insert(ctx context.Context, dbItem *ProjectInviteDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ProjectInviteDao) Get(ctx context.Context, inviteCode string) (*ProjectInviteDbItem, error) {
	retItem := &ProjectInviteDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": inviteCode}).Decode(retItem)
	return retItem, err
}

func (db *_ProjectInviteDao) Exist(ctx context.Context, projectId, inviteCode string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": inviteCode})
	return count > 0, err
}

func (db *_ProjectInviteDao) RemoveExpire(ctx context.Context, projectId string, nowTime int64) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "expireTime": bson.M{"$lt": nowTime}})
	return err
}

func (db *_ProjectInviteDao) Remove(ctx context.Context, projectId, inviteCode string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": inviteCode, "projectId": projectId})
	return err
}

func (db *_ProjectInviteDao) Count(ctx context.Context, projectId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId})
	return uint32(count), err
}

func (db *_ProjectInviteDao) List(ctx context.Context, projectId string, offset, limit int64) ([]*ProjectInviteDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ProjectInviteDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
