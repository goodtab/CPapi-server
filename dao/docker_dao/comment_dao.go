//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package docker_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/docker_template_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AppCommentDbItem struct {
	CommentId    string `bson:"_id"`
	AppId        string `bson:"appId"`
	CreateUserId string `bson:"createUserId"`
	CreateTime   int64  `bson:"createTime"`
	Comment      string `bson:"comment"`
}

func (item *AppCommentDbItem) ToAppComment() *docker_template_api.AppComment {
	return &docker_template_api.AppComment{
		CommentId:    item.CommentId,
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		Comment:      item.Comment,
	}
}

type _CommentDao struct {
	mc *mongo.Collection
}

func newCommentDao(db *mongo.Database) (*_CommentDao, error) {
	mc := db.Collection(db_ns.DB_NS_DOCKER + "comment")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"appId", 1}, {"createTime", -1}},
	})
	if err != nil {
		return nil, err
	}
	return &_CommentDao{mc: mc}, nil
}

func (db *_CommentDao) Insert(ctx context.Context, dbItem *AppCommentDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_CommentDao) Remove(ctx context.Context, appId, commentId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": commentId, "appId": appId})
	return err
}

func (db *_CommentDao) RemoveByApp(ctx context.Context, appId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"appId": appId})
	return err
}

func (db *_CommentDao) Get(ctx context.Context, appId, commentId string) (*AppCommentDbItem, error) {
	retItem := &AppCommentDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": commentId, "appId": appId}).Decode(retItem)
	return retItem, err
}

func (db *_CommentDao) Exist(ctx context.Context, appId, commentId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": commentId, "appId": appId})
	return count > 0, err
}

func (db *_CommentDao) Count(ctx context.Context, appId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"appId": appId})
	return uint32(count), err
}

func (db *_CommentDao) List(ctx context.Context, appId string, offset, limit int64) ([]*AppCommentDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"appId": appId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*AppCommentDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
