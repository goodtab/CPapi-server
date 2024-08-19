//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package client_cfg_dao

import "go.mongodb.org/mongo-driver/mongo"

var ExtraMenuDao *_ExtraMenuDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ExtraMenuDao, err = newExtraMenuDao(mgoDb)
	if err != nil {
		return
	}
	return
}
