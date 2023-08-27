package rss_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/rss_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type FeedEntryDbItem struct {
	EntryUrl  string `bson:"_id"`
	FeedId    string `bson:"feedId"`
	FeedName  string `bson:"feedName"`
	Title     string `bson:"title"`
	ImgFileId string `bson:"imgFileId"`
	Summary   string `bson:"summary"`
	TimeStamp int64  `bson:"timeStamp"`
}

func (item *FeedEntryDbItem) ToFeedEntry() *rss_api.FeedEntry {
	return &rss_api.FeedEntry{
		EntryUrl:  item.EntryUrl,
		FeedId:    item.FeedId,
		FeedName:  item.FeedName,
		Title:     item.Title,
		ImgFileId: item.ImgFileId,
		Summary:   item.Summary,
		TimeStamp: item.TimeStamp,
	}
}

type _FeedEntryDao struct {
	mc *mongo.Collection
}

func newFeedEntryDao(db *mongo.Database) (*_FeedEntryDao, error) {
	mc := db.Collection(db_ns.DB_NS_RSS + "feed_entry")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"feedId", 1}, {"timeStamp", -1}},
	})
	if err != nil {
		return nil, err
	}
	return &_FeedEntryDao{mc: mc}, nil
}

func (db *_FeedEntryDao) Insert(ctx context.Context, dbItem *FeedEntryDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_FeedEntryDao) Distinct(ctx context.Context, entryUrlList []string) ([]string, error) {
	if len(entryUrlList) == 0 {
		return []string{}, nil
	}
	itemList, err := db.mc.Distinct(ctx, "_id", bson.M{"_id": bson.M{"$in": entryUrlList}})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, item := range itemList {
		retList = append(retList, item.(string))
	}
	return retList, nil
}

func (db *_FeedEntryDao) Exist(ctx context.Context, entryUrl string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": entryUrl})
	return count > 0, err
}

func (db *_FeedEntryDao) Count(ctx context.Context, feedIdList []string) (uint32, error) {
	if len(feedIdList) == 0 {
		return 0, nil
	}
	count, err := db.mc.CountDocuments(ctx, bson.M{"feedId": bson.M{"$in": feedIdList}})
	return uint32(count), err
}

func (db *_FeedEntryDao) List(ctx context.Context, feedIdList []string, offset, limit int64) ([]*FeedEntryDbItem, error) {
	if len(feedIdList) == 0 || limit == 0 {
		return []*FeedEntryDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"feedId": bson.M{"$in": feedIdList}}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*FeedEntryDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
