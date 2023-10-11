package cicd_dao

import "go.mongodb.org/mongo-driver/mongo"

var AgentDao *_AgentDao
var TokenDao *_TokenDao
var CredDao *_CredDao
var PipeLineIndexDao *_PipeLineIndexDao
var PipeLineDataDao *_PipeLineDataDao

func InitDao(mgoDb *mongo.Database) (err error) {
	AgentDao, err = newAgentDao(mgoDb)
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
	//TODO
	return
}
