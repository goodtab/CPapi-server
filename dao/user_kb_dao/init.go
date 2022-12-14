package user_kb_dao

import "go.mongodb.org/mongo-driver/mongo"

var UserKbSpaceInfoDao *_UserKbSpaceInfoDao
var DocIndexInfoDao *_DocIndexInfoDao
var DocContentInfoDao *_DocContentInfoDao

func InitDao(mgoDb *mongo.Database) (err error) {
	UserKbSpaceInfoDao, err = newUserKbSpaceInfoDao(mgoDb)
	if err != nil {
		return
	}
	DocIndexInfoDao, err = newDocIndexInfoDao(mgoDb)
	if err != nil {
		return
	}
	DocContentInfoDao, err = newDocContentInfoDao(mgoDb)
	if err != nil {
		return
	}
	return
}
