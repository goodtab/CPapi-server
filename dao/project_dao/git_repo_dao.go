//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_git_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type BasicGitRepoInfoDbItem struct {
	Name   string `bson:"name"`
	GitUrl string `bson:"gitUrl"`
}

type GitRepoInfoDbItem struct {
	GitRepoId  string                 `bson:"_id"`
	ProjectId  string                 `bson:"projectId"`
	BasicInfo  BasicGitRepoInfoDbItem `bson:"basicInfo"`
	CreateTime int64                  `bson:"createTime"`
	UpdateTime int64                  `bson:"updateTime"`
}

func (item *GitRepoInfoDbItem) ToGitRepoInfo() *project_git_api.GitRepoInfo {
	return &project_git_api.GitRepoInfo{
		GitRepoId: item.GitRepoId,
		BasicInfo: &project_git_api.BasicGitRepoInfo{
			Name:   item.BasicInfo.Name,
			GitUrl: item.BasicInfo.GitUrl,
		},
		CreateTime: item.CreateTime,
		UpdateTime: item.UpdateTime,
	}
}

type _GitRepoDao struct {
	mc *mongo.Collection
}

func newGitRepoDao(db *mongo.Database) (*_GitRepoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT + "git_repo")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_GitRepoDao{mc: mc}, nil
}

func (db *_GitRepoDao) Insert(ctx context.Context, dbItem *GitRepoInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_GitRepoDao) Exist(ctx context.Context, projectId, gitRepoId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": gitRepoId, "projectId": projectId})
	return count > 0, err
}

func (db *_GitRepoDao) Get(ctx context.Context, projectId, gitRepoId string) (*GitRepoInfoDbItem, error) {
	retItem := &GitRepoInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": gitRepoId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_GitRepoDao) Remove(ctx context.Context, projectId, gitRepoId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": gitRepoId, "projectId": projectId})
	return err
}

func (db *_GitRepoDao) List(ctx context.Context, projectId string) ([]*GitRepoInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSort(bson.M{"createTime": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*GitRepoInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_GitRepoDao) Update(ctx context.Context, projectId, gitRepoId string, dbItem *BasicGitRepoInfoDbItem, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": gitRepoId, "projectId": projectId},
		bson.M{"$set": bson.M{
			"basicInfo":  dbItem,
			"updateTime": updateTime,
		}})
	return err
}
