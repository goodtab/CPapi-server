package appstore_dao

import "go.mongodb.org/mongo-driver/mongo"

var CateDao *_CateDao
var AppDao *_AppDao

func InitDao(mgoDb *mongo.Database) (err error) {
	CateDao, err = newCateDao(mgoDb)
	if err != nil {
		return
	}
	AppDao, err = newAppDao(mgoDb)
	if err != nil {
		return
	}
	return
}
