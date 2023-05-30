package idea_dao

import "go.mongodb.org/mongo-driver/mongo"

var IdeaDao *_IdeaDao
var AppraiseDao *_AppraiseDao

func InitDao(mgoDb *mongo.Database) (err error) {
	IdeaDao, err = newIdeaDao(mgoDb)
	if err != nil {
		return
	}
	AppraiseDao, err = newAppraiseDao(mgoDb)
	if err != nil {
		return
	}
	return
}
