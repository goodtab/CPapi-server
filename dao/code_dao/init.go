//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package code_dao

import "go.mongodb.org/mongo-driver/mongo"

var CommentDao *_CommentDao
var ThreadDao *_ThreadDao

func InitDao(mgoDb *mongo.Database) (err error) {
	CommentDao, err = newCommentDao(mgoDb)
	if err != nil {
		return
	}
	ThreadDao, err = newThreadDao(mgoDb)
	if err != nil {
		return
	}
	return
}
