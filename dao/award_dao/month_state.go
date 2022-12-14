package award_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type MonthStateDbItem struct {
	MonthStateId string `bson:"_id"`
	ProjectId    string `bson:"projectId"`
	MemberUserId string `bson:"memberUserId"`
	Month        uint32 `bson:"month"` //YYYYMM
	Point        uint32 `bson:"point"`
}

type _MonthStateDao struct {
	mc *mongo.Collection
}

func newMonthStateDao(db *mongo.Database) (*_MonthStateDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_AWARD + "month_state")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"month", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_MonthStateDao{mc: mc}, nil
}

func (db *_MonthStateDao) Insert(ctx context.Context, dbItem *MonthStateDbItem) error {
	dbItem.MonthStateId = db.genMonthStateId(dbItem.ProjectId, dbItem.MemberUserId, dbItem.Month)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_MonthStateDao) genMonthStateId(projectId, memberUserId string, month uint32) string {
	return fmt.Sprintf("%s:%s:%d", projectId, memberUserId, month)
}

func (db *_MonthStateDao) Exist(ctx context.Context, projectId, memberUserId string, month uint32) (bool, error) {
	monthStateId := db.genMonthStateId(projectId, memberUserId, month)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": monthStateId, "projectId": projectId})
	return count > 0, err
}

func (db *_MonthStateDao) ListByMonth(ctx context.Context, projectId string, monthList []uint32) ([]*MonthStateDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "month": bson.M{"$in": monthList}})
	if err != nil {
		return nil, err
	}
	retList := []*MonthStateDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MonthStateDao) IncPoint(ctx context.Context, projectId, memberUserId string, month, point uint32) error {
	monthStateId := db.genMonthStateId(projectId, memberUserId, month)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": monthStateId, "projectId": projectId}, bson.M{"$inc": bson.M{"point": point}})
	return err
}

func (db *_MonthStateDao) DecPoint(ctx context.Context, projectId, memberUserId string, month, point uint32) error {
	monthStateId := db.genMonthStateId(projectId, memberUserId, month)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": monthStateId, "projectId": projectId}, bson.M{"$inc": bson.M{"point": -1 * int32(point)}})
	return err
}
