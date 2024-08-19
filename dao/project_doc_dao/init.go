//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_doc_dao

import "go.mongodb.org/mongo-driver/mongo"

var DocContentDao *_DocContentDao
var ContentHistoryDao *_ContentHistoryDao

func InitDao(mgoDb *mongo.Database) (err error) {
	DocContentDao, err = newDocContentDao(mgoDb)
	if err != nil {
		return nil
	}
	ContentHistoryDao, err = newContentHistoryDao(mgoDb)
	if err != nil {
		return nil
	}
	return nil
}
