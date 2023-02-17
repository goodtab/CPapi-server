package user_kb_dao

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/user_kb_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type DocIndexInfoDbItem struct {
	DocId      string `bson:"_id"`
	SpaceId    string `bson:"spaceId"`
	Title      string `bson:"title"`
	CreateTime int64  `bson:"createTime"`
	UpdateTime int64  `bson:"updateTime"`
}

func (item *DocIndexInfoDbItem) ToDocIndexInfo() *user_kb_api.DocIndexInfo {
	return &user_kb_api.DocIndexInfo{
		DocId:      item.DocId,
		Title:      item.Title,
		CreateTime: item.CreateTime,
		UpdateTime: item.UpdateTime,
	}
}

type _DocIndexInfoDao struct {
	mc *mongo.Collection
}

func newDocIndexInfoDao(db *mongo.Database) (*_DocIndexInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_USER_KB + "doc_index")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"spaceId", 1}, {"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_DocIndexInfoDao{mc: mc}, nil
}

func (db *_DocIndexInfoDao) Insert(ctx context.Context, dbItem *DocIndexInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_DocIndexInfoDao) Exist(ctx context.Context, spaceId, docId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": docId, "spaceId": spaceId})
	return count > 0, err
}

func (db *_DocIndexInfoDao) Remove(ctx context.Context, spaceId, docId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": docId, "spaceId": spaceId})
	return err
}

func (db *_DocIndexInfoDao) Get(ctx context.Context, spaceId, docId string) (*DocIndexInfoDbItem, error) {
	retItem := &DocIndexInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": docId, "spaceId": spaceId}).Decode(retItem)
	return retItem, err
}

func (db *_DocIndexInfoDao) UpdateTitle(ctx context.Context, spaceId, docId, title string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": docId, "spaceId": spaceId},
		bson.M{"$set": bson.M{"title": title, "updateTime": time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_DocIndexInfoDao) UpdateSpaceId(ctx context.Context, fromSpaceId, docId, toSpaceId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": docId, "spaceId": fromSpaceId},
		bson.M{"$set": bson.M{"spaceId": toSpaceId}})
	return err
}

func (db *_DocIndexInfoDao) List(ctx context.Context, spaceId string) ([]*DocIndexInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"spaceId": spaceId},
		options.Find().SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*DocIndexInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_DocIndexInfoDao) CountBySpace(ctx context.Context, spaceId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"spaceId": spaceId})
	return uint32(count), err
}
