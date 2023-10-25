package project_entry_dao

import "go.mongodb.org/mongo-driver/mongo"

var EntryDao *_EntryDao
var WatchInfoDao *_WatchInfoDao

func InitDao(mgoDb *mongo.Database) (err error) {
	EntryDao, err = newEntryDao(mgoDb)
	if err != nil {
		return
	}
	WatchInfoDao, err = newWatchInfoDao(mgoDb)
	if err != nil {
		return
	}
	return
}
