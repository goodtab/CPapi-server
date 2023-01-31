package event_dao

import (
	"context"
	"fmt"

	"github.com/golang/protobuf/ptypes/any"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type UserEventIndexDbItem struct {
	EventIndexId    string `bson:"_id"`
	UserId          string `bson:"userId"`
	UserDisplayName string `bson:"userDisplayName"`
	ProjectId       string `bson:"projectId"`
	ProjectName     string `bson:"projectName"`
	EventId         string `bson:"eventId"`
	EventType       uint32 `bson:"eventType"`
	EventTime       int64  `bson:"eventTime"`
	EventSourceId   string `bson:"eventSourceId"`
	SourceUserName  string `bson:"sourceUserName"`
}

func (item *UserEventIndexDbItem) ToEvent(eventData *any.Any, curUserDisplayName, curLogoUri string) *events_api.Event {
	return &events_api.Event{
		EventId:            item.EventId,
		UserId:             item.UserId,
		UserDisplayName:    item.UserDisplayName,
		ProjectId:          item.ProjectId,
		ProjectName:        item.ProjectName,
		EventType:          events_api.EVENT_TYPE(item.EventType),
		EventTime:          item.EventTime,
		RefType:            events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_NONE,
		RefId:              "",
		EventData:          eventData,
		CurUserDisplayName: curUserDisplayName,
		CurLogoUri:         curLogoUri,
	}
}

type _UserEventIndexDao struct {
	mc *mongo.Collection
}

func newUserEventIndexDao(db *mongo.Database) (*_UserEventIndexDao, error) {
	mc := db.Collection(db_ns.DB_NS_EVENT + "user_index")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"userId", 1}, {"eventTime", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_UserEventIndexDao{mc: mc}, nil
}

func (db *_UserEventIndexDao) Insert(ctx context.Context, dbItem *UserEventIndexDbItem) error {
	dbItem.EventIndexId = db.genEventIndexId(dbItem.UserId, dbItem.EventId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserEventIndexDao) genEventIndexId(userId string, eventId string) string {
	return fmt.Sprintf("%s:%s", userId, eventId)
}

func (db *_UserEventIndexDao) Count(ctx context.Context, userId string, filterByTime bool, fromTime, toTime int64) (uint32, error) {
	query := bson.M{"userId": userId}
	if filterByTime {
		query["eventTime"] = bson.M{"$gte": fromTime, "$lte": toTime}
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_UserEventIndexDao) List(ctx context.Context, userId string, filterByTime bool, fromTime, toTime, offset, limit int64, reverse bool) ([]*UserEventIndexDbItem, error) {
	query := bson.M{"userId": userId}
	if filterByTime {
		query["eventTime"] = bson.M{"$gte": fromTime, "$lte": toTime}
	}
	sort := 1
	if reverse {
		sort = -1
	}
	curser, err := db.mc.Find(ctx, query,
		options.Find().SetSort(bson.M{"eventTime": sort}).SetSkip(offset).SetLimit(limit))
	if err != nil {
		return nil, err
	}
	retList := []*UserEventIndexDbItem{}
	err = curser.All(ctx, &retList)
	if err != nil {
		return nil, err
	}
	return retList, nil
}
