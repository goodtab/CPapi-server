//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_review_dao

import "go.mongodb.org/mongo-driver/mongo"

var ReviewDao *_ReviewDao
var LinkDao *_LinkDao
var ResultDao *_ResultDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ReviewDao, err = newReviewDao(mgoDb)
	if err != nil {
		return
	}
	LinkDao, err = newLinkDao(mgoDb)
	if err != nil {
		return
	}
	ResultDao, err = newResultDao(mgoDb)
	if err != nil {
		return
	}
	return
}
