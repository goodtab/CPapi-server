package project_entry_dao

import "go.mongodb.org/mongo-driver/mongo"

var EntryDao *_EntryDao

func InitDao(mgoDb *mongo.Database) (err error) {
	EntryDao, err = newEntryDao(mgoDb)
	if err != nil {
		return
	}
	return
}
