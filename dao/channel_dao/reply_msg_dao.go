package channel_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ReplyMsgDbItem struct {
	ReplyMsgId   string `bson:"_id"`
	MsgId        string `bson:"msgId"`
	Content      string `bson:"content"`
	TimeStamp    int64  `bson:"timeStamp"`
	SenderUserId string `bson:"senderUserId"`
}

func (item *ReplyMsgDbItem) ToReplyMsg() *project_channel_api.ReplyMsg {
	return &project_channel_api.ReplyMsg{
		ReplyMsgId:   item.ReplyMsgId,
		MsgId:        item.MsgId,
		Content:      item.Content,
		TimeStamp:    item.TimeStamp,
		SenderUserId: item.SenderUserId,
	}
}

type _ReplyMsgDao struct {
	mc *mongo.Collection
}

func newReplyMsgDao(db *mongo.Database) (*_ReplyMsgDao, error) {
	mc := db.Collection(db_ns.DB_NS_CHANNEL + "reply_msg")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"msgId", 1}, {"timeStamp", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ReplyMsgDao{mc: mc}, nil
}

func (db *_ReplyMsgDao) Insert(ctx context.Context, dbItem *ReplyMsgDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ReplyMsgDao) Remove(ctx context.Context, replyMsgId, msgId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": replyMsgId, "msgId": msgId})
	return err
}

func (db *_ReplyMsgDao) Count(ctx context.Context, msgId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"msgId": msgId})
	return uint32(count), err
}

func (db *_ReplyMsgDao) List(ctx context.Context, msgId string, offset, limit int64) ([]*ReplyMsgDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"msgId": msgId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ReplyMsgDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ReplyMsgDao) Get(ctx context.Context, replyMsgId, msgId string) (*ReplyMsgDbItem, error) {
	retItem := &ReplyMsgDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": replyMsgId, "msgId": msgId}).Decode(retItem)
	return retItem, err
}
