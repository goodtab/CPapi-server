package project_doc_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicCommentDbItem struct {
	RefCommentId string
}

type DocCommentDbItem struct {
	CommentId    string             `bson:"_id"`
	DocId        string             `bson:"docId"`
	ProjectId    string             `bson:"projectId"`
	BasicComment BasicCommentDbItem `bson:"basicInfo"`
	SenderUserId string             `bson:"senderUserId"`
	SendTime     int64              `bson:"sendTime"`
}

func (item *DocCommentDbItem) ToComment(msgContent, logoUri, displayName, docSpaceId string) *project_doc_api.Comment {
	return &project_doc_api.Comment{
		CommentId:  item.CommentId,
		ProjectId:  item.ProjectId,
		DocSpaceId: docSpaceId,
		DocId:      item.DocId,
		BasicComment: &project_doc_api.BasicComment{
			RefCommentId: item.BasicComment.RefCommentId,
			CommentData:  msgContent,
		},
		SenderUserId:      item.SenderUserId,
		SendTime:          item.SendTime,
		SenderLogoUri:     logoUri,
		SenderDisplayName: displayName,
	}
}

type _DocCommentDao struct {
	mc *mongo.Collection
}

func newDocCommentDao(db *mongo.Database) (*_DocCommentDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_DOC + "doc_comment")
	_, err := mc.InsertOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"docId", 1}, {"sendTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_DocCommentDao{mc: mc}, nil
}

func (db *_DocCommentDao) Insert(ctx context.Context, dbItem *DocCommentDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_DocCommentDao) Get(ctx context.Context, projectId, docId, commentId string) (*DocCommentDbItem, error) {
	retItem := &DocCommentDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": commentId, "projectId": projectId, "docId": docId}).Decode(retItem)
	return retItem, err
}

func (db *_DocCommentDao) Count(ctx context.Context, projectId, docId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "docId": docId})
	return uint32(count), err
}

func (db *_DocCommentDao) List(ctx context.Context, projectId, docId string, offset, limit int64) ([]*DocCommentDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "docId": docId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"sendTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*DocCommentDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_DocCommentDao) Exist(ctx context.Context, projectId, docId, commentId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": commentId, "projectId": projectId, "docId": docId})
	return count > 0, err
}

func (db *_DocCommentDao) Remove(ctx context.Context, projectId, docId, commentId string) (uint32, error) {
	result, err := db.mc.DeleteOne(ctx, bson.M{"_id": commentId, "projectId": projectId, "docId": docId})
	if err != nil {
		return 0, err
	}
	return uint32(result.DeletedCount), nil
}
