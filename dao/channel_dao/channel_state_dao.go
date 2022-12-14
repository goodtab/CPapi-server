package channel_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ChannelStateDbItem struct {
	ChannelId string `bson:"_id"`
	LastMsgId string `bson:"lastMsgId"`
}

type _ChannelStateDao struct {
	mc *mongo.Collection
}

func newChannelStateDao(db *mongo.Database) (*_ChannelStateDao, error) {
	mc := db.Collection(db_ns.DB_NS_CHANNEL + "state")
	return &_ChannelStateDao{mc: mc}, nil
}

func (db *_ChannelStateDao) Insert(ctx context.Context, dbItem *ChannelStateDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ChannelStateDao) UpdateLastMsgId(ctx context.Context, channelId, lastMsgId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": channelId}, bson.M{"$set": bson.M{"lastMsgId": lastMsgId}})
	return err
}

func (db *_ChannelStateDao) Get(ctx context.Context, channelId string) (*ChannelStateDbItem, error) {
	retItem := &ChannelStateDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": channelId}).Decode(retItem)
	return retItem, err
}

func (db *_ChannelStateDao) Exist(ctx context.Context, channelId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": channelId})
	return count > 0, err
}
