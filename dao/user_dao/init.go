package user_dao

import "go.mongodb.org/mongo-driver/mongo"

var UserInfoDao *_UserInfoDao
var UserPasswdDao *_UserPasswdDao

func InitDao(mgoDb *mongo.Database) (err error) {
	UserInfoDao, err = newUserInfoDao(mgoDb)
	if err != nil {
		return
	}
	UserPasswdDao, err = newUserPasswdDao(mgoDb)
	if err != nil {
		return
	}
	return
}
