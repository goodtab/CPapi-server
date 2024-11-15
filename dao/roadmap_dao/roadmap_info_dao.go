//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type BasicRoadmapInfoDbItem struct {
	Title string `bson:"title"`
	Desc  string `bson:"desc"`
}

type RoadmapInfoDbItem struct {
	RoadmapId   string                 `bson:"_id"`
	BasicInfo   BasicRoadmapInfoDbItem `bson:"basicInfo"`
	OwnerType   uint32                 `bson:"ownerType"`
	PubState    bool                   `bson:"pubState"`
	OwnerUserId string                 `bson:"ownerUserId"`
	CreateTime  int64                  `bson:"createTime"`
	UpdateTime  int64                  `bson:"updateTime"`
}

func (item *RoadmapInfoDbItem) ToRoadmapInfo(userPerm *roadmap_api.UserPerm) *roadmap_api.RoadmapInfo {
	return &roadmap_api.RoadmapInfo{
		RoadmapId: item.RoadmapId,
		BasicInfo: &roadmap_api.BasicRoadmapInfo{
			Title: item.BasicInfo.Title,
			Desc:  item.BasicInfo.Desc,
		},
		OwnerType:   roadmap_api.ROADMAP_OWNER_TYPE(item.OwnerType),
		PubState:    item.PubState,
		OwnerUserId: item.OwnerUserId,
		CreateTime:  item.CreateTime,
		UpdateTime:  item.UpdateTime,
		UserPerm:    userPerm,
	}
}

type _RoadmapInfoDao struct {
	mc *mongo.Collection
}

func newRoadmapInfoDao(db *mongo.Database) (*_RoadmapInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROADMAP + "info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"ownerType", 1}, {"ownerUserId", 1}, {"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_RoadmapInfoDao{mc: mc}, nil
}
