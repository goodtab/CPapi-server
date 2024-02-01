package testcase_dao

import "go.mongodb.org/mongo-driver/mongo"

var FolderInfoDao *_FolderInfoDao
var CaseInfoDao *_CaseInfoDao
var LinkSpritDao *_LinkSpritDao

func InitDao(mgoDb *mongo.Database) (err error) {
	FolderInfoDao, err = newFolderInfoDao(mgoDb)
	if err != nil {
		return
	}
	CaseInfoDao, err = newCaseInfoDao(mgoDb)
	if err != nil {
		return
	}
	LinkSpritDao, err = newLinkSpritDao(mgoDb)
	if err != nil {
		return
	}
	//TODO
	return
}
