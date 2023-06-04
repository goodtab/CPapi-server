package project_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_member_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type OkrDbItem struct {
	Objective     string   `bson:"objective"`
	KeyResultList []string `bson:"keyResultList"`
}

type BasicGoalInfoDbItem struct {
	FromTime int64       `bson:"fromTime"`
	ToTime   int64       `bson:"toTime"`
	OkrList  []OkrDbItem `bson:"okrList"`
}

func (item *BasicGoalInfoDbItem) ToBasicGoalInfo() *project_member_api.BasicGoalInfo {
	okrList := []*project_member_api.BasicGoalInfo_OKR{}
	for _, okrItem := range item.OkrList {
		okrList = append(okrList, &project_member_api.BasicGoalInfo_OKR{
			Objective:     okrItem.Objective,
			KeyResultList: okrItem.KeyResultList,
		})
	}
	return &project_member_api.BasicGoalInfo{
		FromTime: item.FromTime,
		ToTime:   item.ToTime,
		OkrList:  okrList,
	}
}

type GoalInfoDbItem struct {
	GoalId       string              `bson:"_id"`
	ProjectId    string              `bson:"projectId"`
	MemberUserId string              `bson:"memberUserId"`
	BasicInfo    BasicGoalInfoDbItem `bson:"basicInfo"`
	CreateTime   int64               `bson:"createTime"`
	UpdateTime   int64               `bson:"updateTime"`
	Lock         bool                `bson:"lock"`
}

func (item *GoalInfoDbItem) ToGoalInfo() *project_member_api.GoalInfo {
	return &project_member_api.GoalInfo{
		GoalId:       item.GoalId,
		ProjectId:    item.ProjectId,
		MemberUserId: item.MemberUserId,
		BasicInfo:    item.BasicInfo.ToBasicGoalInfo(),
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
		Lock:         item.Lock,
	}
}

type _GoalInfoDao struct {
	mc *mongo.Collection
}

func newGoalInfoDao(db *mongo.Database) (*_GoalInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT + "goal")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"memberUserId", 1}, {"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_GoalInfoDao{mc: mc}, nil
}

func (db *_GoalInfoDao) Insert(ctx context.Context, dbItem *GoalInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_GoalInfoDao) UpdateBasicInfo(ctx context.Context, projectId, memberUserId, goalId string, basicDbItem *BasicGoalInfoDbItem, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": goalId, "projectId": projectId, "memberUserId": memberUserId},
		bson.M{"$set": bson.M{"basicInfo": basicDbItem, "updateTime": updateTime}})
	return err
}
func (db *_GoalInfoDao) UpdateLock(ctx context.Context, projectId, memberUserId, goalId string, lock bool, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": goalId, "projectId": projectId, "memberUserId": memberUserId},
		bson.M{"$set": bson.M{"lock": lock, "updateTime": updateTime}})
	return err
}

func (db *_GoalInfoDao) Exist(ctx context.Context, projectId, goalId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": goalId, "projectId": projectId})
	return count > 0, err
}

func (db *_GoalInfoDao) Get(ctx context.Context, projectId, goalId string) (*GoalInfoDbItem, error) {
	retItem := &GoalInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": goalId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_GoalInfoDao) Remove(ctx context.Context, projectId, goalId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": goalId, "projectId": projectId})
	return err
}

func (db *_GoalInfoDao) ListById(ctx context.Context, projectId string, goalIdList []string) ([]*GoalInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": goalIdList}, "projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*GoalInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_GoalInfoDao) CountByMember(ctx context.Context, projectId, memberUserId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "memberUserId": memberUserId})
	return uint32(count), err
}

func (db *_GoalInfoDao) ListByMember(ctx context.Context, projectId, memberUserId string, offset, limit int64) ([]*GoalInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "memberUserId": memberUserId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*GoalInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
