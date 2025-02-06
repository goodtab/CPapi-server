//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_exec_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ExecResultInfoDbItem struct {
	ExecId     string `bson:"_id"`
	AgentId    string `bson:"agentId"`
	TrigerId   string `bson:"trigerId"`
	ActionId   string `bson:"actionId"`
	MsgId      string `bson:"msgId"`
	BeginTime  int64  `bson:"beginTime"`
	HasEndtime bool   `bson:"hasEndtime"`
	EndTime    int64  `bson:"endTime"`
	Success    bool   `bson:"success"`
	LogContent string `bson:"logContent"`
}

func (item *ExecResultInfoDbItem) ToExecResultInfo() *triger_action_exec_api.ExecResultInfo {
	return &triger_action_exec_api.ExecResultInfo{
		ExecId:     item.ExecId,
		AgentId:    item.AgentId,
		TrigerId:   item.TrigerId,
		ActionId:   item.ActionId,
		MsgId:      item.MsgId,
		BeginTime:  item.BeginTime,
		HasEndtime: item.HasEndtime,
		EndTime:    item.EndTime,
		Success:    item.Success,
		LogContent: item.LogContent,
	}
}

type _ExecResultDao struct {
	mc *mongo.Collection
}

func newExecResultDao(db *mongo.Database) (*_ExecResultDao, error) {
	mc := db.Collection(db_ns.DB_NS_TRIGER + "exec_result")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"trigerId", 1}, {"actionId", 1}, {"beginTime", 1}},
		},
		{
			Keys: bson.D{{"trigerId", 1}, {"msgId", 1}, {"beginTime", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_ExecResultDao{mc: mc}, nil
}

func (db *_ExecResultDao) Insert(ctx context.Context, dbItem *ExecResultInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ExecResultDao) Exist(ctx context.Context, trigerId, actionId, msgId, execId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": execId, "trigerId": trigerId, "actionId": actionId, "msgId": msgId})
	return count > 0, err
}

func (db *_ExecResultDao) Get(ctx context.Context, trigerId, actionId, msgId, execId string) (*ExecResultInfoDbItem, error) {
	retItem := &ExecResultInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": execId, "trigerId": trigerId, "actionId": actionId, "msgId": msgId}).Decode(retItem)
	return retItem, err
}

func (db *_ExecResultDao) Remove(ctx context.Context, trigerId, actionId, msgId, execId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": execId, "trigerId": trigerId, "actionId": actionId, "msgId": msgId})
	return err
}

func (db *_ExecResultDao) RemoveByTriger(ctx context.Context, trigerId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"trigerId": trigerId})
	return err
}

func (db *_ExecResultDao) RemoveByAction(ctx context.Context, trigerId, actionId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"trigerId": trigerId, "actionId": actionId})
	return err
}

func (db *_ExecResultDao) Count(ctx context.Context, trigerId string, filterType triger_action_exec_api.LIST_FILTER_TYPE, filterTargetId string) (uint32, error) {
	query := bson.M{"trigerId": trigerId}
	if filterType == triger_action_exec_api.LIST_FILTER_TYPE_LIST_FILTER_BY_ACTION {
		query["actionId"] = filterTargetId
	} else if filterType == triger_action_exec_api.LIST_FILTER_TYPE_LIST_FILTER_BY_MSG {
		query["msgId"] = filterTargetId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_ExecResultDao) List(ctx context.Context, trigerId string, filterType triger_action_exec_api.LIST_FILTER_TYPE, filterTargetId string, offset, limit int64) ([]*ExecResultInfoDbItem, error) {
	query := bson.M{"trigerId": trigerId}
	if filterType == triger_action_exec_api.LIST_FILTER_TYPE_LIST_FILTER_BY_ACTION {
		query["actionId"] = filterTargetId
	} else if filterType == triger_action_exec_api.LIST_FILTER_TYPE_LIST_FILTER_BY_MSG {
		query["msgId"] = filterTargetId
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"beginTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExecResultInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ExecResultDao) UpdateResult(ctx context.Context, trigerId, actionId, msgId, execId string, endTime int64, success bool, logContent string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": execId, "trigerId": trigerId, "actionId": actionId, "msgId": msgId},
		bson.M{"$set": bson.M{
			"hasEndtime": true,
			"endTime":    endTime,
			"success":    success,
			"logContent": logContent,
		}})
	return err
}
