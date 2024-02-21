package idea_dao

import "go.mongodb.org/mongo-driver/mongo"

var IdeaGroupDao *_IdeaGroupDao
var IdeaDao *_IdeaDao
var AppraiseDao *_AppraiseDao

func InitDao(mgoDb *mongo.Database) (err error) {
	IdeaGroupDao, err = newIdeaGroupDao(mgoDb)
	if err != nil {
		return
	}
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
