package script_dao

import "go.mongodb.org/mongo-driver/mongo"

var ScriptSuiteKeyDao *_ScriptSuiteKeyDao
var ScriptSuiteInfoDao *_ScriptSuiteInfoDao
var ScriptContentDao *_ScriptContentDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ScriptSuiteKeyDao, err = newScriptSuiteKeyDao(mgoDb)
	if err != nil {
		return err
	}
	ScriptSuiteInfoDao, err = newScriptSuiteInfoDao(mgoDb)
	if err != nil {
		return err
	}
	ScriptContentDao, err = newScriptContentDao(mgoDb)
	if err != nil {
		return err
	}
	//TODO
	return nil
}
