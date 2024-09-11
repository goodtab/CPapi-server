//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_entry_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_entry_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type _EntryRecycleDao struct {
	mc *mongo.Collection
}

func newEntryRecycleDao(db *mongo.Database) (*_EntryRecycleDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_ENTRY + "entry_recycle")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_EntryRecycleDao{mc: mc}, nil
}

func (db *_EntryRecycleDao) Insert(ctx context.Context, dbItem *EntryInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_EntryRecycleDao) Get(ctx context.Context, entryId, projectId string) (*EntryInfoDbItem, error) {
	retItem := &EntryInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": entryId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_EntryRecycleDao) Remove(ctx context.Context, entryId, projectId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": entryId, "projectId": projectId})
	return err
}

func (db *_EntryRecycleDao) ListById(ctx context.Context, projectId string, entryIdList []string) ([]*EntryInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": entryIdList}, "projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*EntryInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_EntryRecycleDao) DistinctEntryIdByProject(ctx context.Context, projectId string, entryType project_entry_api.ENTRY_TYPE) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "_id", bson.M{"projectId": projectId, "entryType": uint32(entryType)})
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
