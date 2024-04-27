//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_learn_dao

import "go.mongodb.org/mongo-driver/mongo"

var UserLearnIndexDao *_UserLearnIndexDao
var LearnRecordDao *_LearnRecordDao
var UserLearnStateDao *_UserLearnStateDao
var LearnSummaryDao *_LearnSummaryDao

func InitDao(mgoDb *mongo.Database) (err error) {
	UserLearnIndexDao, err = newUserLearnIndexDao(mgoDb)
	if err != nil {
		return
	}
	LearnRecordDao, err = newLearnRecordDao(mgoDb)
	if err != nil {
		return
	}
	UserLearnStateDao, err = newUserLearnStateDao(mgoDb)
	if err != nil {
		return
	}
	LearnSummaryDao, err = newLearnSummaryDao(mgoDb)
	if err != nil {
		return
	}
	return
}
