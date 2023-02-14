package requirement_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_requirement_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicCommentDbItem struct {
	RefCommentId string
}

type CommentDbItem struct {
	CommentId     string             `bson:"_id"`
	ProjectId     string             `bson:"projectId"`
	RequirementId string             `bson:"requirementId"`
	BasicComment  BasicCommentDbItem `bson:"basicInfo"`
	SenderUserId  string             `bson:"senderUserId"`
	SendTime      int64              `bson:"sendTime"`
}

func (item *CommentDbItem) ToComment(msgContent, logoUri, displayName string) *project_requirement_api.Comment {
	return &project_requirement_api.Comment{
		CommentId: item.CommentId,
		ProjectId: item.ProjectId,
		BasicComment: &project_requirement_api.BasicComment{
			RefCommentId: item.BasicComment.RefCommentId,
			CommentData:  msgContent,
		},
		SenderUserId:      item.SenderUserId,
		SendTime:          item.SendTime,
		SenderLogoUri:     logoUri,
		SenderDisplayName: displayName,
	}
}

type _CommentDao struct {
	mc *mongo.Collection
}

func newCommentDao(db *mongo.Database) (*_CommentDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_REQUIRE_MENT + "comment")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"requirementId", 1}, {"sendTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_CommentDao{mc: mc}, nil
}

func (db *_CommentDao) Insert(ctx context.Context, dbItem *CommentDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_CommentDao) Get(ctx context.Context, projectId, requirementId, commentId string) (*CommentDbItem, error) {
	retItem := &CommentDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": commentId, "projectId": projectId, "requirementId": requirementId}).Decode(retItem)
	return retItem, err
}

func (db *_CommentDao) Count(ctx context.Context, projectId, requirementId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "requirementId": requirementId})
	return uint32(count), err
}

func (db *_CommentDao) List(ctx context.Context, projectId, requirementId string, offset, limit int64) ([]*CommentDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "requirementId": requirementId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"sendTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*CommentDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_CommentDao) Exist(ctx context.Context, projectId, requirementId, commentId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": commentId, "projectId": projectId, "requirementId": requirementId})
	return count > 0, err
}

func (db *_CommentDao) Remove(ctx context.Context, projectId, requirementId, commentId string) (uint32, error) {
	result, err := db.mc.DeleteOne(ctx, bson.M{"_id": commentId, "projectId": projectId, "requirementId": requirementId})
	if err != nil {
		return 0, err
	}
	return uint32(result.DeletedCount), nil
}
