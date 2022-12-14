package award_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type WeekStateDbItem struct {
	WeekStateId  string `bson:"_id"`
	ProjectId    string `bson:"projectId"`
	MemberUserId string `bson:"memberUserId"`
	Week         uint32 `bson:"week"` //YYYYWW
	Point        uint32 `bson:"point"`
}

type _WeekStateDao struct {
	mc *mongo.Collection
}

func newWeekStateDao(db *mongo.Database) (*_WeekStateDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_AWARD + "week_state")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"week", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_WeekStateDao{mc: mc}, nil
}

func (db *_WeekStateDao) Insert(ctx context.Context, dbItem *WeekStateDbItem) error {
	dbItem.WeekStateId = db.genWeekStateId(dbItem.ProjectId, dbItem.MemberUserId, dbItem.Week)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_WeekStateDao) genWeekStateId(projectId, memberUserId string, week uint32) string {
	return fmt.Sprintf("%s:%s:%d", projectId, memberUserId, week)
}

func (db *_WeekStateDao) Exist(ctx context.Context, projectId, memberUserId string, week uint32) (bool, error) {
	weekStateId := db.genWeekStateId(projectId, memberUserId, week)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": weekStateId, "projectId": projectId})
	return count > 0, err
}

func (db *_WeekStateDao) ListByWeek(ctx context.Context, projectId string, weekList []uint32) ([]*WeekStateDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "week": bson.M{"$in": weekList}})
	if err != nil {
		return nil, err
	}
	retList := []*WeekStateDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_WeekStateDao) IncPoint(ctx context.Context, projectId, memberUserId string, week, point uint32) error {
	weekStateId := db.genWeekStateId(projectId, memberUserId, week)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": weekStateId, "projectId": projectId}, bson.M{"$inc": bson.M{"point": point}})
	return err
}

func (db *_WeekStateDao) DecPoint(ctx context.Context, projectId, memberUserId string, week, point uint32) error {
	weekStateId := db.genWeekStateId(projectId, memberUserId, week)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": weekStateId, "projectId": projectId}, bson.M{"$inc": bson.M{"point": -1 * int32(point)}})
	return err
}
