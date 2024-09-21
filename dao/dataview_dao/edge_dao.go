//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package dataview_dao

import (
	"context"
	"fmt"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_dataview_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type EdgeInfoDbItem struct {
	EdgeId       string `bson:"_id"` //自动生成
	ViewId       string `bson:"viewId"`
	FromNodeId   string `bson:"fromNodeId"`
	FromHandleId string `bson:"fromHandleId"`
	ToNodeId     string `bson:"toNodeId"`
	ToHandleId   string `bson:"toHandleId"`
	Label        string `bson:"label"`
}

func (item *EdgeInfoDbItem) ToEdgeInfo() *project_dataview_api.EdgeInfo {
	return &project_dataview_api.EdgeInfo{
		EdgeKey: &project_dataview_api.EdgeInfoKey{
			FromNodeId:   item.FromNodeId,
			FromHandleId: item.FromHandleId,
			ToNodeId:     item.ToNodeId,
			ToHandleId:   item.ToHandleId,
		},
		Label: item.Label,
	}
}

type _EdgeDao struct {
	mc *mongo.Collection
}

func newEdgeDao(db *mongo.Database) (*_EdgeDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_DATAVIEW + "edge")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"viewId", 1}, {"fromNodeId", 1}},
		},
		{
			Keys: bson.D{{"viewId", 1}, {"toNodeId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_EdgeDao{mc: mc}, nil
}

func (db *_EdgeDao) genEdgeId(viewId, fromNodeId, fromHandleId, toNodeId, toHandleId string) string {
	return fmt.Sprintf("%s:%s:%s:%s:%s", viewId, fromNodeId, fromHandleId, toNodeId, toHandleId)
}

func (db *_EdgeDao) Insert(ctx context.Context, dbItem *EdgeInfoDbItem) error {
	dbItem.EdgeId = db.genEdgeId(dbItem.ViewId, dbItem.FromNodeId, dbItem.FromHandleId, dbItem.ToNodeId, dbItem.ToHandleId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_EdgeDao) Exist(ctx context.Context, viewId string, edgeKey *project_dataview_api.EdgeInfoKey) (bool, error) {
	edgeId := db.genEdgeId(viewId, edgeKey.FromNodeId, edgeKey.FromHandleId, edgeKey.ToNodeId, edgeKey.ToHandleId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"viewId": viewId, "_id": edgeId})
	return count > 0, err
}

func (db *_EdgeDao) Get(ctx context.Context, viewId string, edgeKey *project_dataview_api.EdgeInfoKey) (*EdgeInfoDbItem, error) {
	edgeId := db.genEdgeId(viewId, edgeKey.FromNodeId, edgeKey.FromHandleId, edgeKey.ToNodeId, edgeKey.ToHandleId)
	retItem := &EdgeInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"viewId": viewId, "_id": edgeId}).Decode(retItem)
	return retItem, err
}

func (db *_EdgeDao) Remove(ctx context.Context, viewId string, edgeKey *project_dataview_api.EdgeInfoKey) error {
	edgeId := db.genEdgeId(viewId, edgeKey.FromNodeId, edgeKey.FromHandleId, edgeKey.ToNodeId, edgeKey.ToHandleId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"viewId": viewId, "_id": edgeId})
	return err
}

func (db *_EdgeDao) RemoveByFromNode(ctx context.Context, viewId, fromNodeId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"viewId": viewId, "fromNodeId": fromNodeId})
	return err
}

func (db *_EdgeDao) RemoveByToNode(ctx context.Context, viewId, toNodeId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"viewId": viewId, "toNodeId": toNodeId})
	return err
}

func (db *_EdgeDao) RemoveByView(ctx context.Context, viewId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"viewId": viewId})
	return err
}

func (db *_EdgeDao) List(ctx context.Context, viewId string) ([]*EdgeInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"viewId": viewId})
	if err != nil {
		return nil, err
	}
	retList := []*EdgeInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_EdgeDao) Update(ctx context.Context, viewId string, edgeKey *project_dataview_api.EdgeInfoKey, label string) error {
	edgeId := db.genEdgeId(viewId, edgeKey.FromNodeId, edgeKey.FromHandleId, edgeKey.ToNodeId, edgeKey.ToHandleId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"viewId": viewId, "_id": edgeId}, bson.M{
		"$set": bson.M{
			"label": label,
		},
	})
	return err
}
