//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_triger_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AgentSecretDbItem struct {
	ProjectId string `bson:"_id"`
	Secret    string `bson:"secret"`
}

type _AgentSecretDao struct {
	mc *mongo.Collection
}

func newAgentSecretDao(db *mongo.Database) (*_AgentSecretDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_TRIGER + "agent_secret")
	return &_AgentSecretDao{mc: mc}, nil
}

func (db *_AgentSecretDao) Insert(ctx context.Context, dbItem *AgentSecretDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AgentSecretDao) Exist(ctx context.Context, projectId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": projectId})
	return count > 0, err
}

func (db *_AgentSecretDao) Get(ctx context.Context, projectId string) (*AgentSecretDbItem, error) {
	retItem := &AgentSecretDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_AgentSecretDao) Update(ctx context.Context, dbItem *AgentSecretDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.ProjectId}, bson.M{"$set": dbItem})
	return err
}
