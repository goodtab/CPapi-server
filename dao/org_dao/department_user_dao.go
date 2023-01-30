package org_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/org_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type DepartMentUserDbItem struct {
	DepartMentUserId string `bson:"_id"`
	DepartMentId     string `bson:"departMentId"`
	UserId           string `bson:"userId"`
	TimeStamp        int64  `bson:"timeStamp"`
}

func (item *DepartMentUserDbItem) ToDepartMentUserInfo() *org_api.DepartMentUserInfo {
	return &org_api.DepartMentUserInfo{
		DepartMentId: item.DepartMentId,
		UserId:       item.UserId,
	}
}

type _DepartMentUserDao struct {
	mc *mongo.Collection
}

func newDepartMentUserDao(db *mongo.Database) (*_DepartMentUserDao, error) {
	mc := db.Collection(db_ns.DB_NS_ORG + "department_user")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"departMentId", 1}, {"timeStamp", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_DepartMentUserDao{mc: mc}, nil
}

func (db *_DepartMentUserDao) Insert(ctx context.Context, dbItem *DepartMentUserDbItem) error {
	dbItem.DepartMentUserId = db.genDepartMentUserId(dbItem.DepartMentId, dbItem.UserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_DepartMentUserDao) genDepartMentUserId(departMentId, userId string) string {
	return fmt.Sprintf("%s:%s", departMentId, userId)
}

func (db *_DepartMentUserDao) Exist(ctx context.Context, departMentId, userId string) (bool, error) {
	departMentUserId := db.genDepartMentUserId(departMentId, userId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": departMentUserId})
	return count > 0, err
}

func (db *_DepartMentUserDao) Remove(ctx context.Context, departMentId, userId string) (bool, error) {
	departMentUserId := db.genDepartMentUserId(departMentId, userId)
	res, err := db.mc.DeleteOne(ctx, bson.M{"_id": departMentUserId})
	return res.DeletedCount > 0, err
}

func (db *_DepartMentUserDao) RemoveByDepartMent(ctx context.Context, departMentId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"departMentId": departMentId})
	return err
}

func (db *_DepartMentUserDao) CountByDepartMent(ctx context.Context, departMentId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"departMentId": departMentId})
	return uint32(count), err
}

func (db *_DepartMentUserDao) ListByDepartMent(ctx context.Context, departMentId string, offset, limit int64) ([]*DepartMentUserDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"departMentId": departMentId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*DepartMentUserDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
