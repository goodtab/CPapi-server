package project_doc_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type _DocRecycleDao struct {
	mc *mongo.Collection
}

func newDocRecycleDao(db *mongo.Database) (*_DocRecycleDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_DOC + "doc_recycle")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_DocRecycleDao{mc: mc}, nil
}

func (db *_DocRecycleDao) Count(ctx context.Context, projectId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId})
	return uint32(count), err
}

func (db *_DocRecycleDao) List(ctx context.Context, projectId string, offset, limit int64) ([]*DocDbItem, error) {
	curosr, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*DocDbItem{}
	err = curosr.All(ctx, &retList)
	return retList, err
}

func (db *_DocRecycleDao) Insert(ctx context.Context, dbItem *DocDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_DocRecycleDao) Exist(ctx context.Context, projectId, docSpaceId, docId string) (bool, error) {
	query := bson.M{"_id": docId, "projectId": projectId}
	if docSpaceId != "" {
		query["docSpaceId"] = docSpaceId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return count > 0, err
}

func (db *_DocRecycleDao) Get(ctx context.Context, projectId, docSpaceId, docId string) (*DocDbItem, error) {
	retItem := &DocDbItem{}
	query := bson.M{"_id": docId, "projectId": projectId}
	if docSpaceId != "" {
		query["docSpaceId"] = docSpaceId
	}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}

func (db *_DocRecycleDao) Remove(ctx context.Context, projectId, docSpaceId, docId string) error {
	query := bson.M{"_id": docId, "projectId": projectId}
	if docSpaceId != "" {
		query["docSpaceId"] = docSpaceId
	}
	_, err := db.mc.DeleteOne(ctx, query)
	return err
}
