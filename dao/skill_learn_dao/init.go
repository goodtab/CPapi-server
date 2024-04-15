package skill_learn_dao

import "go.mongodb.org/mongo-driver/mongo"

var PointLearnIndexDao *_PointLearnIndexDao
var UserLearnIndexDao *_UserLearnIndexDao
var LearnRecordDao *_LearnRecordDao
var VotedDao *_VotedDao
var UserLearnStateDao *_UserLearnStateDao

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
	VotedDao, err = newVotedDao(mgoDb)
	if err != nil {
		return
	}
	UserLearnStateDao, err = newUserLearnStateDao(mgoDb)
	if err != nil {
		return
	}
	return
}
