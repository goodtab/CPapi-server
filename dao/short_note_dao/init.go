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
