package watch_dao

import "go.mongodb.org/mongo-driver/mongo"

var MyWatchDao *_MyWatchDao

func InitDao(mgoDb *mongo.Database) (err error) {
	MyWatchDao, err = newMyWatchDao(mgoDb)
	if err != nil {
		return
	}
	return
}
