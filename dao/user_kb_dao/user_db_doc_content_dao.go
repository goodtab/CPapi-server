package user_kb_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type DocContentInfoDbItem struct {
	DocId   string `bson:"_id"`
	Content string `bson:"content"`
}

type _DocContentInfoDao struct {
	mc *mongo.Collection
}

func newDocContentInfoDao(db *mongo.Database) (*_DocContentInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_USER_KB + "doc")
	return &_DocContentInfoDao{mc: mc}, nil
}

func (db *_DocContentInfoDao) Insert(ctx context.Context, dbItem *DocContentInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_DocContentInfoDao) UpdateContent(ctx context.Context, docId, content string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": docId},
		bson.M{"$set": bson.M{"content": content}})
	return err
}

func (db *_DocContentInfoDao) Get(ctx context.Context, docId string) (*DocContentInfoDbItem, error) {
	retItem := &DocContentInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": docId}).Decode(retItem)
	return retItem, err
}

func (db *_DocContentInfoDao) Remove(ctx context.Context, docId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": docId})
	return err
}
