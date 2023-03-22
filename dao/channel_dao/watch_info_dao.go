package channel_dao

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
	ChannelId   string `bson:"channelId"`
}

type _WatchInfoDao struct {
	mc *mongo.Collection
}

func newWatchInfoDao(db *mongo.Database) (*_WatchInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_CHANNEL + "watch_info")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"userId", 1}, {"projectId", 1}},
		},
		{
			Keys: bson.D{{"channelId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_WatchInfoDao{mc: mc}, nil
}

func (db *_WatchInfoDao) Insert(ctx context.Context, dbItem *WatchInfoDbItem) error {
	dbItem.WatchInfoId = db.genWatchInfoId(dbItem.UserId, dbItem.ChannelId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_WatchInfoDao) genWatchInfoId(userId, channelId string) string {
	return fmt.Sprintf("%s:%s", userId, channelId)
}

func (db *_WatchInfoDao) Exist(ctx context.Context, userId, projectId, channelId string) (bool, error) {
	watchInfoId := db.genWatchInfoId(userId, channelId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": watchInfoId, "projectId": projectId})
	return count > 0, err
}

func (db *_WatchInfoDao) Remove(ctx context.Context, userId, projectId, channelId string) error {
	watchInfoId := db.genWatchInfoId(userId, channelId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": watchInfoId, "projectId": projectId})
	return err
}

func (db *_WatchInfoDao) RemoveByUser(ctx context.Context, userId, projectId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"userId": userId, "projectId": projectId})
	return err
}

func (db *_WatchInfoDao) RemoveByChannel(ctx context.Context, projectId, channelId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"channelId": channelId, "projectId": projectId})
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
