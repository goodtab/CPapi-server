package user_dao

import "go.mongodb.org/mongo-driver/mongo"

var UserInfoDao *_UserInfoDao
var UserPasswdDao *_UserPasswdDao
var UserSecretDao *_UserSecretDao
var UserNoticeDao *_UserNoticeDao

func InitDao(mgoDb *mongo.Database) (err error) {
	UserInfoDao, err = newUserInfoDao(mgoDb)
	if err != nil {
		return
	}
	UserPasswdDao, err = newUserPasswdDao(mgoDb)
	if err != nil {
		return
	}
	UserSecretDao, err = newUserSecretDao(mgoDb)
	if err != nil {
		return
	}
	UserNoticeDao, err = newUserNoticeDao(mgoDb)
	if err != nil {
		return
	}
	return
}
