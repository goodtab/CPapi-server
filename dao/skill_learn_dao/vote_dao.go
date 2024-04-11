package skill_learn_dao

import (
	"context"
	"fmt"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type VoteDbItem struct {
	VoteId      string `bson:"_id"` //自动生成
	PointId     string `bson:"pointId"`
	LearnUserId string `bson:"learnUserId"`
	VoteUserId  string `bson:"voteUserId"`
	TimeStamp   int64  `bson:"timeStamp"`
}

type _VotedDao struct {
	mc *mongo.Collection
}

func newVotedDao(db *mongo.Database) (*_VotedDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_LEARN + "vote")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"pointId", 1}, {"learnUserId", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"pointId", 1}, {"voteUserId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_VotedDao{mc: mc}, nil
}

func (db *_VotedDao) Insert(ctx context.Context, dbItem *VoteDbItem) error {
	dbItem.VoteId = db.genVoteId(dbItem.PointId, dbItem.LearnUserId, dbItem.VoteUserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_VotedDao) genVoteId(pointId, learnUserId, voteUserId string) string {
	return fmt.Sprintf("%s:%s:%s", pointId, learnUserId, voteUserId)
}

func (db *_VotedDao) Exist(ctx context.Context, pointId, learnUserId, voteUserId string) (bool, error) {
	voteId := db.genVoteId(pointId, learnUserId, voteUserId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": voteId})
	return count > 0, err
}

func (db *_VotedDao) Remove(ctx context.Context, pointId, learnUserId, voteUserId string) error {
	voteId := db.genVoteId(pointId, learnUserId, voteUserId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": voteId})
	return err
}

func (db *_VotedDao) RemoveByPoint(ctx context.Context, pointId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"pointId": pointId})
	return err
}

func (db *_VotedDao) RemoveByLearnUser(ctx context.Context, pointId, learnUserId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"pointId": pointId, "learnUserId": learnUserId})
	return err
}

func (db *_VotedDao) CountByLearnUser(ctx context.Context, pointId, learnUserId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"pointId": pointId, "learnUserId": learnUserId})
	return uint32(count), err
}

func (db *_VotedDao) DistinctByVoteUser(ctx context.Context, pointId, voteUserId string) ([]string, error) {
	tmpItemList, err := db.mc.Distinct(ctx, "learnUserId", bson.M{"pointId": pointId, "voteUserId": voteUserId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpItem := range tmpItemList {
		retList = append(retList, tmpItem.(string))
	}
	return retList, nil
}
