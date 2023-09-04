package rss_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type FeedWatchDbItem struct {
	FeedWatchId string `bson:"_id"`
	UserId      string `bson:"userId"`
	FeedId      string `bson:"feedId"`
}

type _FeedWatchDao struct {
	mc *mongo.Collection
}

func newFeedWatchDao(db *mongo.Database) (*_FeedWatchDao, error) {
	mc := db.Collection(db_ns.DB_NS_RSS + "feed_watch")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"userId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_FeedWatchDao{mc: mc}, nil
}

func (db *_FeedWatchDao) Insert(ctx context.Context, dbItem *FeedWatchDbItem) error {
	dbItem.FeedWatchId = db.genFeedWatchId(dbItem.UserId, dbItem.FeedId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_FeedWatchDao) genFeedWatchId(userId, feedId string) string {
	return fmt.Sprintf("%s:%s", userId, feedId)
}

func (db *_FeedWatchDao) Exist(ctx context.Context, userId, feedId string) (bool, error) {
	feedWatchId := db.genFeedWatchId(userId, feedId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": feedWatchId})
	return count > 0, err
}

func (db *_FeedWatchDao) Remove(ctx context.Context, userId, feedId string) (bool, error) {
	feedWatchId := db.genFeedWatchId(userId, feedId)
	result, err := db.mc.DeleteOne(ctx, bson.M{"_id": feedWatchId})
	if err != nil {
		return false, err
	}
	return result.DeletedCount > 0, nil
}

func (db *_FeedWatchDao) DistinctFeedId(ctx context.Context, userId string) ([]string, error) {
	itemList, err := db.mc.Distinct(ctx, "feedId", bson.M{"userId": userId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, item := range itemList {
		retList = append(retList, item.(string))
	}
	return retList, nil
}
