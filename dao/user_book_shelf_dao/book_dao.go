package user_book_shelf_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/user_book_shelf_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BookInfoDbItem struct {
	BookId       string `bson:"_id"`
	UserId       string `bson:"userId"`
	BookTitle    string `bson:"bookTitle"`
	FileLocId    string `bson:"fileLocId"`
	CoverFileId  string `bson:"coverFileId"`
	CreateTime   int64  `bson:"createTime"`
	LastReadTime int64  `bson:"lastReadTime"`
	InStore      bool   `bson:"inStore"`
}

func (item *BookInfoDbItem) ToBookInfo() *user_book_shelf_api.BookInfo {
	return &user_book_shelf_api.BookInfo{
		BookId:       item.BookId,
		BookTitle:    item.BookTitle,
		FileLocId:    item.FileLocId,
		CreateTime:   item.CreateTime,
		LastReadTime: item.LastReadTime,
		InStore:      item.InStore,
		CoverFileId:  item.CoverFileId,
	}
}

type _BookDao struct {
	mc *mongo.Collection
}

func newBookDao(db *mongo.Database) (*_BookDao, error) {
	mc := db.Collection(db_ns.DB_NS_USER_BOOK_SHELF + "book")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"userId", 1}, {"lastReadTime", 1}},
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

func (db *_BookDao) Exist(ctx context.Context, userId, bookId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": bookId, "userId": userId})
	return count > 0, err
}

func (db *_BookDao) Get(ctx context.Context, userId, bookId string) (*BookInfoDbItem, error) {
	retItem := &BookInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": bookId, "userId": userId}).Decode(retItem)
	return retItem, err
}

func (db *_BookDao) Update(ctx context.Context, bookId, userId, bookTitle string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": bookId, "userId": userId},
		bson.M{"$set": bson.M{
			"bookTitle": bookTitle,
		}})
	return err
}

func (db *_BookDao) Count(ctx context.Context, userId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"userId": userId})
	return uint32(count), err
}

func (db *_BookDao) List(ctx context.Context, userId string, offset, limit int64) ([]*BookInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"userId": userId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"lastReadTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*BookInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_BookDao) Remove(ctx context.Context, userId, bookId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": bookId, "userId": userId})
	return err
}

func (db *_BookDao) QueryByStoreFileId(ctx context.Context, userId, fileIdInStore string) ([]string, error) {
	idList, err := db.mc.Distinct(ctx, "_id", bson.M{"userId": userId, "inStore": true, "fileLocId": fileIdInStore})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, id := range idList {
		retList = append(retList, id.(string))
	}
	return retList, nil
}
