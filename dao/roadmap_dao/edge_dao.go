//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type EdgeKeyDbItem struct {
	FromNodeId   string `bson:"fromNodeId"`
	FromHandleId string `bson:"fromHandleId"`
	ToNodeId     string `bson:"toNodeId"`
	ToHandleId   string `bson:"toHandleId"`
}

type BasicEdgeInfoDbItem struct {
	EdgeType      uint32 `bson:"edgeType"`
	EdgeColor     string `bson:"edgeColor"`
	HasBeginArrow bool   `bson:"hasBeginArrow"`
	HasEndArrow   bool   `bson:"hasEndArrow"`
}

type EdgeInfoDbItem struct {
	ItemId    string              `bson:"_id"` //自动生成
	RoadmapId string              `bson:"roadmapId"`
	EdgeKey   EdgeKeyDbItem       `bson:"edgeKey"`
	BasicInfo BasicEdgeInfoDbItem `bson:"basicInfo"`
}

func (item *EdgeInfoDbItem) ToEdgeInfo() *roadmap_api.EdgeInfo {
	return &roadmap_api.EdgeInfo{
		EdgeKey: &roadmap_api.EdgeKey{
			FromNodeId:   item.EdgeKey.FromNodeId,
			FromHandleId: item.EdgeKey.FromHandleId,
			ToNodeId:     item.EdgeKey.ToNodeId,
			ToHandleId:   item.EdgeKey.ToHandleId,
			RoadmapId:    item.RoadmapId,
		},
		BasicInfo: &roadmap_api.BasicEdgeInfo{
			EdgeType:      roadmap_api.EDGE_TYPE(item.BasicInfo.EdgeType),
			EdgeColor:     item.BasicInfo.EdgeColor,
			HasBeginArrow: item.BasicInfo.HasBeginArrow,
			HasEndArrow:   item.BasicInfo.HasEndArrow,
		},
	}
}

type _EdgeDao struct {
	mc *mongo.Collection
}

func newEdgeDao(db *mongo.Database) (*_EdgeDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROADMAP + "edge")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"roadmapId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_EdgeDao{mc: mc}, nil
}
