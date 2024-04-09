package skill_center_dao

import "go.mongodb.org/mongo-driver/mongo"

var CateDao *_CateDao
var FolderDao *_FolderDao
var PointDao *_PointDao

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
	//TODO
	return
}
