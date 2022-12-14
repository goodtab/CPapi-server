package appraise_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type UserScoreDbItem struct {
	UserId     string `bson:"_id"`
	TotalScore uint32 `bson:"totalScore"`
	VoteCount  uint32 `bson:"voteCount"`
}

type _UserScoreDao struct {
	mc *mongo.Collection
}

func newUserScoreDao(db *mongo.Database) (*_UserScoreDao, error) {
	mc := db.Collection(db_ns.DB_NS_APPRAISE + "user_score")
	return &_UserScoreDao{mc: mc}, nil
}

func (db *_UserScoreDao) Insert(ctx context.Context, dbItem *UserScoreDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserScoreDao) IncScore(ctx context.Context, userId string, score uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": userId}, bson.M{"$inc": bson.M{"totalScore": score, "voteCount": 1}})
	return err
}

func (db *_UserScoreDao) DecScore(ctx context.Context, userId string, score uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": userId}, bson.M{"$inc": bson.M{"totalScore": int32(score) * -1, "voteCount": -1}})
	return err
}

func (db *_UserScoreDao) Exist(ctx context.Context, userId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": userId})
	return count > 0, err
}

func (db *_UserScoreDao) Get(ctx context.Context, userId string) (*UserScoreDbItem, error) {
	retItem := &UserScoreDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": userId}).Decode(retItem)
	return retItem, err
}

func (db *_UserScoreDao) ListById(ctx context.Context, userIdList []string) ([]*UserScoreDbItem, error) {
	if len(userIdList) == 0 {
		return []*UserScoreDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": userIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*UserScoreDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
