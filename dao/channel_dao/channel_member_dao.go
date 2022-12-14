package channel_dao

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ChannelMemberInfoDbItem struct {
	ChannelMemberId string `bson:"_id"`
	ChannelId       string `bson:"channelId"`
	MemberUserId    string `bson:"memberUserId"`
	ProjectId       string `bson:"projectId"`
	JoinTime        int64  `bson:"joinTime"`
	UnReadMsgCount  uint32 `bson:"unReadMsgCount"`
}

func (item *ChannelMemberInfoDbItem) ToChannelMemberInfo() *project_channel_api.MemberInfo {
	return &project_channel_api.MemberInfo{
		ChannelId:    item.ChannelId,
		MemberUserId: item.MemberUserId,
		JoinTime:     item.JoinTime,
	}
}

func (item *ChannelMemberInfoDbItem) ToReadMsgStat() *project_channel_api.ReadMsgStat {
	return &project_channel_api.ReadMsgStat{
		ChannelId:      item.ChannelId,
		UnreadMsgCount: item.UnReadMsgCount,
	}
}

type _ChannelMemberInfoDao struct {
	mc *mongo.Collection
}

func newChannelMemberInfoDao(db *mongo.Database) (*_ChannelMemberInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_CHANNEL + "member")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"channelId", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"memberUserId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_ChannelMemberInfoDao{mc: mc}, nil
}

func (db *_ChannelMemberInfoDao) Insert(ctx context.Context, dbItem *ChannelMemberInfoDbItem) error {
	channelMemberId := db.genChannelMemberId(dbItem.ChannelId, dbItem.MemberUserId)
	if dbItem.ChannelMemberId == "" {
		dbItem.ChannelMemberId = channelMemberId
	} else if dbItem.ChannelMemberId != channelMemberId {
		return errors.New("wrong channel member id")
	}
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ChannelMemberInfoDao) genChannelMemberId(channelId, memberUserId string) string {
	return fmt.Sprintf("%s:%s", channelId, memberUserId)
}

func (db *_ChannelMemberInfoDao) ListByMember(ctx context.Context, projectId, memberUserId string) ([]*ChannelMemberInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "memberUserId": memberUserId})
	if err != nil {
		return nil, err
	}
	retList := []*ChannelMemberInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ChannelMemberInfoDao) ListIdByMember(ctx context.Context, projectIdList []string, memberUserId string) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "channelId", bson.M{"projectId": bson.M{"$in": projectIdList}, "memberUserId": memberUserId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpValue := range tmpList {
		if tmpValue.(string) != "" {
			retList = append(retList, tmpValue.(string))
		}
	}
	return retList, nil
}

func (db *_ChannelMemberInfoDao) Get(ctx context.Context, projectId, channelId, memberUserId string) (*ChannelMemberInfoDbItem, error) {
	channelMemberId := db.genChannelMemberId(channelId, memberUserId)
	retItem := &ChannelMemberInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": channelMemberId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_ChannelMemberInfoDao) Exist(ctx context.Context, projectId, channelId, memberUserId string) (bool, error) {
	channelMemberId := db.genChannelMemberId(channelId, memberUserId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": channelMemberId, "projectId": projectId})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (db *_ChannelMemberInfoDao) ListMember(ctx context.Context, projectId, channelId string) ([]*ChannelMemberInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "channelId": channelId})
	if err != nil {
		return nil, err
	}
	retList := []*ChannelMemberInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ChannelMemberInfoDao) ListMemberId(ctx context.Context, projectId, channelId string) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "memberUserId", bson.M{"projectId": projectId, "channelId": channelId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpValue := range tmpList {
		if tmpValue.(string) != "" {
			retList = append(retList, tmpValue.(string))
		}
	}
	return retList, nil
}

func (db *_ChannelMemberInfoDao) Remove(ctx context.Context, projectId, channelId, memberUserId string) error {
	channelMemberId := db.genChannelMemberId(channelId, memberUserId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": channelMemberId, "projectId": projectId})
	return err
}

func (db *_ChannelMemberInfoDao) RemoveByMember(ctx context.Context, projectId, memberUserId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "memberUserId": memberUserId})
	return err
}

func (db *_ChannelMemberInfoDao) ClearMember(ctx context.Context, projectId, channelId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"channelId": channelId, "projectId": projectId})
	return err
}

func (db *_ChannelMemberInfoDao) SetLastMsg(ctx context.Context, projectId, channelId, memberUserId, lastMsgId string) error {
	channelMemberId := db.genChannelMemberId(channelId, memberUserId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": channelMemberId, "projectId": projectId}, bson.M{"$set": bson.M{"lastMsgId": lastMsgId}})
	return err
}

func (db *_ChannelMemberInfoDao) ClearUnReadMsgCount(ctx context.Context, projectId, channelId, memberUserId string) error {
	channelMemberId := db.genChannelMemberId(channelId, memberUserId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": channelMemberId, "projectId": projectId}, bson.M{"$set": bson.M{"unReadMsgCount": 0}})
	return err
}

func (db *_ChannelMemberInfoDao) IncUnReadMsgCount(ctx context.Context, projectId, channelId string) error {
	_, err := db.mc.UpdateMany(ctx, bson.M{"channelId": channelId, "projectId": projectId}, bson.M{"$inc": bson.M{"unReadMsgCount": 1}})
	return err
}

func (db *_ChannelMemberInfoDao) DecUnReadMsgCount(ctx context.Context, projectId, channelId string) error {
	_, err := db.mc.UpdateMany(ctx, bson.M{"channelId": channelId, "projectId": projectId, "unReadMsgCount": bson.M{"$gt": 0}}, bson.M{"$inc": bson.M{"unReadMsgCount": -1}})
	return err
}
