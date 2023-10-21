package cicd_dao

import "go.mongodb.org/mongo-driver/mongo"

var RunnerDao *_RunnerDao
var TokenDao *_TokenDao
var CredDao *_CredDao
var PipeLineIndexDao *_PipeLineIndexDao
var PipeLineDataDao *_PipeLineDataDao
var ExecResultDao *_ExecResultDao

func InitDao(mgoDb *mongo.Database) (err error) {
	RunnerDao, err = newRunnerDao(mgoDb)
	if err != nil {
		return
	}
	TokenDao, err = newTokenDao(mgoDb)
	if err != nil {
		return
	}
	CredDao, err = newCredDao(mgoDb)
	if err != nil {
		return
	}
	PipeLineIndexDao, err = newPipeLineIndexDao(mgoDb)
	if err != nil {
		return
	}
	PipeLineDataDao, err = newPipeLineDataDao(mgoDb)
	if err != nil {
		return
	}
	ExecResultDao, err = newExecResultDao(mgoDb)
	if err != nil {
		return
	}
	return
}
