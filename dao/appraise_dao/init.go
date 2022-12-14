package appraise_dao

import "go.mongodb.org/mongo-driver/mongo"

var AppraiseInfoDao *_AppraiseInfoDao
var AppraiseVoteStateDao *_AppraiseVoteStateDao
var AppraiseVoteDao *_AppraiseVoteDao
var AppraiseScoreDao *_AppraiseScoreDao
var UserScoreDao *_UserScoreDao

func InitDao(mgoDb *mongo.Database) (err error) {
	AppraiseInfoDao, err = newAppraiseInfoDao(mgoDb)
	if err != nil {
		return
	}
	AppraiseVoteStateDao, err = newAppraiseVoteStateDao(mgoDb)
	if err != nil {
		return
	}
	AppraiseVoteDao, err = newAppraiseVoteDao(mgoDb)
	if err != nil {
		return
	}
	AppraiseScoreDao, err = newAppraiseScoreDao(mgoDb)
	if err != nil {
		return
	}
	UserScoreDao, err = newUserScoreDao(mgoDb)
	if err != nil {
		return
	}
	return
}
