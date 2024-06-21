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

type GitVpInfoDbItem struct {
	WebUrl        string `bson:"_id"`
	GitVpSourceId string `bson:"gitVpSourceId"`
	LogoUrl       string `bson:"logoUrl"`
	Name          string `bson:"name"`
	Desc          string `bson:"desc"`
	GitSshUrl     string `bson:"gitSshUrl"`
	GitHttpUrl    string `bson:"gitHttpUrl"`
	SiteUrl       string `bson:"siteUrl"`
	WatchCount    uint32 `bson:"watchCount"`
	StarCount     uint32 `bson:"starCount"`
	ForkCount     uint32 `bson:"forkCount"`
	BranchCount   uint32 `bson:"branchCount"`
	TagCount      uint32 `bson:"tagCount"`
	ReleaseCount  uint32 `bson:"releaseCount"`
	CommitCount   uint32 `bson:"commitCount"`
	TimeStamp     int64  `bson:"timeStamp"`
}

func (item *GitVpInfoDbItem) ToGitVpInfo() *git_vp_api.GitVpInfo {
	return &git_vp_api.GitVpInfo{
		WebUrl:       item.WebUrl,
		LogoUrl:      item.LogoUrl,
		Name:         item.Name,
		Desc:         item.Desc,
		GitSshUrl:    item.GitSshUrl,
		GitHttpUrl:   item.GitHttpUrl,
		SiteUrl:      item.SiteUrl,
		WatchCount:   item.WatchCount,
		StarCount:    item.StarCount,
		ForkCount:    item.ForkCount,
		BranchCount:  item.BranchCount,
		TagCount:     item.TagCount,
		ReleaseCount: item.ReleaseCount,
		CommitCount:  item.CommitCount,
		TimeStamp:    item.TimeStamp,
	}
}

type _RecordDao struct {
	mc *mongo.Collection
}

func newRecordDao(db *mongo.Database) (*_RecordDao, error) {
	mc := db.Collection(db_ns.DB_NS_GIT_VP + "record")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"gitVpSourceId", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"gitVpSourceId", 1}, {"watchCount", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"gitVpSourceId", 1}, {"starCount", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"gitVpSourceId", 1}, {"forkCount", 1}, {"timeStamp", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_RecordDao{mc: mc}, nil
}

func (db *_RecordDao) Upsert(ctx context.Context, dbItem *GitVpInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.WebUrl}, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_RecordDao) Count(ctx context.Context, gitVpSourceId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"gitVpSourceId": gitVpSourceId})
	return uint32(count), err
}

func (db *_RecordDao) List(ctx context.Context, gitVpSourceId string, sortBy git_vp_api.VP_SORT_BY, offset, limit int64) ([]*GitVpInfoDbItem, error) {
	sortFlag := bson.D{{"timeStamp", 1}}
	if sortBy == git_vp_api.VP_SORT_BY_VP_SORT_BY_WATCH_COUNT {
		sortFlag = bson.D{{"watchCount", -1}, {"timeStamp", 1}}
	} else if sortBy == git_vp_api.VP_SORT_BY_VP_SORT_BY_STAR_COUNT {
		sortFlag = bson.D{{"starCount", -1}, {"timeStamp", 1}}
	} else if sortBy == git_vp_api.VP_SORT_BY_VP_SORT_BY_FORK_COUNT {
		sortFlag = bson.D{{"forkCount", -1}, {"timeStamp", 1}}
	}

	cursor, err := db.mc.Find(ctx, bson.M{"gitVpSourceId": gitVpSourceId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(sortFlag))
	if err != nil {
		return nil, err
	}

	retList := []*GitVpInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RecordDao) Exist(ctx context.Context, webUrl, gitVpSourceId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": webUrl, "gitVpSourceId": gitVpSourceId})
	return count > 0, err
}

func (db *_RecordDao) Remove(ctx context.Context, webUrl, gitVpSourceId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": webUrl, "gitVpSourceId": gitVpSourceId})
	return err
}

func (db *_RecordDao) RemoveBySource(ctx context.Context, gitVpSourceId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"gitVpSourceId": gitVpSourceId})
	return err
}
