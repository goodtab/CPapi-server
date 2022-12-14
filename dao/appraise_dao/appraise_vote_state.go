package appraise_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_appraise_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type AppraiseVoteStateDbItem struct {
	VoteId       string `bson:"_id"`
	ProjectId    string `bson:"projectId"`
	AppraiseId   string `bson:"appraiseId"`
	MemberUserId string `bson:"memberUserId"`
	HasVote      bool   `bson:"hasVote"`
	CreateTime   int64  `bson:"createTime"`
}

type _AppraiseVoteStateDao struct {
	mc *mongo.Collection
}

func newAppraiseVoteStateDao(db *mongo.Database) (*_AppraiseVoteStateDao, error) {
	mc := db.Collection(db_ns.DB_NS_APPRAISE + "vote_state")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"memberUserId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_AppraiseVoteStateDao{mc: mc}, nil
}

func (db *_AppraiseVoteStateDao) Insert(ctx context.Context, dbItem *AppraiseVoteStateDbItem) error {
	dbItem.VoteId = db.genVoteId(dbItem.ProjectId, dbItem.AppraiseId, dbItem.MemberUserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AppraiseVoteStateDao) genVoteId(projectId, appraiseId, userId string) string {
	return fmt.Sprintf("%s:%s:%s", projectId, appraiseId, userId)
}

func (db *_AppraiseVoteStateDao) Remove(ctx context.Context, projectId, appraiseId, userId string) error {
	voteId := db.genVoteId(projectId, appraiseId, userId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": voteId, "projectId": projectId, "memberUserId": userId})
	return err
}

func (db *_AppraiseVoteStateDao) Get(ctx context.Context, projectId, appraiseId, userId string) (*AppraiseVoteStateDbItem, error) {
	voteId := db.genVoteId(projectId, appraiseId, userId)
	retItem := &AppraiseVoteStateDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": voteId, "projectId": projectId, "memberUserId": userId}).Decode(retItem)
	return retItem, err
}

func (db *_AppraiseVoteStateDao) SetHasVote(ctx context.Context, projectId, appraiseId, userId string, voteFlag bool) error {
	voteId := db.genVoteId(projectId, appraiseId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": voteId, "projectId": projectId, "memberUserId": userId}, bson.M{"$set": bson.M{"hasVote": voteFlag}})
	return err
}

//列出用户已投票的评估
func (db *_AppraiseVoteStateDao) ListHasVoteAppraiseId(ctx context.Context, projectId, userId string, appraiseIdList []string) ([]string, error) {
	voteIdList := []string{}
	for _, appraiseId := range appraiseIdList {
		voteId := db.genVoteId(projectId, appraiseId, userId)
		voteIdList = append(voteIdList, voteId)
	}
	tmpList, err := db.mc.Distinct(ctx, "appraiseId", bson.M{"_id": bson.M{"$in": voteIdList}, "hasVote": true})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpValue := range tmpList {
		if tmpValue.(string) != "" {
			retList = append(retList, tmpValue.(string))
		}
	}
	return retList, nil
}

//计算用户的投票记录数量
func (db *_AppraiseVoteStateDao) CountByState(ctx context.Context, projectId, userId string, stateList []project_appraise_api.MY_VOTE_STATE) (uint32, error) {
	if len(stateList) == 0 {
		return 0, nil
	}
	hasVoteList := []bool{}
	for _, state := range stateList {
		if state == project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_DONE {
			hasVoteList = append(hasVoteList, true)
		} else if state == project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_UNDONE {
			hasVoteList = append(hasVoteList, false)
		}
	}
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "memberUserId": userId, "hasVote": bson.M{"$in": hasVoteList}})
	return uint32(count), err
}

//列出用户的投票状态
func (db *_AppraiseVoteStateDao) ListByState(ctx context.Context, projectId, userId string, stateList []project_appraise_api.MY_VOTE_STATE, offset, limit int64) ([]*AppraiseVoteStateDbItem, error) {
	if len(stateList) == 0 {
		return []*AppraiseVoteStateDbItem{}, nil
	}
	hasVoteList := []bool{}
	for _, state := range stateList {
		if state == project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_DONE {
			hasVoteList = append(hasVoteList, true)
		} else if state == project_appraise_api.MY_VOTE_STATE_MY_VOTE_STATE_UNDONE {
			hasVoteList = append(hasVoteList, false)
		}
	}
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "memberUserId": userId, "hasVote": bson.M{"$in": hasVoteList}},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*AppraiseVoteStateDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
