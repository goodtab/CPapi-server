package issue_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type IssueWatchInfo struct {
	WatchId   string `bson:"_id"`
	ProjectId string `bson:"projectId"`
	IssueType int32  `bson:"issueType"`
	IssueId   string `bson:"issueId"`
	UserId    string `bson:"userId"`
}

type _IssueWatchDao struct {
	mc *mongo.Collection
}

func newIssueWatchDao(db *mongo.Database) (*_IssueWatchDao, error) {
	mc := db.Collection(db_ns.DB_NS_ISSUE + "watch")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"issueId", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"userId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_IssueWatchDao{mc: mc}, nil
}

func (db *_IssueWatchDao) Insert(ctx context.Context, dbItem *IssueWatchInfo) error {
	dbItem.WatchId = db.genWatchId(dbItem.ProjectId, dbItem.IssueId, dbItem.UserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_IssueWatchDao) genWatchId(projectId, issueId, userId string) string {
	return fmt.Sprintf("%s:%s:%s", projectId, issueId, userId)
}

func (db *_IssueWatchDao) Exist(ctx context.Context, projectId, issueId, userId string) (bool, error) {
	watchId := db.genWatchId(projectId, issueId, userId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": watchId, "projectId": projectId})
	return count > 0, err
}

func (db *_IssueWatchDao) Remove(ctx context.Context, projectId, issueId, userId string) error {
	watchId := db.genWatchId(projectId, issueId, userId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": watchId, "projectId": projectId})
	return err
}

func (db *_IssueWatchDao) RemoveByIssue(ctx context.Context, projectId, issueId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "issueId": issueId})
	return err
}

func (db *_IssueWatchDao) RemoveByUser(ctx context.Context, projectId, userId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "userId": userId})
	return err
}

func (db *_IssueWatchDao) DistinctByUser(ctx context.Context, projectId, userId string) ([]string, error) {
	tmpIdList, err := db.mc.Distinct(ctx, "issueId", bson.M{"projectId": projectId, "userId": userId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpId := range tmpIdList {
		retList = append(retList, tmpId.(string))
	}
	return retList, nil
}

func (db *_IssueWatchDao) DistinctByIssue(ctx context.Context, projectId, issueId string) ([]string, error) {
	tmpIdList, err := db.mc.Distinct(ctx, "userId", bson.M{"projectId": projectId, "issueId": issueId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpId := range tmpIdList {
		retList = append(retList, tmpId.(string))
	}
	return retList, nil
}

func (db *_IssueWatchDao) ListByIssue(ctx context.Context, projectId string, issueIdList []string) ([]*IssueWatchInfo, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "issueId": bson.M{"$in": issueIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*IssueWatchInfo{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
