//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_center_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_resource_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ResourceInfoDbItem struct {
	ResourceId   string `bson:"_id" json:"_id"`
	CateId       string `bson:"cateId" json:"cateId"`
	ResourceType uint32 `bson:"resourceType" json:"resourceType"`
	Title        string `bson:"title" json:"title"`
	LinkUrl      string `bson:"linkUrl" json:"linkUrl"`
	Weight       uint32 `bson:"weight" json:"weight"`
	CreateTime   int64  `bson:"createTime" json:"createTime"`
	UpdateTime   int64  `bson:"updateTime" json:"updateTime"`
}

func (item *ResourceInfoDbItem) ToResourceInfo() *skill_resource_api.ResourceInfo {
	return &skill_resource_api.ResourceInfo{
		ResourceId:   item.ResourceId,
		CateId:       item.CateId,
		ResourceType: skill_resource_api.RESOURCE_TYPE(item.ResourceType),
		Title:        item.Title,
		LinkUrl:      item.LinkUrl,
		Weight:       item.Weight,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
	}
}

type _ResourceDao struct {
	mc *mongo.Collection
}

func newResourceDao(db *mongo.Database) (*_ResourceDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_CENTER + "resource")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"cateId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ResourceDao{mc: mc}, nil
}

func (db *_ResourceDao) Insert(ctx context.Context, dbItem *ResourceInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ResourceDao) Exist(ctx context.Context, cateId, resourceId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"cateId": cateId, "_id": resourceId})
	return count > 0, err
}

func (db *_ResourceDao) Get(ctx context.Context, cateId, resourceId string) (*ResourceInfoDbItem, error) {
	retItem := &ResourceInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"cateId": cateId, "_id": resourceId}).Decode(retItem)
	return retItem, err
}

func (db *_ResourceDao) Remove(ctx context.Context, cateId, resourceId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"cateId": cateId, "_id": resourceId})
	return err
}

func (db *_ResourceDao) Count(ctx context.Context, cateId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"cateId": cateId})
	return uint32(count), err
}

func (db *_ResourceDao) List(ctx context.Context, cateId string) ([]*ResourceInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"cateId": cateId}, options.Find().SetSort(bson.D{{"weight", -1}, {"updateTime", -1}}))
	if err != nil {
		return nil, err
	}
	retList := []*ResourceInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ResourceDao) Update(ctx context.Context, cateId, resourceId string, resourceType uint32, title, linkUrl string, weight uint32, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": resourceId},
		bson.M{"$set": bson.M{
			"resourceType": resourceType,
			"title":        title,
			"linkUrl":      linkUrl,
			"weight":       weight,
			"updateTime":   updateTime,
		}})
	return err
}
