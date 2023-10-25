package project_doc_dao

import "go.mongodb.org/mongo-driver/mongo"

var DocDao *_DocDao
var DocContentDao *_DocContentDao
var ContentHistoryDao *_ContentHistoryDao

func InitDao(mgoDb *mongo.Database) (err error) {

	DocDao, err = newDocDao(mgoDb)
	if err != nil {
		return nil
	}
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
