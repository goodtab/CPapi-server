//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package issue_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type _IssueRecycleDao struct {
	mc *mongo.Collection
}

func newIssueRecycleDao(db *mongo.Database) (*_IssueRecycleDao, error) {
	mc := db.Collection(db_ns.DB_NS_ISSUE + "info_recycle")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_IssueRecycleDao{mc: mc}, nil
}

func (db *_IssueRecycleDao) Insert(ctx context.Context, dbItem *IssueInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_IssueRecycleDao) Get(ctx context.Context, projectId, issueId string) (*IssueInfoDbItem, error) {
	retItem := &IssueInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": issueId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_IssueRecycleDao) Remove(ctx context.Context, projectId, issueId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": issueId, "projectId": projectId})
	return err
}

func (db *_IssueRecycleDao) ListById(ctx context.Context, projectId string, issueIdList []string) ([]*IssueInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": issueIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*IssueInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_IssueRecycleDao) DistinctIssueIdByProject(ctx context.Context, projectId string) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "_id", bson.M{"projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpValue := range tmpList {
		if tmpValue.(string) != "" {
			retList = append(retList, tmpValue.(string))
		}
	}
	return retList, nil
}
