package bookmark_dao

import "go.mongodb.org/mongo-driver/mongo"

var CateInfoDao *_CateInfoDao
var BookMarkInfoDao *_BookMarkInfoDao
var BookMarkContentDao *_BookMarkContentDao

func InitDao(mgoDb *mongo.Database) (err error) {
	CateInfoDao, err = newCateInfoDao(mgoDb)
	if err != nil {
		return
	}
	BookMarkInfoDao, err = newBookMarkInfoDao(mgoDb)
	if err != nil {
		return
	}
	BookMarkContentDao, err = newBookMarkContentDao(mgoDb)
	if err != nil {
		return
	}
	return
}
