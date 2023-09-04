package rss_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/rss_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type FeedCateDbItem struct {
	CateId     string `bson:"_id"`
	CateName   string `bson:"cateName"`
	FeedCount  uint32 `bson:"feedCount"`
	OrderIndex uint32 `bson:"orderIndex"`
}

func (item *FeedCateDbItem) ToFeedCate() *rss_api.FeedCate {
	return &rss_api.FeedCate{
		CateId:     item.CateId,
		CateName:   item.CateName,
		FeedCount:  item.FeedCount,
		OrderIndex: item.OrderIndex,
	}
}

type _FeedCateDao struct {
	mc *mongo.Collection
}

func newFeedCateDao(db *mongo.Database) (*_FeedCateDao, error) {
	mc := db.Collection(db_ns.DB_NS_RSS + "feed_cate")
	return &_FeedCateDao{mc: mc}, nil
}

func (db *_FeedCateDao) Insert(ctx context.Context, dbItem *FeedCateDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_FeedCateDao) Exist(ctx context.Context, cateId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": cateId})
	return count > 0, err
}

func (db *_FeedCateDao) Update(ctx context.Context, cateId, cateName string, orderIndex uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId}, bson.M{"$set": bson.M{"cateName": cateName, "orderIndex": orderIndex}})
	return err
}

func (db *_FeedCateDao) UpdateFeedCount(ctx context.Context, cateId string, feedCount uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId}, bson.M{"$set": bson.M{"feedCount": feedCount}})
	return err
}

func (db *_FeedCateDao) List(ctx context.Context) ([]*FeedCateDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"orderIndex": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*FeedCateDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
