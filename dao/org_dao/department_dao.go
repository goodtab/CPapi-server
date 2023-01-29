package org_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/org_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type DepartMentInfoDbItem struct {
	DepartMentId       string `bson:"_id"`
	Name               string `bson:"name"`
	ParentDepartMentId string `bson:"parentId"`
	UserCount          uint32 `bson:"userCount"`
	SubDepartMentCount uint32 `bson:"subDepartMentCount"`
}

func (item *DepartMentInfoDbItem) ToDepartMentInfo() *org_api.DepartMentInfo {
	return &org_api.DepartMentInfo{
		DepartMentId:       item.DepartMentId,
		Name:               item.Name,
		ParentDepartMentId: item.ParentDepartMentId,
		UserCount:          item.UserCount,
		SubDepartMentCount: item.SubDepartMentCount,
	}
}

type _DepartMentDao struct {
	mc *mongo.Collection
}

func newDepartMentDao(db *mongo.Database) (*_DepartMentDao, error) {
	mc := db.Collection(db_ns.DB_NS_ORG + "department")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"parentId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_DepartMentDao{mc: mc}, nil
}

func (db *_DepartMentDao) Insert(ctx context.Context, dbItem *DepartMentInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_DepartMentDao) Exist(ctx context.Context, departMentId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": departMentId})
	return count > 0, err
}

func (db *_DepartMentDao) Get(ctx context.Context, departMentId string) (*DepartMentInfoDbItem, error) {
	retItem := &DepartMentInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": departMentId}).Decode(retItem)
	return retItem, err
}

func (db *_DepartMentDao) CountByParent(ctx context.Context, parentDepartMentId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"parentId": parentDepartMentId})
	return uint32(count), err
}

func (db *_DepartMentDao) ListByParent(ctx context.Context, parentDepartMentId string) ([]*DepartMentInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"parentId": parentDepartMentId}, options.Find().SetSort(bson.M{"name": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*DepartMentInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_DepartMentDao) UpdateSubCount(ctx context.Context, departMentId string, subDepartMentCount uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": departMentId}, bson.M{"$set": bson.M{"subDepartMentCount": subDepartMentCount}})
	return err
}

func (db *_DepartMentDao) UpdateName(ctx context.Context, departMentId, name string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": departMentId}, bson.M{"$set": bson.M{"name": name}})
	return err
}

func (db *_DepartMentDao) UpdateParent(ctx context.Context, departMentId, parentDepartMentId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": departMentId}, bson.M{"$set": bson.M{"parentId": parentDepartMentId}})
	return err
}

func (db *_DepartMentDao) Remove(ctx context.Context, departMentId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": departMentId})
	return err
}

func (db *_DepartMentDao) IncUserCount(ctx context.Context, departMentId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": departMentId}, bson.M{"$inc": bson.M{"userCount": 1}})
	return err
}

func (db *_DepartMentDao) DecUserCount(ctx context.Context, departMentId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": departMentId}, bson.M{"$inc": bson.M{"userCount": -1}})
	return err
}
