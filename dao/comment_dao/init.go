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
