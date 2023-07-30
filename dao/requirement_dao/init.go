package requirement_dao

import "go.mongodb.org/mongo-driver/mongo"

var RequirementInfoDao *_RequirementInfoDao
var LinkIssueInfoDao *_LinkIssueInfoDao
var CommentDao *_CommentDao
var KanoInfoDao *_KanoInfoDao
var FourQInfoDao *_FourQInfoDao

func InitDao(mgoDb *mongo.Database) (err error) {
	RequirementInfoDao, err = newRequirementInfoDao(mgoDb)
	if err != nil {
		return err
	}
	LinkIssueInfoDao, err = newLinkIssueInfoDao(mgoDb)
	if err != nil {
		return err
	}
	CommentDao, err = newCommentDao(mgoDb)
	if err != nil {
		return err
	}
	KanoInfoDao, err = newKanoInfoDao(mgoDb)
	if err != nil {
		return err
	}
	FourQInfoDao, err = newFourQInfoDao(mgoDb)
	if err != nil {
		return err
	}
	return nil
}
