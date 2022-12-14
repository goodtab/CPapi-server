package project_book_shelf_dao

import "go.mongodb.org/mongo-driver/mongo"

var BookDao *_BookDao
var MarkDao *_MarkDao
var ReadLocDao *_ReadLocDao

func InitDao(mgoDb *mongo.Database) (err error) {
	BookDao, err = newBookDao(mgoDb)
	if err != nil {
		return
	}
	MarkDao, err = newMarkDao(mgoDb)
	if err != nil {
		return
	}
	ReadLocDao, err = newReadLocDao(mgoDb)
	if err != nil {
		return
	}
	return
}
