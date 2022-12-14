package channel_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type _RemoveChannelInfoDao struct {
	mc *mongo.Collection
}

func newRemoveChannelInfoDao(db *mongo.Database) (*_RemoveChannelInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_CHANNEL + "info_remove")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_RemoveChannelInfoDao{mc: mc}, nil
}

func (db *_RemoveChannelInfoDao) Insert(ctx context.Context, dbItem *ChannelInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}
