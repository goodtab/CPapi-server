//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package org_eval_dao

import (
	"context"
	"fmt"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type VoteScoreDbItem struct {
	VoteId       string `bson:"_id"`
	OrgId        string `bson:"orgId"`
	EvaluateId   string `bson:"evaluateId"`
	VoteUserId   string `bson:"voteUserId"`
	MemberUserId string `bson:"memberUserId"`
	TargetId     string `bson:"targetId"`
	Score        uint32 `bson:"score"`
}

type _VoteScoreDao struct {
	mc *mongo.Collection
}

func newVoteScoreDao(db *mongo.Database) (*_VoteScoreDao, error) {
	mc := db.Collection(db_ns.DB_NS_ORG_EVAL + "vote")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"orgId", 1}, {"evaluateId", 1}, {"voteUserId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_VoteScoreDao{mc: mc}, nil
}

func (db *_VoteScoreDao) GenVoteId(evaluateId, voteUserId, memberUserId, targetId string) string {
	return fmt.Sprintf("%s:%s:%s:%s", evaluateId, voteUserId, memberUserId, targetId)
}

func (db *_VoteScoreDao) Insert(ctx context.Context, dbItem *VoteScoreDbItem) error {
	dbItem.VoteId = db.GenVoteId(dbItem.EvaluateId, dbItem.VoteUserId, dbItem.MemberUserId, dbItem.TargetId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_VoteScoreDao) RemoveByVoteUser(ctx context.Context, orgId, evaluateId, voteUserId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"orgId": orgId, "evaluateId": evaluateId, "voteUserId": voteUserId})
	return err
}

func (db *_VoteScoreDao) RemoveByEvaluate(ctx context.Context, orgId, evaluateId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"orgId": orgId, "evaluateId": evaluateId})
	return err
}

func (db *_VoteScoreDao) RemoveByOrg(ctx context.Context, orgId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"orgId": orgId})
	return err
}

func (db *_VoteScoreDao) ListByVoteUser(ctx context.Context, orgId, evaluateId, voteUserId string) ([]*VoteScoreDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"orgId": orgId, "evaluateId": evaluateId, "voteUserId": voteUserId})
	if err != nil {
		return nil, err
	}

	retList := []*VoteScoreDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_VoteScoreDao) ListByEvaluate(ctx context.Context, orgId, evaluateId string) ([]*VoteScoreDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"orgId": orgId, "evaluateId": evaluateId})
	if err != nil {
		return nil, err
	}

	retList := []*VoteScoreDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_VoteScoreDao) DistinctVoteUserId(ctx context.Context, orgId, evaluateId string) ([]string, error) {
	itemList, err := db.mc.Distinct(ctx, "voteUserId", bson.M{"orgId": orgId, "evaluateId": evaluateId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, item := range itemList {
		retList = append(retList, item.(string))
	}
	return retList, nil
}

func (db *_VoteScoreDao) DistinceVoteId(ctx context.Context, orgId string, evaluateIdList []string) ([]string, error) {
	itemList, err := db.mc.Distinct(ctx, "_id", bson.M{"orgId": orgId, "evaluateId": bson.M{"$in": evaluateIdList}})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, item := range itemList {
		retList = append(retList, item.(string))
	}
	return retList, nil
}
