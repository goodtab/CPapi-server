package robot_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type AccessPermDbItem struct {
	AccessPermId string `bson:"_id"`
	RobotId      string `bson:"robotId"`
	ProjectId    string `bson:"projectId"`
	MemberUserId string `bson:"memberUserId"`
	TimeStamp    int64  `bson:"timeStamp"`
}

type _AccessPermDao struct {
	mc *mongo.Collection
}

func newAccessPermDao(db *mongo.Database) (*_AccessPermDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROBOT + "access_perm")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"robotId", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"memberUserId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_AccessPermDao{mc: mc}, nil
}

func (db *_AccessPermDao) Insert(ctx context.Context, dbItem *AccessPermDbItem) error {
	dbItem.AccessPermId = db.genAccessPermId(dbItem.RobotId, dbItem.ProjectId, dbItem.MemberUserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AccessPermDao) genAccessPermId(robotId, projectId, memberUserId string) string {
	return fmt.Sprintf("%s:%s:%s", robotId, projectId, memberUserId)
}

func (db *_AccessPermDao) ListByRobot(ctx context.Context, projectId string, robotIdList []string) ([]*AccessPermDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "robotId": bson.M{"$in": robotIdList}}, options.Find().SetSort(bson.M{"timeStamp": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*AccessPermDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_AccessPermDao) DistinctMemberId(ctx context.Context, projectId, robotId string) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "memberUserId", bson.M{"projectId": projectId, "robotId": robotId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmp := range tmpList {
		retList = append(retList, tmp.(string))
	}
	return retList, nil
}

func (db *_AccessPermDao) DistinctRobotId(ctx context.Context, projectId, memberUserId string) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "robotId", bson.M{"projectId": projectId, "memberUserId": memberUserId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmp := range tmpList {
		retList = append(retList, tmp.(string))
	}
	return retList, nil
}

func (db *_AccessPermDao) Remove(ctx context.Context, robotId, projectId, memberUserId string) error {
	accessPermId := db.genAccessPermId(robotId, projectId, memberUserId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": accessPermId, "projectId": projectId, "robotId": robotId})
	return err
}

func (db *_AccessPermDao) Exist(ctx context.Context, robotId, projectId, memberUserId string) (bool, error) {
	accessPermId := db.genAccessPermId(robotId, projectId, memberUserId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": accessPermId, "projectId": projectId, "robotId": robotId})
	return count > 0, err
}

func (db *_AccessPermDao) RemoveByMember(ctx context.Context, projectId, memberUserId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "memberUserId": memberUserId})
	return err
}

func (db *_AccessPermDao) RemoveByRobot(ctx context.Context, projectId, robotId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "robotId": robotId})
	return err
}
