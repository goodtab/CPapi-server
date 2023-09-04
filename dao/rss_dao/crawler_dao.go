package rss_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/rss_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type CrawlerDbItem struct {
	CrawlerId        string   `bson:"_id"`
	Token            string   `bson:"token"`
	RunTimeOfDayList []uint32 `bson:"runTimeOfDayList"`
	TimeStamp        int64    `bson:"timeStamp"`
}

func (item *CrawlerDbItem) ToCrawler() *rss_api.Crawler {
	return &rss_api.Crawler{
		CrawlerId:        item.CrawlerId,
		Token:            item.Token,
		RunTimeOfDayList: item.RunTimeOfDayList,
	}
}

type _CrawlerDao struct {
	mc *mongo.Collection
}

func newCrawlerDao(db *mongo.Database) (*_CrawlerDao, error) {
	mc := db.Collection(db_ns.DB_NS_RSS + "crawler")
	return &_CrawlerDao{mc: mc}, nil
}

func (db *_CrawlerDao) Insert(ctx context.Context, dbItem *CrawlerDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_CrawlerDao) Get(ctx context.Context, crawlerId string) (*CrawlerDbItem, error) {
	retItem := &CrawlerDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": crawlerId}).Decode(retItem)
	return retItem, err
}

func (db *_CrawlerDao) Exist(ctx context.Context, crawlerId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": crawlerId})
	return count > 0, err
}

func (db *_CrawlerDao) Remove(ctx context.Context, crawlerId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": crawlerId})
	return err
}

func (db *_CrawlerDao) List(ctx context.Context) ([]*CrawlerDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*CrawlerDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_CrawlerDao) UpdateToken(ctx context.Context, crawlerId, token string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": crawlerId}, bson.M{"$set": bson.M{"token": token}})
	return err
}

func (db *_CrawlerDao) UpdateRunTime(ctx context.Context, crawlerId string, runTimeList []uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": crawlerId}, bson.M{"$set": bson.M{"runTimeOfDayList": runTimeList}})
	return err
}
