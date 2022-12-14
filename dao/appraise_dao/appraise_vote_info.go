package appraise_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type VoteItemDbItem struct {
	TargetUserId string `bson:"targetUserId"`
	Score        uint32 `bson:"score"`
}

type VoteInfoDbItem struct {
	VoteId     string           `bson:"_id"`
	AppraiseId string           `bson:"appraiseId"`
	UserId     string           `bson:"userId"`
	Draft      bool             `bson:"draft"`
	ItemList   []VoteItemDbItem `bson:"itemList"`
}

type _AppraiseVoteDao struct {
	mc *mongo.Collection
}

func newAppraiseVoteDao(db *mongo.Database) (*_AppraiseVoteDao, error) {
	mc := db.Collection(db_ns.DB_NS_APPRAISE + "vote_info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"appraiseId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_AppraiseVoteDao{mc: mc}, nil
}

func (db *_AppraiseVoteDao) Set(ctx context.Context, dbItem *VoteInfoDbItem) error {
	dbItem.VoteId = db.genVoteId(dbItem.AppraiseId, dbItem.UserId, dbItem.Draft)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.VoteId}, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_AppraiseVoteDao) genVoteId(appraiseId, userId string, draft bool) string {
	draftValue := 0
	if draft {
		draftValue = 1
	}
	return fmt.Sprintf("%s:%s:%d", appraiseId, userId, draftValue)
}

func (db *_AppraiseVoteDao) Exist(ctx context.Context, appraiseId, userId string, draft bool) (bool, error) {
	voteId := db.genVoteId(appraiseId, userId, draft)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": voteId})
	return count > 0, err
}

func (db *_AppraiseVoteDao) Get(ctx context.Context, appraiseId, userId string, draft bool) (*VoteInfoDbItem, error) {
	voteId := db.genVoteId(appraiseId, userId, draft)
	retItem := &VoteInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": voteId}).Decode(retItem)
	return retItem, err
}

func (db *_AppraiseVoteDao) Remove(ctx context.Context, appraiseId, userId string, draft bool) error {
	voteId := db.genVoteId(appraiseId, userId, draft)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": voteId})
	return err
}

func (db *_AppraiseVoteDao) ListByAppraise(ctx context.Context, appraiseId string, draft bool) ([]*VoteInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"appraiseId": appraiseId, "draft": draft})
	if err != nil {
		return nil, err
	}
	retList := []*VoteInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
