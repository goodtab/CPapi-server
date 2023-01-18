package org_dao

import "go.mongodb.org/mongo-driver/mongo"

var DepartMentDao *_DepartMentDao
var DepartMentUserDao *_DepartMentUserDao

func InitDao(mgoDb *mongo.Database) (err error) {
	DepartMentDao, err = newDepartMentDao(mgoDb)
	if err != nil {
		return
	}
	DepartMentUserDao, err = newDepartMentUserDao(mgoDb)
	if err != nil {
		return
	}
	return
}
