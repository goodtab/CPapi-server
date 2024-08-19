//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package widget_dao

import "go.mongodb.org/mongo-driver/mongo"

var WidgetDao *_WidgetDao

func InitDao(mgoDb *mongo.Database) (err error) {
	WidgetDao, err = newWidgetDao(mgoDb)
	if err != nil {
		return
	}
	return
}
