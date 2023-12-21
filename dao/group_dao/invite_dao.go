package group_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/group_member_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type InviteDbItem struct {
	InviteCode   string `bson:"_id"`
	GroupId      string `bson:"groupId"`
	CreateUserId string `bson:"createUserId"`
	CreateTime   int64  `bson:"createTime"`
	ExpireTime   int64  `bson:"expireTime"`
}

func (item *InviteDbItem) ToInviteInfo() *group_member_api.InviteInfo {
	return &group_member_api.InviteInfo{
		InviteCode:   item.InviteCode,
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		ExpireTime:   item.ExpireTime,
	}
}

type _InviteDao struct {
	mc *mongo.Collection
}

func newInviteDao(db *mongo.Database) (*_InviteDao, error) {
	mc := db.Collection(db_ns.DB_NS_GROUP + "invite")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"groupId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_InviteDao{mc: mc}, nil
}

func (db *_InviteDao) Insert(ctx context.Context, dbItem *InviteDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_InviteDao) Get(ctx context.Context, inviteCode string) (*InviteDbItem, error) {
	retItem := &InviteDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": inviteCode}).Decode(retItem)
	return retItem, err
}

func (db *_InviteDao) Exist(ctx context.Context, groupId, inviteCode string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"groupId": groupId, "_id": inviteCode})
	return count > 0, err
}

func (db *_InviteDao) RemoveExpire(ctx context.Context, groupId string, nowTime int64) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"groupId": groupId, "expireTime": bson.M{"$lt": nowTime}})
	return err
}

func (db *_InviteDao) Remove(ctx context.Context, groupId, inviteCode string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": inviteCode, "groupId": groupId})
	return err
}

func (db *_InviteDao) Count(ctx context.Context, groupId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"groupId": groupId})
	return uint32(count), err
}

func (db *_InviteDao) List(ctx context.Context, groupId string, offset, limit int64) ([]*InviteDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"groupId": groupId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*InviteDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
