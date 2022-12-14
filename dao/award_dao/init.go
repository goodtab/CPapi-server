package award_dao

import "go.mongodb.org/mongo-driver/mongo"

var MonthStateDao *_MonthStateDao
var WeekStateDao *_WeekStateDao
var AwardRecordDao *_AwardRecordDao

func InitDao(mgoDb *mongo.Database) (err error) {
	MonthStateDao, err = newMonthStateDao(mgoDb)
	if err != nil {
		return
	}
	WeekStateDao, err = newWeekStateDao(mgoDb)
	if err != nil {
		return
	}
	AwardRecordDao, err = newAwardRecordDao(mgoDb)
	if err != nil {
		return
	}
	return
}
