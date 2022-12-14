package robot_dao

import "go.mongodb.org/mongo-driver/mongo"

var RobotInfoDao *_RobotInfoDao
var AccessPermDao *_AccessPermDao
var MetricDao *_MetricDao

func InitDao(mgoDb *mongo.Database) (err error) {
	RobotInfoDao, err = newRobotInfoDao(mgoDb)
	if err != nil {
		return err
	}
	AccessPermDao, err = newAccessPermDao(mgoDb)
	if err != nil {
		return err
	}
	MetricDao, err = newMetricDao(mgoDb)
	if err != nil {
		return err
	}
	return nil
}
