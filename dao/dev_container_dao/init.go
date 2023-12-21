package dev_container_dao

import "go.mongodb.org/mongo-driver/mongo"

var PkgDao *_PkgDao
var PkgVerDao *_PkgVerDao

func InitDao(mgoDb *mongo.Database) (err error) {
	PkgDao, err = newPkgDao(mgoDb)
	if err != nil {
		return
	}
	PkgVerDao, err = newPkgVerDao(mgoDb)
	if err != nil {
		return
	}
	return
}
