package skill_learn_dao

import "go.mongodb.org/mongo-driver/mongo"

var UserLearnIndexDao *_UserLearnIndexDao
var LearnRecordDao *_LearnRecordDao
var UserLearnStateDao *_UserLearnStateDao

func InitDao(mgoDb *mongo.Database) (err error) {
	UserLearnIndexDao, err = newUserLearnIndexDao(mgoDb)
	if err != nil {
		return
	}
	LearnRecordDao, err = newLearnRecordDao(mgoDb)
	if err != nil {
		return
	}
	UserLearnStateDao, err = newUserLearnStateDao(mgoDb)
	if err != nil {
		return
	}
	return
}
