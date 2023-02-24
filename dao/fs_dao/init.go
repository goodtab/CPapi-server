package fs_dao

import "go.mongodb.org/mongo-driver/mongo"

var FsInfoDao *_FsInfoDao
var FsFileDao *_FsFileDao
var GlobalFsDao *_GlobalFsDao

func InitDao(mgoDb *mongo.Database) (err error) {
	FsInfoDao, err = newFsInfoDao(mgoDb)
	if err != nil {
		return
	}
	FsFileDao, err = newFsFileDao(mgoDb)
	if err != nil {
		return
	}
	GlobalFsDao, err = newGlobalFsDao(mgoDb)
	if err != nil {
		return
	}
	return
}
