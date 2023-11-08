package client_cfg_dao

import "go.mongodb.org/mongo-driver/mongo"

var ExtraMenuDao *_ExtraMenuDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ExtraMenuDao, err = newExtraMenuDao(mgoDb)
	if err != nil {
		return
	}
	return
}
