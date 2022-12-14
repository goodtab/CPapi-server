package project_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type LocalTokenDbItem struct {
	ProjectId string `bson:"_id"`
	Token     string `bson:"token"`
}

type _LocalTokenDao struct {
	mc *mongo.Collection
}

func newLocalTokenDao(db *mongo.Database) (*_LocalTokenDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT + "local_token")
	return &_LocalTokenDao{mc: mc}, nil
}

func (db *_LocalTokenDao) Set(ctx context.Context, dbItem *LocalTokenDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.ProjectId}, bson.M{"$set": dbItem},
		options.Update().SetUpsert(true))
	return err
}

func (db *_LocalTokenDao) Get(ctx context.Context, projectId string) (*LocalTokenDbItem, error) {
	retItem := &LocalTokenDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_LocalTokenDao) Remove(ctx context.Context, projectId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": projectId})
	return err
}
