package project_board_dao

import "go.mongodb.org/mongo-driver/mongo"

var NodeDao *_NodeDao
var EdgeDao *_EdgeDao

func InitDao(mgoDb *mongo.Database) (err error) {
	NodeDao, err = newNodeDao(mgoDb)
	if err != nil {
		return
	}
	EdgeDao, err = newEdgeDao(mgoDb)
	if err != nil {
		return
	}
	return
}
