//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_center_dao

import "go.mongodb.org/mongo-driver/mongo"

var CateDao *_CateDao
var FolderDao *_FolderDao
var PointDao *_PointDao
var ResourceDao *_ResourceDao
var QuestionDao *_QuestionDao

func InitDao(mgoDb *mongo.Database) (err error) {
	CateDao, err = newCateDao(mgoDb)
	if err != nil {
		return
	}
	FolderDao, err = newFolderDao(mgoDb)
	if err != nil {
		return
	}
	PointDao, err = newPointDao(mgoDb)
	if err != nil {
		return
	}
	ResourceDao, err = newResourceDao(mgoDb)
	if err != nil {
		return
	}
	QuestionDao, err = newQuestionDao(mgoDb)
	if err != nil {
		return
	}
	return
}
