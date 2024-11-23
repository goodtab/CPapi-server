//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_link_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type BasicRoadmapLinkInfoDbItem struct {
	LinkType uint32 `bson:"linkType"`
	Title    string `bson:"title"`
	Url      string `bson:"url"`
}

type RoadmapLinkInfoDbItem struct {
	LinkId      string                     `bson:"_id"`
	BasicInfo   BasicRoadmapLinkInfoDbItem `bson:"basicInfo"`
	RoadmapId   string                     `bson:"roadmapId"`
	NodeId      string                     `bson:"nodeId"`
	TimeStamp   int64                      `bson:"timeStamp"`
	LinkState   uint32                     `bson:"linkState"`
	AccessCount uint32                     `bson:"accessCount"`
	OwnerUserId string                     `bson:"ownerUserId"`
}

func (item *RoadmapLinkInfoDbItem) ToRoadmapLinkInfo() *roadmap_link_api.RoadmapLinkInfo {
	return &roadmap_link_api.RoadmapLinkInfo{
		LinkId: item.LinkId,
		BasicInfo: &roadmap_link_api.BasicRoadmapLinkInfo{
			LinkType: roadmap_link_api.ROADMAP_LINK_TYPE(item.BasicInfo.LinkType),
			Title:    item.BasicInfo.Title,
			Url:      item.BasicInfo.Url,
		},
		RoadmapId:   item.RoadmapId,
		NodeId:      item.NodeId,
		TimeStamp:   item.TimeStamp,
		LinkState:   roadmap_link_api.ROADMAP_LINK_STATE(item.LinkState),
		AccessCount: item.AccessCount,
		OwnerUserId: item.OwnerUserId,
	}
}

type ListLinkParam struct {
	FilterByRoadmapId bool
	RoadmapId         string
	FilterByNodeId    bool
	NodeId            string
	FilterByLinkState bool
	LinkState         roadmap_link_api.ROADMAP_LINK_STATE
}

func genListQuery(listParam *ListLinkParam) bson.M {
	query := bson.M{}
	if listParam.FilterByRoadmapId {
		query["roadmapId"] = listParam.RoadmapId
	}
	if listParam.FilterByNodeId {
		query["nodeId"] = listParam.NodeId
	}
	if listParam.FilterByLinkState {
		query["linkState"] = uint32(listParam.LinkState)
	}
	return query
}

type _RoadmapLinkDao struct {
	mc *mongo.Collection
}

func newRoadmapLinkDao(db *mongo.Database) (*_RoadmapLinkDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROADMAP + "roadmap_link")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"roadmapId", 1}, {"nodeId", 1}, {"linkState", 1}, {"accessCount", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"roadmapId", 1}, {"linkState", 1}, {"timeStamp", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_RoadmapLinkDao{mc: mc}, nil
}

func (db *_RoadmapLinkDao) Insert(ctx context.Context, dbItem *RoadmapLinkInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RoadmapLinkDao) Exist(ctx context.Context, linkId, roadmapId, nodeId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId})
	return count > 0, err
}

func (db *_RoadmapLinkDao) Get(ctx context.Context, linkId, roadmapId, nodeId string) (*RoadmapLinkInfoDbItem, error) {
	retItem := &RoadmapLinkInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId}).Decode(retItem)
	return retItem, err
}

func (db *_RoadmapLinkDao) Remove(ctx context.Context, linkId, roadmapId, nodeId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId})
	return err
}

func (db *_RoadmapLinkDao) RemoveByRoadmap(ctx context.Context, roadmapId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"roadmapId": roadmapId})
	return err
}

func (db *_RoadmapLinkDao) RemoveByNode(ctx context.Context, roadmapId, nodeId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"roadmapId": roadmapId, "nodeId": nodeId})
	return err
}

func (db *_RoadmapLinkDao) Count(ctx context.Context, listParam *ListLinkParam) (uint32, error) {
	query := genListQuery(listParam)
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_RoadmapLinkDao) List(ctx context.Context, listParam *ListLinkParam, offset, limit int64, sortByAccesscount bool) ([]*RoadmapLinkInfoDbItem, error) {
	query := genListQuery(listParam)
	sort := bson.D{{"timeStamp", -1}}
	if sortByAccesscount {
		sort = bson.D{{"accessCount", 1}, {"timeStamp", -1}}
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(sort))
	if err != nil {
		return nil, err
	}
	retList := []*RoadmapLinkInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RoadmapLinkDao) IncAccessCount(ctx context.Context, linkId, roadmapId, nodeId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId}, bson.M{"$inc": bson.M{"accessCount": 1}})
	return err
}

func (db *_RoadmapLinkDao) UpdateLinkState(ctx context.Context, linkId, roadmapId, nodeId string, linkState uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId}, bson.M{"$set": bson.M{"linkState": linkState}})
	return err
}

type _UserLinkDao struct {
	mc *mongo.Collection
}

func newUserLinkDao(db *mongo.Database) (*_UserLinkDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROADMAP + "user_link")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"ownerUserId", 1}, {"roadmapId", 1}, {"nodeId", 1}, {"linkState", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"ownerUserId", 1}, {"linkState", 1}, {"timeStamp", 1}},
		},
		{
			Keys: bson.D{{"roadmapId", 1}, {"nodeId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_UserLinkDao{mc: mc}, nil
}

func (db *_UserLinkDao) Insert(ctx context.Context, dbItem *RoadmapLinkInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserLinkDao) Exist(ctx context.Context, linkId, roadmapId, nodeId, ownerUserId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId, "ownerUserId": ownerUserId})
	return count > 0, err
}

func (db *_UserLinkDao) Get(ctx context.Context, linkId, roadmapId, nodeId, ownerUserId string) (*RoadmapLinkInfoDbItem, error) {
	retItem := &RoadmapLinkInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId, "ownerUserId": ownerUserId}).Decode(retItem)
	return retItem, err
}

func (db *_UserLinkDao) Remove(ctx context.Context, linkId, roadmapId, nodeId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId})
	return err
}

func (db *_UserLinkDao) RemoveByRoadmap(ctx context.Context, roadmapId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"roadmapId": roadmapId})
	return err
}

func (db *_UserLinkDao) RemoveByNode(ctx context.Context, roadmapId, nodeId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"roadmapId": roadmapId, "nodeId": nodeId})
	return err
}

func (db *_UserLinkDao) Count(ctx context.Context, listParam *ListLinkParam, ownerUserId string) (uint32, error) {
	query := genListQuery(listParam)
	query["ownerUserId"] = ownerUserId
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_UserLinkDao) List(ctx context.Context, listParam *ListLinkParam, ownerUserId string, offset, limit int64) ([]*RoadmapLinkInfoDbItem, error) {
	query := genListQuery(listParam)
	query["ownerUserId"] = ownerUserId
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*RoadmapLinkInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_UserLinkDao) IncAccessCount(ctx context.Context, linkId, roadmapId, nodeId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId}, bson.M{"$inc": bson.M{"accessCount": 1}})
	return err
}

func (db *_UserLinkDao) UpdateLinkState(ctx context.Context, linkId, roadmapId, nodeId string, linkState uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": linkId, "roadmapId": roadmapId, "nodeId": nodeId}, bson.M{"$set": bson.M{"linkState": linkState}})
	return err
}
