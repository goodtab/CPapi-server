package bookstore_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/bookstore_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type TocValueDbItem struct {
	Level uint32 `bson:"level"`
	Value string `bson:"value"`
}

type BookExtraInfoDBItem struct {
	BookId  string           `bson:"_id"`
	Desc    string           `bson:"desc"`
	TocList []TocValueDbItem `bson:"tocList"`
}

func (item *BookExtraInfoDBItem) ToBookExtra() *bookstore_api.BookExtraInfo {
	tocList := []*bookstore_api.TocValue{}
	for _, tocItem := range item.TocList {
		tocList = append(tocList, &bookstore_api.TocValue{
			Level: tocItem.Level,
			Value: tocItem.Value,
		})
	}
	return &bookstore_api.BookExtraInfo{
		BookId:  item.BookId,
		Desc:    item.Desc,
		TocList: tocList,
	}
}

type _BookExtraDao struct {
	mc *mongo.Collection
}

func newBookExtraDao(db *mongo.Database) (*_BookExtraDao, error) {
	mc := db.Collection(db_ns.DB_NS_BOOK_STORE + "book_extra")
	return &_BookExtraDao{mc: mc}, nil
}

func (db *_BookExtraDao) Set(ctx context.Context, dbItem *BookExtraInfoDBItem) error {
	_, err := db.mc.UpdateByID(ctx, dbItem.BookId, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_BookExtraDao) Get(ctx context.Context, bookId string) (*BookExtraInfoDBItem, error) {
	retItem := &BookExtraInfoDBItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": bookId}).Decode(retItem)
	return retItem, err
}

func (db *_BookExtraDao) Remove(ctx context.Context, bookId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": bookId})
	return err
}
