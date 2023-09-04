package rss_dao

import "go.mongodb.org/mongo-driver/mongo"

var CrawlerDao *_CrawlerDao
var FeedCateDao *_FeedCateDao
var FeedDao *_FeedDao
var FeedEntryDao *_FeedEntryDao
var FeedWatchDao *_FeedWatchDao

func InitDao(mgoDb *mongo.Database) (err error) {
	CrawlerDao, err = newCrawlerDao(mgoDb)
	if err != nil {
		return
	}
	FeedCateDao, err = newFeedCateDao(mgoDb)
	if err != nil {
		return
	}
	FeedDao, err = newFeedDao(mgoDb)
	if err != nil {
		return
	}
	FeedEntryDao, err = newFeedEntryDao(mgoDb)
	if err != nil {
		return
	}
	FeedWatchDao, err = newFeedWatchDao(mgoDb)
	if err != nil {
		return
	}
	return
}
