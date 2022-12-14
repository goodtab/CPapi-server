package client_cfg_dao

import "go.mongodb.org/mongo-driver/mongo"

var AdDao *_AdDao
var ExtraMenuDao *_ExtraMenuDao

func InitDao(mgoDb *mongo.Database) (err error) {
	AdDao, err = newAdDao(mgoDb)
	if err != nil {
		return
	}
	ExtraMenuDao, err = newExtraMenuDao(mgoDb)
	if err != nil {
		return
	}
	return
}
