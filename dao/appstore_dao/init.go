//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package appstore_dao

import "go.mongodb.org/mongo-driver/mongo"

var CateDao *_CateDao
var AppDao *_AppDao
var AgreeDao *_AgreeDao

func InitDao(mgoDb *mongo.Database) (err error) {
	CateDao, err = newCateDao(mgoDb)
	if err != nil {
		return
	}
	AppDao, err = newAppDao(mgoDb)
	if err != nil {
		return
	}
	AgreeDao, err = newAgreeDao(mgoDb)
	if err != nil {
		return
	}
	return
}
