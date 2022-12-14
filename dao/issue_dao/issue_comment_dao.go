package issue_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_issue_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicCommentDbItem struct {
	RefCommentId string
}

type IssueCommentDbItem struct {
	CommentId    string             `bson:"_id"`
	ProjectId    string             `bson:"projectId"`
	IssueId      string             `bson:"issueId"`
	BasicComment BasicCommentDbItem `bson:"basicInfo"`
	SenderUserId string             `bson:"senderUserId"`
	SendTime     int64              `bson:"sendTime"`
}

func (item *IssueCommentDbItem) ToComment(msgContent, logoUri, displayName string) *project_issue_api.Comment {
	return &project_issue_api.Comment{
		CommentId: item.CommentId,
		ProjectId: item.ProjectId,
		BasicComment: &project_issue_api.BasicComment{
			RefCommentId: item.BasicComment.RefCommentId,
			CommentData:  msgContent,
		},
		SenderUserId:      item.SenderUserId,
		SendTime:          item.SendTime,
		SenderLogoUri:     logoUri,
		SenderDisplayName: displayName,
	}
}

type _IssueCommentDao struct {
	mc *mongo.Collection
}

func newIssueCommentDao(db *mongo.Database) (*_IssueCommentDao, error) {
	mc := db.Collection(db_ns.DB_NS_ISSUE + "comment")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"issueId", 1}, {"sendTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_IssueCommentDao{mc: mc}, nil
}

func (db *_IssueCommentDao) Insert(ctx context.Context, dbItem *IssueCommentDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_IssueCommentDao) Get(ctx context.Context, projectId, issueId, commentId string) (*IssueCommentDbItem, error) {
	retItem := &IssueCommentDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": commentId, "projectId": projectId, "issueId": issueId}).Decode(retItem)
	return retItem, err
}

func (db *_IssueCommentDao) Count(ctx context.Context, projectId, issueId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "issueId": issueId})
	return uint32(count), err
}

func (db *_IssueCommentDao) List(ctx context.Context, projectId, issueId string, offset, limit int64) ([]*IssueCommentDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "issueId": issueId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"sendTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*IssueCommentDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_IssueCommentDao) Exist(ctx context.Context, projectId, issueId, commentId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": commentId, "projectId": projectId, "issueId": issueId})
	return count > 0, err
}

func (db *_IssueCommentDao) Remove(ctx context.Context, projectId, issueId, commentId string) (uint32, error) {
	result, err := db.mc.DeleteOne(ctx, bson.M{"_id": commentId, "projectId": projectId, "issueId": issueId})
	if err != nil {
		return 0, err
	}
	return uint32(result.DeletedCount), nil
}
