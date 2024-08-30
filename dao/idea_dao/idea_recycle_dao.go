//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package idea_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type _IdeaRecycleDao struct {
	mc *mongo.Collection
}

func newIdeaRecycleDao(db *mongo.Database) (*_IdeaRecycleDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_IDEA + "idea_recycle")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_IdeaRecycleDao{mc: mc}, nil
}

func (db *_IdeaRecycleDao) Insert(ctx context.Context, dbItem *IdeaDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_IdeaRecycleDao) Get(ctx context.Context, projectId, ideaId string) (*IdeaDbItem, error) {
	retItem := &IdeaDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": ideaId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_IdeaRecycleDao) Remove(ctx context.Context, projectId, ideaId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": ideaId, "projectId": projectId})
	return err
}

func (db *_IdeaRecycleDao) ListById(ctx context.Context, projectId string, ideaIdList []string) ([]*IdeaDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": ideaIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*IdeaDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_IdeaRecycleDao) DistinctIdeaIdByProject(ctx context.Context, projectId string) ([]string, error) {
	itemList, err := db.mc.Distinct(ctx, "_id", bson.M{"projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, item := range itemList {
		retList = append(retList, item.(string))
	}
	return retList, nil
}
