package test_case_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ContentDbItem struct {
	EntryId      string `bson:"_id"`
	ProjectId    string `bson:"projectId"`
	Content      string `bson:"content"`
	CreateTime   int64  `bson:"createTime"`
	CreateUserId string `bson:"createUserId"`
	UpdateTime   int64  `bson:"updateTime"`
	UpdateUserId string `bson:"updateUserId"`
}

func (item *ContentDbItem) ToEntryContent() *project_test_case_api.EntryContent {
	return &project_test_case_api.EntryContent{
		EntryId:      item.EntryId,
		ProjectId:    item.ProjectId,
		Content:      item.Content,
		CreateTime:   item.CreateTime,
		CreateUserId: item.CreateUserId,
		UpdateTime:   item.UpdateTime,
		UpdateUserId: item.UpdateUserId,
	}
}

type _ContentDao struct {
	mc *mongo.Collection
}

func newContentDao(db *mongo.Database) (*_ContentDao, error) {
	mc := db.Collection(db_ns.DB_NS_TEST_CASE + "content")
	return &_ContentDao{mc: mc}, nil
}

func (db *_ContentDao) Insert(ctx context.Context, dbItem *ContentDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ContentDao) UpdateContent(ctx context.Context, projectId, entryId, content string, nowTime int64, updateUserId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": entryId, "projectId": projectId},
		bson.M{"$set": bson.M{"content": content, "updateTime": nowTime, "updateUserId": updateUserId}})
	return err
}

func (db *_ContentDao) Exist(ctx context.Context, projectId, entryId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": entryId, "projectId": projectId})
	return count > 0, err
}

func (db *_ContentDao) Get(ctx context.Context, projectId, entryId string) (*ContentDbItem, error) {
	retItem := &ContentDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": entryId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_ContentDao) Remove(ctx context.Context, projectId, entryId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": entryId, "projectId": projectId})
	return err
}
