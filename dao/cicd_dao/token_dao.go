package cicd_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type TokenDbItem struct {
	ProjectId string `bson:"_id"`
	Token     string `bson:"token"`
}

type _TokenDao struct {
	mc *mongo.Collection
}

func newTokenDao(db *mongo.Database) (*_TokenDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_CICD + "token")
	return &_TokenDao{mc: mc}, nil
}

func (db *_TokenDao) Insert(ctx context.Context, dbItem *TokenDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_TokenDao) Exist(ctx context.Context, projectId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": projectId})
	return count > 0, err
}

func (db *_TokenDao) Get(ctx context.Context, projectId string) (*TokenDbItem, error) {
	retItem := &TokenDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_TokenDao) Update(ctx context.Context, projectId, token string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": projectId}, bson.M{"$set": bson.M{"token": token}})
	return err
}
