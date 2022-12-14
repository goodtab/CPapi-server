package expert_qa_dao

import "go.mongodb.org/mongo-driver/mongo"

var ExpertInfoDao *_ExpertInfoDao
var QuestionInfoDao *_QuestionInfoDao
var ReplyInfoDao *_ReplyInfoDao
var MemberStatusDao *_MemberStatusDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ExpertInfoDao, err = newExpertInfoDao(mgoDb)
	if err != nil {
		return
	}
	QuestionInfoDao, err = newQuestionInfoDao(mgoDb)
	if err != nil {
		return
	}
	ReplyInfoDao, err = newReplyInfoDao(mgoDb)
	if err != nil {
		return
	}
	MemberStatusDao, err = newMemberStatusDao(mgoDb)
	if err != nil {
		return
	}
	return
}
