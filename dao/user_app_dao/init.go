package user_app_dao

import "go.mongodb.org/mongo-driver/mongo"

var AppDao *_AppDao
var UserAppPermDao *_UserAppPermDao

func InitDao(mgoDb *mongo.Database) (err error) {
	AppDao, err = newAppDao(mgoDb)
	if err != nil {
		return
	}
	UserAppPermDao, err = newUserAppPermDao(mgoDb)
	if err != nil {
		return
	}
	return
}
