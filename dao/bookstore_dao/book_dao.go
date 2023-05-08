package bookstore_dao

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/bookstore_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BookInfoDbItem struct {
	BookId      string `bson:"_id"`
	BookTitle   string `bson:"bookTitle"`
	CateId      string `bson:"cateId"`
	FileId      string `bson:"fileId"`
	CoverFileId string `bson:"coverFileId"`
	CreateTime  int64  `bson:"createTime"`
	UpdateTime  int64  `bson:"updateTime"`
}

func (item *BookInfoDbItem) ToBookInfo(cateName string) *bookstore_api.BookInfo {
	return &bookstore_api.BookInfo{
		BookId:      item.BookId,
		BookTitle:   item.BookTitle,
		CateId:      item.CateId,
		CateName:    cateName,
		FileId:      item.FileId,
		CreateTime:  item.CreateTime,
		UpdateTime:  item.UpdateTime,
		CoverFileId: item.CoverFileId,
	}
}

type _BookDao struct {
	mc *mongo.Collection
}

func newBookDao(db *mongo.Database) (*_BookDao, error) {
	mc := db.Collection(db_ns.DB_NS_BOOK_STORE + "book")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"updateTime", 1}},
		},
		{
			Keys: bson.D{{"cateId", 1}, {"updateTime", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_BookDao{mc: mc}, nil
}

func (db *_BookDao) Insert(ctx context.Context, dbItem *BookInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_BookDao) Count(ctx context.Context, listParam *bookstore_api.ListBookParam) (uint32, error) {
	query := bson.M{}
	if listParam.FilterByCateId {
		query["cateId"] = listParam.CateId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_BookDao) List(ctx context.Context, listParam *bookstore_api.ListBookParam, offset, limit int64) ([]*BookInfoDbItem, error) {
	query := bson.M{}
	if listParam.FilterByCateId {
		query["cateId"] = listParam.CateId
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*BookInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_BookDao) Exist(ctx context.Context, bookId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": bookId})
	return count > 0, err
}

func (db *_BookDao) Get(ctx context.Context, bookId string) (*BookInfoDbItem, error) {
	retItem := &BookInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": bookId}).Decode(retItem)
	return retItem, err
}

func (db *_BookDao) Remove(ctx context.Context, bookId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": bookId})
	return err
}

func (db *_BookDao) Update(ctx context.Context, bookId, bookTitle, cateId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": bookId},
		bson.M{"$set": bson.M{
			"bookTitle":  bookTitle,
			"cateId":     cateId,
			"updateTime": time.Now().UnixNano() / 1e6,
		}})
	return err
}
