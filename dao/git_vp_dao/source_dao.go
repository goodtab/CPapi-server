//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package git_vp_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/git_vp_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type GitVpSourceInfoDbItem struct {
	GitVpSourceId string `bson:"_id"`
	Weight        uint32 `bson:"weight"`
	Secret        string `bson:"secret"`
}

func (item *GitVpSourceInfoDbItem) ToGitVpSourceInfo() *git_vp_api.GitVpSourceInfo {
	return &git_vp_api.GitVpSourceInfo{
		GitVpSourceId: item.GitVpSourceId,
		Weight:        item.Weight,
	}
}

type _SourceDao struct {
	mc *mongo.Collection
}

func newSourceDao(db *mongo.Database) (*_SourceDao, error) {
	mc := db.Collection(db_ns.DB_NS_GIT_VP + "source")
	return &_SourceDao{mc: mc}, nil
}

func (db *_SourceDao) Insert(ctx context.Context, dbItem *GitVpSourceInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_SourceDao) Exist(ctx context.Context, gitVpSourceId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": gitVpSourceId})
	return count > 0, err
}

func (db *_SourceDao) Get(ctx context.Context, gitVpSourceId string) (*GitVpSourceInfoDbItem, error) {
	retItem := &GitVpSourceInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": gitVpSourceId}).Decode(retItem)
	return retItem, err
}

func (db *_SourceDao) List(ctx context.Context) ([]*GitVpSourceInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{"weight", -1}}))
	if err != nil {
		return nil, err
	}
	retList := []*GitVpSourceInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_SourceDao) Remove(ctx context.Context, gitVpSourceId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": gitVpSourceId})
	return err
}

func (db *_SourceDao) UpdateWeight(ctx context.Context, gitVpSourceId string, weight uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": gitVpSourceId}, bson.M{"$set": bson.M{"weight": weight}})
	return err
}

func (db *_SourceDao) UpdateSecret(ctx context.Context, gitVpSourceId, secret string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": gitVpSourceId}, bson.M{"$set": bson.M{"secret": secret}})
	return err
}
