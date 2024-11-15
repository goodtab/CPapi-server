//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type NodeOpIndexDbItem struct {
	OpId      string `bson:"_id"`
	RoadmapId string `bson:"roadmapId"`
	NodeId    string `bson:"nodeId"`
	TimeStamp int64  `bson:"timeStamp"`
}

type _NodeOpIndexDao struct {
	mc *mongo.Collection
}

func newNodeOpIndexDao(db *mongo.Database) (*_NodeOpIndexDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROADMAP + "node_op_index")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"roadmapId", 1}, {"nodeId", 1}, {"timeStamp", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_NodeOpIndexDao{mc: mc}, nil
}
