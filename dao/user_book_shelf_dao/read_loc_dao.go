package user_book_shelf_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ReadLocDbItem struct {
	ReadLocId string `bson:"_id"`
	BookId    string `bson:"bookId"`
	UserId    string `bson:"userId"`
	CfiLoc    string `bson:"cfiLoc"`
}

type _ReadLocDao struct {
	mc *mongo.Collection
}

func newReadLocDao(db *mongo.Database) (*_ReadLocDao, error) {
	mc := db.Collection(db_ns.DB_NS_USER_BOOK_SHELF + "read_loc")
	return &_ReadLocDao{mc: mc}, nil
}

func (db *_ReadLocDao) Set(ctx context.Context, dbItem *ReadLocDbItem) error {
	dbItem.ReadLocId = db.genReadLocId(dbItem.BookId, dbItem.UserId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.ReadLocId}, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_ReadLocDao) genReadLocId(bookId, userId string) string {
	return fmt.Sprintf("%s:%s", bookId, userId)
}

func (db *_ReadLocDao) Get(ctx context.Context, bookId, userId string) (*ReadLocDbItem, error) {
	readLocId := db.genReadLocId(bookId, userId)
	retItem := &ReadLocDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": readLocId, "userId": userId}).Decode(retItem)
	return retItem, err
}

func (db *_ReadLocDao) Remove(ctx context.Context, bookId, userId string) error {
	readLocId := db.genReadLocId(bookId, userId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": readLocId, "userId": userId})
	return err
}
