package project_doc_dao

import "go.mongodb.org/mongo-driver/mongo"

var DocSpaceDao *_DocSpaceDao
var DocDao *_DocDao
var DocContentDao *_DocContentDao
var WatchInfoDao *_WatchInfoDao
var ContentHistoryDao *_ContentHistoryDao
var DocRecycleDao *_DocRecycleDao
var DocCommentDao *_DocCommentDao
var LastViewDocDao *_LastViewDocDao

func InitDao(mgoDb *mongo.Database) (err error) {
	DocSpaceDao, err = newDocSpaceDao(mgoDb)
	if err != nil {
		return nil
	}
	DocDao, err = newDocDao(mgoDb)
	if err != nil {
		return nil
	}
	DocContentDao, err = newDocContentDao(mgoDb)
	if err != nil {
		return nil
	}
	WatchInfoDao, err = newWatchInfoDao(mgoDb)
	if err != nil {
		return nil
	}
	ContentHistoryDao, err = newContentHistoryDao(mgoDb)
	if err != nil {
		return nil
	}
	DocRecycleDao, err = newDocRecycleDao(mgoDb)
	if err != nil {
		return nil
	}
	DocCommentDao, err = newDocCommentDao(mgoDb)
	if err != nil {
		return nil
	}
	LastViewDocDao, err = newLastViewDocDao(mgoDb)
	if err != nil {
		return nil
	}
	return nil
}
