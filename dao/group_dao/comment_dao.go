package group_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/group_post_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CommentInfoDbItem struct {
	CommentId    string `bson:"_id"`
	PostId       string `bson:"postId"`
	Content      string `bson:"content"`
	CreateUserId string `bson:"createUserId"`
	CreateTime   int64  `bson:"createTime"`
	UpdateUserId string `bson:"updateUserId"`
	UpdateTime   int64  `bson:"updateTime"`
}

func (item *CommentInfoDbItem) ToCommentInfo() *group_post_api.CommentInfo {
	return &group_post_api.CommentInfo{
		CommentId:    item.CommentId,
		Content:      item.Content,
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		UpdateUserId: item.UpdateUserId,
		UpdateTime:   item.UpdateTime,
	}
}

type _CommentDao struct {
	mc *mongo.Collection
}

func newCommentDao(db *mongo.Database) (*_CommentDao, error) {
	mc := db.Collection(db_ns.DB_NS_GROUP + "comment")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"postId", 1}, {"createTime", -1}},
	})
	if err != nil {
		return nil, err
	}
	return &_CommentDao{mc: mc}, nil
}

func (db *_CommentDao) Insert(ctx context.Context, dbItem *CommentInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_CommentDao) Exist(ctx context.Context, commentId, postId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": commentId, "postId": postId})
	return count > 0, err
}

func (db *_CommentDao) Remove(ctx context.Context, commentId, postId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": commentId, "postId": postId})
	return err
}

func (db *_CommentDao) RemoveByPost(ctx context.Context, postId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"postId": postId})
	return err
}

func (db *_CommentDao) Get(ctx context.Context, commentId, postId string) (*CommentInfoDbItem, error) {
	retItem := &CommentInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": commentId, "postId": postId}).Decode(retItem)
	return retItem, err
}

func (db *_CommentDao) Count(ctx context.Context, postId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"postId": postId})
	return uint32(count), err
}

func (db *_CommentDao) List(ctx context.Context, postId string, offset, limit int64) ([]*CommentInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"postId": postId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*CommentInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_CommentDao) UpdateContent(ctx context.Context, commentId, postId, content, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": commentId, "postId": postId}, bson.M{"$set": bson.M{
		"content":      content,
		"updateUserId": updateUserId,
		"updateTime":   updateTime,
	}})
	return err
}
