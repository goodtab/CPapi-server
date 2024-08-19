//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package comment_dao

import "go.mongodb.org/mongo-driver/mongo"

var CommentDao *_CommentDao
var UnReadDao *_UnReadDao

func InitDao(mgoDb *mongo.Database) (err error) {
	CommentDao, err = newCommentDao(mgoDb)
	if err != nil {
		return
	}
	UnReadDao, err = newUnReadDao(mgoDb)
	if err != nil {
		return
	}
	return
}
