package group_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type PostContentDbItem struct {
	PostId  string `bson:"_id"`
	Content string `bson:"content"`
}

type _PostContentDao struct {
	mc *mongo.Collection
}

func newPostContentDao(db *mongo.Database) (*_PostContentDao, error) {
	mc := db.Collection(db_ns.DB_NS_GROUP + "post_content")
	return &_PostContentDao{mc: mc}, nil
}

func (db *_PostContentDao) Insert(ctx context.Context, dbItem *PostContentDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_PostContentDao) Exist(ctx context.Context, postId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": postId})
	return count > 0, err
}

func (db *_PostContentDao) Get(ctx context.Context, postId string) (*PostContentDbItem, error) {
	retItem := &PostContentDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": postId}).Decode(retItem)
	return retItem, err
}

func (db *_PostContentDao) Remove(ctx context.Context, postId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": postId})
	return err
}

func (db *_PostContentDao) Update(ctx context.Context, postId, content string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": postId}, bson.M{"$set": bson.M{"content": content}})
	return err
}
