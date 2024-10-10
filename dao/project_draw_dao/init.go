//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_draw_dao

import "go.mongodb.org/mongo-driver/mongo"

var ContentDao *_ContentDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ContentDao, err = newContentDao(mgoDb)
	if err != nil {
		return
	}
	return nil
}
