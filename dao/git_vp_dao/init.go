//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package git_vp_dao

import "go.mongodb.org/mongo-driver/mongo"

var SourceDao *_SourceDao
var RecordDao *_RecordDao

func InitDao(mgoDb *mongo.Database) (err error) {
	SourceDao, err = newSourceDao(mgoDb)
	if err != nil {
		return
	}
	RecordDao, err = newRecordDao(mgoDb)
	if err != nil {
		return
	}
	return
}
