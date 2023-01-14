package script_dao

import "go.mongodb.org/mongo-driver/mongo"

var ScriptSuiteKeyDao *_ScriptSuiteKeyDao
var ScriptSuiteInfoDao *_ScriptSuiteInfoDao
var ScriptContentDao *_ScriptContentDao
var ExecInfoDao *_ExecInfoDao
var ExecDataDao *_ExecDataDao
var WatchDao *_WatchDao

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
	ExecInfoDao, err = newExecInfoDao(mgoDb)
	if err != nil {
		return err
	}
	ExecDataDao, err = newExecDataDao(mgoDb)
	if err != nil {
		return err
	}
	WatchDao, err = newWatchDao(mgoDb)
	if err != nil {
		return err
	}
	return nil
}
