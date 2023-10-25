package project_doc_dao

import "go.mongodb.org/mongo-driver/mongo"

var DocContentDao *_DocContentDao
var ContentHistoryDao *_ContentHistoryDao

func InitDao(mgoDb *mongo.Database) (err error) {
	DocContentDao, err = newDocContentDao(mgoDb)
	if err != nil {
		return nil
	}
	ContentHistoryDao, err = newContentHistoryDao(mgoDb)
	if err != nil {
		return nil
	}
	return nil
}
