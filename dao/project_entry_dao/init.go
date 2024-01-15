package project_entry_dao

import "go.mongodb.org/mongo-driver/mongo"

var EntryDao *_EntryDao
var FolderDao *_FolderDao

func InitDao(mgoDb *mongo.Database) (err error) {
	EntryDao, err = newEntryDao(mgoDb)
	if err != nil {
		return
	}
	FolderDao, err = newFolderDao(mgoDb)
	if err != nil {
		return
	}
	return
}
