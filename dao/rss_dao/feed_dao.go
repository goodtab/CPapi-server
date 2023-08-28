package rss_dao

import (
	"context"
	"regexp"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/rss_api"
	"jihulab.com/linksaas/proto-gen-go/user_rss_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type FeedDbItem struct {
	FeedId        string   `bson:"_id"`
	FeedName      string   `bson:"feedName"`
	CateId        string   `bson:"cateId"`
	RootUrl       string   `bson:"rootUrl"`
	EntryCount    uint32   `bson:"entryCount"`
	WatchCount    uint32   `bson:"watchCount"`
	LastTimeStamp int64    `bson:"lastTimeStamp"`
	LastTitle     string   `bson:"lastTitle"`
	LastEntryUrl  string   `bson:"lastEntryUrl"`
	TagList       []string `bson:"tagList"`
}

func (item *FeedDbItem) ToFeed() *rss_api.Feed {
	return &rss_api.Feed{
		FeedId:        item.FeedId,
		FeedName:      item.FeedName,
		CateId:        item.CateId,
		RootUrl:       item.RootUrl,
		EntryCount:    item.EntryCount,
		LastTimeStamp: item.LastTimeStamp,
		LastTitle:     item.LastTitle,
		LastEntryUrl:  item.LastEntryUrl,
		TagList:       item.TagList,
	}
}

func (item *FeedDbItem) ToUserFeed() *user_rss_api.Feed {
	return &user_rss_api.Feed{
		FeedId:        item.FeedId,
		FeedName:      item.FeedName,
		CateId:        item.CateId,
		RootUrl:       item.RootUrl,
		EntryCount:    item.EntryCount,
		LastTimeStamp: item.LastTimeStamp,
		TagList:       item.TagList,
	}
}

type _FeedDao struct {
	mc *mongo.Collection
}

func newFeedDao(db *mongo.Database) (*_FeedDao, error) {
	mc := db.Collection(db_ns.DB_NS_RSS + "feed")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"cateId", 1}, {"lastTimeStamp", -1}},
	})
	if err != nil {
		return nil, err
	}
	return &_FeedDao{mc: mc}, nil
}

func (db *_FeedDao) Insert(ctx context.Context, dbItem *FeedDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_FeedDao) Get(ctx context.Context, feedId string) (*FeedDbItem, error) {
	retItem := &FeedDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": feedId}).Decode(retItem)
	return retItem, err
}

func (db *_FeedDao) Exist(ctx context.Context, feedId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": feedId})
	return count > 0, err
}

func (db *_FeedDao) Update(ctx context.Context, feedId, feedName, cateId, rootUrl string, tagList []string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": feedId}, bson.M{"$set": bson.M{
		"feedName": feedName,
		"cateId":   cateId,
		"rootUrl":  rootUrl,
		"tagList":  tagList,
	}})
	return err
}

func (db *_FeedDao) UpdateEntryCount(ctx context.Context, feedId string, entryCount uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": feedId}, bson.M{"$set": bson.M{
		"entryCount": entryCount,
	}})
	return err
}

func (db *_FeedDao) UpdateLastEntryInfo(ctx context.Context, feedId string, lastTimeStamp int64, lastTitle, lastEntryUrl string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": feedId}, bson.M{"$set": bson.M{
		"lastTimeStamp": lastTimeStamp,
		"lastTitle":     lastTitle,
		"lastEntryUrl":  lastEntryUrl,
	}})
	return err
}

func (db *_FeedDao) Count(ctx context.Context, cateId string, filterByKeyword bool, keyword string) (uint32, error) {
	query := bson.M{"cateId": cateId}
	if filterByKeyword {
		query["feedName"] = primitive.Regex{
			Pattern: regexp.QuoteMeta(keyword),
			Options: "i",
		}
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_FeedDao) List(ctx context.Context, cateId string, filterByKeyword bool, keyword string, offset, limit int64) ([]*FeedDbItem, error) {
	query := bson.M{"cateId": cateId}
	if filterByKeyword {
		query["feedName"] = primitive.Regex{
			Pattern: regexp.QuoteMeta(keyword),
			Options: "i",
		}
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"lastTimeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*FeedDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_FeedDao) ListAll(ctx context.Context, cateId string) ([]*FeedDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"cateId": cateId})
	if err != nil {
		return nil, err
	}
	retList := []*FeedDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_FeedDao) ListById(ctx context.Context, feedIdList []string) ([]*FeedDbItem, error) {
	if len(feedIdList) == 0 {
		return []*FeedDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": feedIdList}}, options.Find().SetSort(bson.M{"lastTimeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*FeedDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_FeedDao) IncWatchCount(ctx context.Context, feedId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": feedId}, bson.M{"$inc": bson.M{"watchCount": 1}})
	return err
}

func (db *_FeedDao) DecWatchCount(ctx context.Context, feedId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": feedId, "watchCount": bson.M{"$gt": 0}}, bson.M{"$inc": bson.M{"watchCount": -1}})
	return err
}
