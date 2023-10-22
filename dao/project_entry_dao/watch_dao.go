package project_entry_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type WatchInfoDbItem struct {
	WatchInfoId string `bson:"_id"`
	UserId      string `bson:"userId"`
	ProjectId   string `bson:"projectId"`
	EntryId     string `bson:"entryId"`
}

type _WatchInfoDao struct {
	mc *mongo.Collection
}

func newWatchInfoDao(db *mongo.Database) (*_WatchInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_ENTRY + "watch_info")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"userId", 1}, {"projectId", 1}},
		},
		{
			Keys: bson.D{{"entryId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_WatchInfoDao{mc: mc}, nil
}

func (db *_WatchInfoDao) Insert(ctx context.Context, dbItem *WatchInfoDbItem) error {
	dbItem.WatchInfoId = db.genWatchInfoId(dbItem.UserId, dbItem.EntryId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_WatchInfoDao) genWatchInfoId(userId, entryId string) string {
	return fmt.Sprintf("%s:%s", userId, entryId)
}

func (db *_WatchInfoDao) Exist(ctx context.Context, userId, projectId, entryId string) (bool, error) {
	watchInfoId := db.genWatchInfoId(userId, entryId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": watchInfoId, "projectId": projectId})
	return count > 0, err
}

func (db *_WatchInfoDao) Remove(ctx context.Context, userId, projectId, entryId string) error {
	watchInfoId := db.genWatchInfoId(userId, entryId)
	query := bson.M{"_id": watchInfoId, "projectId": projectId}
	_, err := db.mc.DeleteOne(ctx, query)
	return err
}

func (db *_WatchInfoDao) RemoveByUser(ctx context.Context, userId, projectId string) error {
	query := bson.M{"userId": userId, "projectId": projectId}
	_, err := db.mc.DeleteMany(ctx, query)
	return err
}

func (db *_WatchInfoDao) RemoveByEntry(ctx context.Context, projectId, entryId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"entryId": entryId, "projectId": projectId})
	return err
}

func (db *_WatchInfoDao) ListByUser(ctx context.Context, userId, projectId string) ([]*WatchInfoDbItem, error) {
	query := bson.M{"userId": userId, "projectId": projectId}
	cursor, err := db.mc.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	retList := []*WatchInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
