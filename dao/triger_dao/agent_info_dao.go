//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_exec_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type ExecAgentInfoDbItem struct {
	AgentId      string   `bson:"_id"`
	ProjectId    string   `bson:"projectId"`
	LabelList    []string `bson:"labelList"`
	Hostname     string   `bson:"hostname"`
	LastExecTime int64    `bson:"lastExecTime"`
	LastWaitTime int64    `bson:"lastWaitTime"`
}

func (item *ExecAgentInfoDbItem) ToExecAgentInfo() *triger_action_exec_api.ExecAgentInfo {
	return &triger_action_exec_api.ExecAgentInfo{
		AgentId:      item.AgentId,
		LabelList:    item.LabelList,
		Hostname:     item.Hostname,
		LastExecTime: item.LastExecTime,
		LastWaitTime: item.LastWaitTime,
	}
}

type _AgentInfoDao struct {
	mc *mongo.Collection
}

func newAgentInfoDao(db *mongo.Database) (*_AgentInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_TRIGER + "agent_info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_AgentInfoDao{mc: mc}, nil
}

func (db *_AgentInfoDao) Insert(ctx context.Context, dbItem *ExecAgentInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AgentInfoDao) Exist(ctx context.Context, projectId, agentId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": agentId})
	return count > 0, err
}

func (db *_AgentInfoDao) Get(ctx context.Context, projectId, agentId string) (*ExecAgentInfoDbItem, error) {
	retItem := &ExecAgentInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"projectId": projectId, "_id": agentId}).Decode(retItem)
	return retItem, err
}

func (db *_AgentInfoDao) UpdateBasic(ctx context.Context, projectId, agentId string, labelList []string, hostname string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": agentId},
		bson.M{"$set": bson.M{
			"labelList": labelList,
			"hostname":  hostname,
		}})
	return err
}

func (db *_AgentInfoDao) List(ctx context.Context, projectId string) ([]*ExecAgentInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*ExecAgentInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
