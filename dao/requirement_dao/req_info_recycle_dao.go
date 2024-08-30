//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package requirement_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type _RequirementRecycleDao struct {
	mc *mongo.Collection
}

func newRequirementRecycleDao(db *mongo.Database) (*_RequirementRecycleDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_REQUIRE_MENT + "req_info_recycle")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_RequirementRecycleDao{mc: mc}, nil
}

func (db *_RequirementRecycleDao) Insert(ctx context.Context, dbItem *RequirementInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RequirementRecycleDao) Get(ctx context.Context, projectId, requirementId string) (*RequirementInfoDbItem, error) {
	retItem := &RequirementInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": requirementId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_RequirementRecycleDao) Remove(ctx context.Context, projectId, requirementId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": requirementId, "projectId": projectId})
	return err
}

func (db *_RequirementRecycleDao) ListById(ctx context.Context, projectId string, requirementIdList []string) ([]*RequirementInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": requirementIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*RequirementInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RequirementRecycleDao) DistinctRequirementIdByProject(ctx context.Context, projectId string) ([]string, error) {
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
