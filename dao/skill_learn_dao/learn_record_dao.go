package skill_learn_dao

import (
	"context"
	"fmt"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_learn_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type LearnRecordInfoDbItem struct {
	RecordId             string `bson:"_id"` //自动生成
	UserId               string `bson:"userId"`
	PointId              string `bson:"pointId"`
	LearnMaterialContent string `bson:"materialContent"`
	LearnMaterialLen     uint32 `bson:"materialLen"`
	MyLearnedContent     string `bson:"learnedContent"`
	MyLearnedLen         uint32 `bson:"learnedLen"`
	LearnHour            uint32 `bson:"learnHour"`
	VoteCount            uint32 `bson:"voteCount"`
	CreateTime           int64  `bson:"createTime"`
	UpdateTime           int64  `bson:"updateTime"`
}

func (item *LearnRecordInfoDbItem) ToLearnRecordInfo() *skill_learn_api.LearnRecordInfo {
	return &skill_learn_api.LearnRecordInfo{
		UserId:               item.UserId,
		PointId:              item.PointId,
		LearnMaterialContent: item.LearnMaterialContent,
		LearnMaterialLen:     item.LearnMaterialLen,
		MyLearnedContent:     item.MyLearnedContent,
		MyLearnedLen:         item.MyLearnedLen,
		LearnHour:            item.LearnHour,
		VoteCount:            item.VoteCount,
		CreateTime:           item.CreateTime,
		UpdateTime:           item.UpdateTime,
	}
}

type _LearnRecordDao struct {
	mc *mongo.Collection
}

func newLearnRecordDao(db *mongo.Database) (*_LearnRecordDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_LEARN + "record")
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

func (db *_LearnRecordDao) Exist(ctx context.Context, pointId, userId string) (bool, error) {
	recordId := db.GenRecordId(pointId, userId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": recordId})
	return count > 0, err
}

func (db *_LearnRecordDao) Get(ctx context.Context, pointId, userId string) (*LearnRecordInfoDbItem, error) {
	retItem := &LearnRecordInfoDbItem{}
	recordId := db.GenRecordId(pointId, userId)
	err := db.mc.FindOne(ctx, bson.M{"_id": recordId}).Decode(retItem)
	return retItem, err
}

func (db *_LearnRecordDao) ListById(ctx context.Context, recordIdList []string) ([]*LearnRecordInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": recordIdList}})
	if err != nil {
		return nil, err
	}
	tmpItemList := []*LearnRecordInfoDbItem{}
	err = cursor.All(ctx, &tmpItemList)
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

func (db *_LearnRecordDao) Update(ctx context.Context, pointId, userId, materialContent string, materialLen uint32, learnedContent string, learnedLen, learnHour uint32, updateTime int64) error {
	recordId := db.GenRecordId(pointId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": recordId},
		bson.M{"$set": bson.M{
			"materialContent": materialContent,
			"materialLen":     materialLen,
			"learnedContent":  learnedContent,
			"learnedLen":      learnedLen,
			"learnHour":       learnHour,
			"updateTime":      updateTime,
		}})
	return err
}

func (db *_LearnRecordDao) UpdateVoteCount(ctx context.Context, pointId, userId string, count uint32) error {
	recordId := db.GenRecordId(pointId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": recordId}, bson.M{"$set": bson.M{"voteCount": count}})
	return err
}
