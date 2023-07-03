package data_anno_dao

import "go.mongodb.org/mongo-driver/mongo"

var AnnoProjectDao *_AnnoProjectDao
var ResourceDao *_ResourceDao
var AnnoMemberDao *_AnnoMemberDao
var AnnoTaskDao *_AnnoTaskDao

func InitDao(mgoDb *mongo.Database) (err error) {
	AnnoProjectDao, err = newAnnoProjectDao(mgoDb)
	if err != nil {
		return err
	}
	ResourceDao, err = newResourceDao(mgoDb)
	if err != nil {
		return err
	}
	AnnoMemberDao, err = newAnnoMemberDao(mgoDb)
	if err != nil {
		return err
	}
	AnnoTaskDao, err = newAnnoTaskDao(mgoDb)
	if err != nil {
		return err
	}
	//TODO
	return nil
}
