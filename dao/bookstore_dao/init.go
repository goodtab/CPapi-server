package bookstore_dao

import "go.mongodb.org/mongo-driver/mongo"

var CateDao *_CateDao
var BookDao *_BookDao
var BookExtraDao *_BookExtraDao

func InitDao(mgoDb *mongo.Database) (err error) {
	CateDao, err = newCateDao(mgoDb)
	if err != nil {
		return
	}
	BookDao, err = newBookDao(mgoDb)
	if err != nil {
		return
	}
	BookExtraDao, err = newBookExtraDao(mgoDb)
	if err != nil {
		return
	}
	return
}
