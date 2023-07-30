package api_coll_dao

import "go.mongodb.org/mongo-driver/mongo"

var InfoDao *_InfoDao
var GrpcExtraDao *_GrpcExtraDao
var OpenApiExtraDao *_OpenApiExtraDao

func InitDao(mgoDb *mongo.Database) (err error) {
	InfoDao, err = newInfoDao(mgoDb)
	if err != nil {
		return
	}
	GrpcExtraDao, err = newGrpcExtraDao(mgoDb)
	if err != nil {
		return
	}
	OpenApiExtraDao, err = newOpenApiExtraDao(mgoDb)
	if err != nil {
		return
	}
	return
}
