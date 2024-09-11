//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package api_coll_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/api_collection_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type GrpcExtraInfoDbItem struct {
	ApiCollId   string `bson:"_id"`
	ProtoFileId string `bson:"protoFileId"`
	Secure      bool   `bson:"secure"`
}

func (item *GrpcExtraInfoDbItem) ToGrpcExtraInfo() *api_collection_api.GrpcExtraInfo {
	return &api_collection_api.GrpcExtraInfo{
		ApiCollId:   item.ApiCollId,
		ProtoFileId: item.ProtoFileId,
		Secure:      item.Secure,
	}
}

type _GrpcExtraDao struct {
	mc *mongo.Collection
}

func newGrpcExtraDao(db *mongo.Database) (*_GrpcExtraDao, error) {
	mc := db.Collection(db_ns.DB_NS_API_COLLECTION + "grpc")
	return &_GrpcExtraDao{mc: mc}, nil
}

func (db *_GrpcExtraDao) Insert(ctx context.Context, dbItem *GrpcExtraInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_GrpcExtraDao) Update(ctx context.Context, apiCollId, protoFileId string, secure bool) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": apiCollId}, bson.M{"$set": bson.M{"protoFileId": protoFileId, "secure": secure}})
	return err
}

func (db *_GrpcExtraDao) Exist(ctx context.Context, apiCollId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": apiCollId})
	return count > 0, err
}

func (db *_GrpcExtraDao) Get(ctx context.Context, apiCollId string) (*GrpcExtraInfoDbItem, error) {
	retItem := &GrpcExtraInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": apiCollId}).Decode(retItem)
	return retItem, err
}

func (db *_GrpcExtraDao) Remove(ctx context.Context, apiCollId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": apiCollId})
	return err
}
