package event_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type UserDayEventStatusItemDbItem struct {
	DayEventStatusItemId string `bson:"_id"`
	UserId               string `bson:"userId"`
	Day                  uint32 `bson:"day"`
	EventType            int32  `bson:"eventType"`
	Count                uint32 `bson:"count"`
}

func (item *UserDayEventStatusItemDbItem) ToDayEventStatusItem() *events_api.DayEventStatusItem {
	return &events_api.DayEventStatusItem{
		Day:       item.Day,
		EventType: events_api.EVENT_TYPE(item.EventType),
		Count:     item.Count,
	}
}

type _UserDayEventStatusDao struct {
	mc *mongo.Collection
}

func newUserDayEventStatusDao(db *mongo.Database) (*_UserDayEventStatusDao, error) {
	mc := db.Collection(db_ns.DB_NS_EVENT + "user_day_status")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"userId", 1}, {"day", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_UserDayEventStatusDao{mc: mc}, nil
}

func (db *_UserDayEventStatusDao) Exist(ctx context.Context, userId string, day uint32, eventType events_api.EVENT_TYPE) (bool, error) {
	dayEventStatusItemId := db.genDayEventStatusItemId(userId, day, int32(eventType))
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": dayEventStatusItemId, "userId": userId})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (db *_UserDayEventStatusDao) genDayEventStatusItemId(userId string, day uint32, eventType int32) string {
	return fmt.Sprintf("%s:%d:%d", userId, day, eventType)
}

func (db *_UserDayEventStatusDao) Insert(ctx context.Context, dbItem *UserDayEventStatusItemDbItem) error {
	dbItem.DayEventStatusItemId = db.genDayEventStatusItemId(dbItem.UserId, dbItem.Day, dbItem.EventType)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserDayEventStatusDao) List(ctx context.Context, userId string, fromDay, toDay uint32) ([]*UserDayEventStatusItemDbItem, error) {
	dayList := []uint32{}
	for day := fromDay; day <= toDay; day++ {
		dayList = append(dayList, day)
	}
	cursor, err := db.mc.Find(ctx,
		bson.M{"userId": userId, "day": bson.M{"$in": dayList}},
		options.Find().SetSort(bson.M{"day": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*UserDayEventStatusItemDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_UserDayEventStatusDao) Inc(ctx context.Context, userId string, day uint32, eventType int32) error {
	dayEventStatusId := db.genDayEventStatusItemId(userId, day, eventType)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dayEventStatusId, "userId": userId}, bson.M{"$inc": bson.M{"count": 1}})
	return err
}
