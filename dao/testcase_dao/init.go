package testcase_dao

import "go.mongodb.org/mongo-driver/mongo"

var FolderInfoDao *_FolderInfoDao

func InitDao(mgoDb *mongo.Database) (err error) {
	FolderInfoDao, err = newFolderInfoDao(mgoDb)
	if err != nil {
		return
	}
	//TODO
	return
}
