package skill_center_dao

import (
	"context"
	"fmt"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_center_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type LearnRecordInfoDbItem struct {
	RecordId             string `bson:"_id"` //自动生成
	UserId               string `bson:"userId"`
	PointId              string `bson:"pointId"`
	LearnMaterialContent string `bson:"materialContent"`
	MyLearnedContent     string `bson:"learnedContent"`
	LearnHour            uint32 `bson:"learnHour"`
	CreateTime           int64  `bson:"createTime"`
	UpdateTime           int64  `bson:"updateTime"`
}

func (item *LearnRecordInfoDbItem) ToLearnRecordInfo() *skill_center_api.LearnRecordInfo {
	return &skill_center_api.LearnRecordInfo{
		UserId:               item.UserId,
		PointId:              item.PointId,
		LearnMaterialContent: item.LearnMaterialContent,
		MyLearnedContent:     item.MyLearnedContent,
		LearnHour:            item.LearnHour,
		CreateTime:           item.CreateTime,
		UpdateTime:           item.UpdateTime,
	}
}

type _LearnRecordDao struct {
	mc *mongo.Collection
}

func newLearnRecordDao(db *mongo.Database) (*_LearnRecordDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_CENTER + "learn_record")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"pointId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_LearnRecordDao{mc: mc}, nil
}

func (db *_LearnRecordDao) Insert(ctx context.Context, dbItem *LearnRecordInfoDbItem) error {
	dbItem.RecordId = db.GenRecordId(dbItem.PointId, dbItem.UserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_LearnRecordDao) GenRecordId(pointId, userId string) string {
	return fmt.Sprintf("%s:%s", pointId, userId)
}

func (db *_LearnRecordDao) ListById(ctx context.Context, recordIdList []string) ([]*LearnRecordInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": recordIdList}})
	if err != nil {
		return nil, err
	}
	tmpItemList := []*LearnRecordInfoDbItem{}
	err = cursor.All(ctx, tmpItemList)
	if err != nil {
		return nil, err
	}
	tmpItemMap := map[string]*LearnRecordInfoDbItem{}
	for _, tmpItem := range tmpItemList {
		tmpItemMap[tmpItem.RecordId] = tmpItem
	}

	retList := []*LearnRecordInfoDbItem{}
	for _, recordId := range recordIdList {
		tmpItem, ok := tmpItemMap[recordId]
		if ok {
			retList = append(retList, tmpItem)
		}
	}
	return retList, nil
}

func (db *_LearnRecordDao) Remove(ctx context.Context, pointId, userId string) error {
	recordId := db.GenRecordId(pointId, userId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": recordId})
	return err
}

func (db *_LearnRecordDao) RemoveByPoint(ctx context.Context, pointId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"pointId": pointId})
	return err
}
