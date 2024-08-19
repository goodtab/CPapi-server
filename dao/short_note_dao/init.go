//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package short_note_dao

import "go.mongodb.org/mongo-driver/mongo"

var ShortNoteDao *_ShortNoteDao

func InitDao(mgoDb *mongo.Database) (err error) {
	ShortNoteDao, err = newShortNoteDao(mgoDb)
	if err != nil {
		return
	}
	return
}
