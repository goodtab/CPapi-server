package project_book_shelf_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ReadLocDbItem struct {
	ReadLocId    string `bson:"_id"`
	BookId       string `bson:"bookId"`
	MemberUserId string `bson:"memberUserId"`
	ProjectId    string `bson:"projectId"`
	CfiLoc       string `bson:"cfiLoc"`
}

type _ReadLocDao struct {
	mc *mongo.Collection
}

func newReadLocDao(db *mongo.Database) (*_ReadLocDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_BOOK_SHELF + "read_loc")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"bookId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ReadLocDao{mc: mc}, nil
}

func (db *_ReadLocDao) Set(ctx context.Context, dbItem *ReadLocDbItem) error {
	dbItem.ReadLocId = db.genReadLocId(dbItem.BookId, dbItem.MemberUserId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.ReadLocId}, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_ReadLocDao) genReadLocId(bookId, memberUserId string) string {
	return fmt.Sprintf("%s:%s", bookId, memberUserId)
}

func (db *_ReadLocDao) Get(ctx context.Context, projectId, bookId, memberUserId string) (*ReadLocDbItem, error) {
	readLocId := db.genReadLocId(bookId, memberUserId)
	retItem := &ReadLocDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": readLocId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_ReadLocDao) RemoveByBook(ctx context.Context, projectId, bookId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"bookId": bookId, "projectId": projectId})
	return err
}
