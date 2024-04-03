package sw_dao

import "go.mongodb.org/mongo-driver/mongo"

var CateDao *_CateDao
var SoftwareDao *_SoftwareDao

func InitDao(mgoDb *mongo.Database) (err error) {
	CateDao, err = newCateDao(mgoDb)
	if err != nil {
		return
	}
	SoftwareDao, err = newSoftwareDao(mgoDb)
	if err != nil {
		return
	}
	return
}
