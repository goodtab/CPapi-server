package project_book_shelf_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_book_shelf_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type MarkInfoDbItem struct {
	MarkId      string `bson:"_id"`
	BookId      string `bson:"bookId"`
	ProjectId   string `bson:"projectId"`
	MarkUserId  string `bson:"markUserId"`
	MarkContent string `bson:"markContent"`
	CfiRange    string `bson:"cfiRange"`
	TimeStamp   int64  `bson:"timeStamp"`
}

func (item *MarkInfoDbItem) ToMarkInfo() *project_book_shelf_api.MarkInfo {
	return &project_book_shelf_api.MarkInfo{
		MarkId:      item.MarkId,
		BookId:      item.BookId,
		ProjectId:   item.ProjectId,
		MarkUserId:  item.MarkUserId,
		MarkContent: item.MarkContent,
		CfiRange:    item.CfiRange,
		TimeStamp:   item.TimeStamp,
	}
}

type _MarkDao struct {
	mc *mongo.Collection
}

func newMarkDao(db *mongo.Database) (*_MarkDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_BOOK_SHELF + "mark")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"bookId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_MarkDao{mc: mc}, nil
}

func (db *_MarkDao) Insert(ctx context.Context, dbItem *MarkInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_MarkDao) Exist(ctx context.Context, projectId, bookId, markId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": markId, "bookId": bookId, "projectId": projectId})
	return count > 0, err
}

func (db *_MarkDao) Get(ctx context.Context, projectId, bookId, markId string) (*MarkInfoDbItem, error) {
	retItem := &MarkInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": markId, "bookId": bookId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_MarkDao) Remove(ctx context.Context, projectId, bookId, markId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": markId, "bookId": bookId, "projectId": projectId})
	return err
}

func (db *_MarkDao) ListByBook(ctx context.Context, projectId, bookId string) ([]*MarkInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"bookId": bookId, "projectId": projectId}, options.Find().SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*MarkInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MarkDao) RemoveByBook(ctx context.Context, projectId, bookId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"bookId": bookId, "projectId": projectId})
	return err
}
