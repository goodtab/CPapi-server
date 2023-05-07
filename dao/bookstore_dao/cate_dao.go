package bookstore_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/bookstore_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type CateInfoDbItem struct {
	CateId    string `bson:"_id"`
	CateName  string `bson:"cateName"`
	BookCount uint32 `bson:"bookCount"`
}

func (item *CateInfoDbItem) ToCateInfo() *bookstore_api.CateInfo {
	return &bookstore_api.CateInfo{
		CateId:    item.CateId,
		CateName:  item.CateName,
		BookCount: item.BookCount,
	}
}

type _CateDao struct {
	mc *mongo.Collection
}

func newCateDao(db *mongo.Database) (*_CateDao, error) {
	mc := db.Collection(db_ns.DB_NS_BOOK_STORE + "cate")
	return &_CateDao{mc: mc}, nil
}

func (db *_CateDao) Insert(ctx context.Context, dbItem *CateInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_CateDao) List(ctx context.Context) ([]*CateInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"_id": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*CateInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_CateDao) Exist(ctx context.Context, cateId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": cateId})
	return count > 0, err
}

func (db *_CateDao) Get(ctx context.Context, cateId string) (*CateInfoDbItem, error) {
	retItem := &CateInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": cateId}).Decode(retItem)
	return retItem, err
}

func (db *_CateDao) Remove(ctx context.Context, cateId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": cateId})
	return err
}

func (db *_CateDao) UpdateName(ctx context.Context, cateId string, cateName string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId},
		bson.M{"$set": bson.M{"cateName": cateName}})
	return err
}

func (db *_CateDao) UpdateBookCount(ctx context.Context, cateId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId},
		bson.M{"$set": bson.M{"bookCount": count}})
	return err
}
