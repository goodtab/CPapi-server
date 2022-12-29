package test_case_dao

import "go.mongodb.org/mongo-driver/mongo"

var EntryDao *_EntryDao
var RuleDao *_RuleDao
var ContentDao *_ContentDao
var MetricDao *_MetricDao
var ResultDao *_ResultDao

func InitDao(mgoDb *mongo.Database) (err error) {
	EntryDao, err = newEntryDao(mgoDb)
	if err != nil {
		return
	}
	RuleDao, err = newRuleDao(mgoDb)
	if err != nil {
		return
	}
	ContentDao, err = newContentDao(mgoDb)
	if err != nil {
		return
	}
	MetricDao, err = newMetricDao(mgoDb)
	if err != nil {
		return
	}
	ResultDao, err = newResultDao(mgoDb)
	if err != nil {
		return
	}
	return
}
