package award_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_award_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type AwardRecordDbItem struct {
	AwardRecordId string `bson:"_id"`
	ProjectId     string `bson:"projectId"`
	MemberUserId  string `bson:"memberUserId"`
	RelateType    uint32 `bson:"relateType"`
	RelateId      string `bson:"relateId"`
	Point         uint32 `bson:"point"`
	TimeStamp     int64  `bson:"timeStamp"`
}

func (item *AwardRecordDbItem) ToAwardRecord() *project_award_api.AwardRecord {
	return &project_award_api.AwardRecord{
		RelateType: project_award_api.AWARD_RELATE_TYPE(item.RelateType),
		RelateId:   item.RelateId,
		Point:      item.Point,
		TimeStamp:  item.TimeStamp,
	}
}

type _AwardRecordDao struct {
	mc *mongo.Collection
}

func newAwardRecordDao(db *mongo.Database) (*_AwardRecordDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_AWARD + "record")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"memberUserId", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"relateId", 1}, {"relateType", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_AwardRecordDao{mc: mc}, nil
}

func (db *_AwardRecordDao) Insert(ctx context.Context, dbItem *AwardRecordDbItem) error {
	dbItem.AwardRecordId = db.genAwardRecordId(dbItem.ProjectId, dbItem.MemberUserId, dbItem.RelateType, dbItem.RelateId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AwardRecordDao) genAwardRecordId(projectId, memberUserId string, relateType uint32, relateId string) string {
	return fmt.Sprintf("%s:%s:%d:%s", projectId, memberUserId, relateType, relateId)
}

func (db *_AwardRecordDao) Exist(ctx context.Context, projectId, memberUserId string, relateType uint32, relateId string) (bool, error) {
	awardRecordId := db.genAwardRecordId(projectId, memberUserId, relateType, relateId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": awardRecordId, "projectId": projectId})
	return count > 0, err
}

func (db *_AwardRecordDao) Get(ctx context.Context, projectId, memberUserId string, relateType uint32, relateId string) (*AwardRecordDbItem, error) {
	awardRecordId := db.genAwardRecordId(projectId, memberUserId, relateType, relateId)
	retItem := &AwardRecordDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": awardRecordId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_AwardRecordDao) Remove(ctx context.Context, projectId, memberUserId string, relateType uint32, relateId string) (bool, error) {
	awardRecordId := db.genAwardRecordId(projectId, memberUserId, relateType, relateId)
	result, err := db.mc.DeleteOne(ctx, bson.M{"_id": awardRecordId, "projectId": projectId})
	if err != nil {
		return false, err
	}
	return result.DeletedCount > 0, nil
}

func (db *_AwardRecordDao) CountByMember(ctx context.Context, projectId, memberUserId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "memberUserId": memberUserId})
	return uint32(count), err
}

func (db *_AwardRecordDao) ListByMember(ctx context.Context, projectId, memberUserId string, offset, limit int64) ([]*AwardRecordDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "memberUserId": memberUserId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*AwardRecordDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_AwardRecordDao) ListByRelate(ctx context.Context, projectId string, relateType uint32, relateId string) ([]*AwardRecordDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "relateType": relateType, "relateId": relateId})
	if err != nil {
		return nil, err
	}
	retList := []*AwardRecordDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
