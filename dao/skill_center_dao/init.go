package skill_center_dao

import "go.mongodb.org/mongo-driver/mongo"

var CateDao *_CateDao
var FolderDao *_FolderDao
var PointDao *_PointDao
var PointLearnIndexDao *_PointLearnIndexDao
var UserLearnIndexDao *_UserLearnIndexDao
var LearnRecordDao *_LearnRecordDao

//TODO

func InitDao(mgoDb *mongo.Database) (err error) {
	CateDao, err = newCateDao(mgoDb)
	if err != nil {
		return
	}
	FolderDao, err = newFolderDao(mgoDb)
	if err != nil {
		return
	}
	PointDao, err = newPointDao(mgoDb)
	if err != nil {
		return
	}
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
