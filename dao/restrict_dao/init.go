package restrict_dao

import "go.mongodb.org/mongo-driver/mongo"

var ProjectRestrictDao *_ProjectRestrictDao
var FsRestrictDao *_FsRestrictDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ProjectRestrictDao, err = newProjectRestrictDao(mgoDb)
	if err != nil {
		return
	}
	FsRestrictDao, err = newFsRestrictDao(mgoDb)
	if err != nil {
		return
	}
	return
}
