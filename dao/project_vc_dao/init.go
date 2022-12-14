package project_vc_dao

import "go.mongodb.org/mongo-driver/mongo"

var BlockCollDao *_BlockCollDao
var BlockDao *_BlockDao
var BlockContentDao *_BlockContentDao

func InitDao(mgoDb *mongo.Database) (err error) {
	BlockCollDao, err = newBlockCollDao(mgoDb)
	if err != nil {
		return err
	}
	BlockDao, err = newBlockDao(mgoDb)
	if err != nil {
		return err
	}
	BlockContentDao, err = newBlockContentDao(mgoDb)
	if err != nil {
		return err
	}
	return nil
}
