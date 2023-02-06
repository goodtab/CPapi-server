package project_app_dao

import "go.mongodb.org/mongo-driver/mongo"

var AppDao *_AppDao
var MinAppPermDao *_MinAppPermDao

func InitDao(mgoDb *mongo.Database) (err error) {
	AppDao, err = newAppDao(mgoDb)
	if err != nil {
		return
	}
	MinAppPermDao, err = newMinAppPermDao(mgoDb)
	if err != nil {
		return
	}
	return
}
