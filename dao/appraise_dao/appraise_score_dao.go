package appraise_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type AppraiseScoreDbItem struct {
	ScoreId    string `bson:"_id"`
	ProjectId  string `bson:"projectId"`
	AppraiseId string `bson:"appraiseId"` //空字符串表示项目得分
	UserId     string `bson:"userId"`
	MinScore   uint32 `bson:"minScore"`
	MaxScore   uint32 `bson:"maxScore"`
	TotalScore uint32 `bson:"totalScore"`
	VoteCount  uint32 `bson:"voteCount"`
}

type _AppraiseScoreDao struct {
	mc *mongo.Collection
}

func newAppraiseScoreDao(db *mongo.Database) (*_AppraiseScoreDao, error) {
	mc := db.Collection(db_ns.DB_NS_APPRAISE + "score")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"appraiseId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_AppraiseScoreDao{mc: mc}, nil
}

func (db *_AppraiseScoreDao) Insert(ctx context.Context, dbItem *AppraiseScoreDbItem) error {
	dbItem.ScoreId = db.genScoreId(dbItem.ProjectId, dbItem.AppraiseId, dbItem.UserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AppraiseScoreDao) Exist(ctx context.Context, projectId, appraiseId, userId string) (bool, error) {
	scoreId := db.genScoreId(projectId, appraiseId, userId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": scoreId, "projectId": projectId})
	return count > 0, err
}

func (db *_AppraiseScoreDao) genScoreId(projectId, appraiseId, userId string) string {
	return fmt.Sprintf("%s:%s:%s", projectId, appraiseId, userId)
}

func (db *_AppraiseScoreDao) IncScore(ctx context.Context, projectId, appraiseId, userId string, score uint32) error {
	scoreId := db.genScoreId(projectId, appraiseId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scoreId, "projectId": projectId}, bson.M{"$inc": bson.M{"totalScore": score, "voteCount": 1}})
	return err
}

func (db *_AppraiseScoreDao) DecScore(ctx context.Context, projectId, appraiseId, userId string, score uint32) error {
	scoreId := db.genScoreId(projectId, appraiseId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scoreId, "projectId": projectId}, bson.M{"$inc": bson.M{"totalScore": int32(score) * -1, "voteCount": -1}})
	return err
}

func (db *_AppraiseScoreDao) UpdateMinScore(ctx context.Context, projectId, appraiseId, userId string, score uint32) error {
	scoreId := db.genScoreId(projectId, appraiseId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scoreId, "projectId": projectId, "minScore": bson.M{"$gt": score}}, bson.M{"$set": bson.M{"minScore": score}})
	return err
}

func (db *_AppraiseScoreDao) UpdateMaxScore(ctx context.Context, projectId, appraiseId, userId string, score uint32) error {
	scoreId := db.genScoreId(projectId, appraiseId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scoreId, "projectId": projectId, "maxScore": bson.M{"$lt": score}}, bson.M{"$set": bson.M{"maxScore": score}})
	return err
}

func (db *_AppraiseScoreDao) ListByUserId(ctx context.Context, projectId, appraiseId string, userIdList []string) ([]*AppraiseScoreDbItem, error) {
	scoreIdList := []string{}
	for _, userId := range userIdList {
		scoreId := db.genScoreId(projectId, appraiseId, userId)
		scoreIdList = append(scoreIdList, scoreId)
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": scoreIdList}, "projectId": projectId, "appraiseId": appraiseId},
		options.Find().SetSort(bson.M{"totalScore": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*AppraiseScoreDbItem{}
	err = cursor.All(ctx, &retList)
	if err != nil {
		return nil, err
	}
	return retList, err
}
