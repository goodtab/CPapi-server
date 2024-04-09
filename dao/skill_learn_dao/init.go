package skill_learn_dao

import "go.mongodb.org/mongo-driver/mongo"

var PointLearnIndexDao *_PointLearnIndexDao
var UserLearnIndexDao *_UserLearnIndexDao
var LearnRecordDao *_LearnRecordDao

//TODO

func InitDao(mgoDb *mongo.Database) (err error) {
	PointLearnIndexDao, err = newPointLearnIndexDao(mgoDb)
	if err != nil {
		return
	}
	UserLearnIndexDao, err = newUserLearnIndexDao(mgoDb)
	if err != nil {
		return
	}
	LearnRecordDao, err = newLearnRecordDao(mgoDb)
	if err != nil {
		return
	}
	//TODO
	return
}
