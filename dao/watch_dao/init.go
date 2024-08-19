//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package watch_dao

import "go.mongodb.org/mongo-driver/mongo"

var MyWatchDao *_MyWatchDao

func InitDao(mgoDb *mongo.Database) (err error) {
	MyWatchDao, err = newMyWatchDao(mgoDb)
	if err != nil {
		return
	}
	return
}
