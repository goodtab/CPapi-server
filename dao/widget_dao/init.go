package widget_dao

import "go.mongodb.org/mongo-driver/mongo"

var WidgetDao *_WidgetDao

func InitDao(mgoDb *mongo.Database) (err error) {
	WidgetDao, err = newWidgetDao(mgoDb)
	if err != nil {
		return
	}
	return
}
