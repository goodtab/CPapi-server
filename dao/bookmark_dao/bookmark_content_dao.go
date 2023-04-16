package bookmark_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BookMarkContentDbItem struct {
	BookMarkId string `bson:"_id"`
	Content    string `bson:"content"`
}

type _BookMarkContentDao struct {
	mc *mongo.Collection
}

func newBookMarkContentDao(db *mongo.Database) (*_BookMarkContentDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_BOOKMARK + "bookmark_content")

	return &_BookMarkContentDao{mc: mc}, nil
}

func (db *_BookMarkContentDao) Insert(ctx context.Context, dbItem *BookMarkContentDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_BookMarkContentDao) Get(ctx context.Context, bookMarkId string) (*BookMarkContentDbItem, error) {
	retItem := &BookMarkContentDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": bookMarkId}).Decode(retItem)
	return retItem, err
}

func (db *_BookMarkContentDao) Remove(ctx context.Context, bookMarkId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": bookMarkId})
	return err
}
