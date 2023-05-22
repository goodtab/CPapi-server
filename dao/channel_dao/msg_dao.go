package channel_dao

import (
	"context"
	"fmt"
	"sort"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type MsgReminderInfoDbItem struct {
	ReminderAll       bool     `bson:"reminderAll"`
	ExtraReminderList []string `bson:"extraReminderList"`
}

func (item MsgReminderInfoDbItem) ToRemindInfo() *project_channel_api.MsgReminderInfo {
	return &project_channel_api.MsgReminderInfo{
		ReminderAll:       item.ReminderAll,
		ExtraReminderList: item.ExtraReminderList,
	}
}

type BasicMsgDbItem struct {
	RemindInfo MsgReminderInfoDbItem `bson:"remindInfo"`
	LinkType   int32                 `bson:"linkType"`
	LinkDestId string                `bson:"linkDestId"`
}

type MsgDbItem struct {
	MsgItemId     string         `bson:"_id"`
	MsgId         string         `bson:"msgId"`
	ChannelId     string         `bson:"channelId"`
	ProjectId     string         `bson:"projectId"`
	BasicMsg      BasicMsgDbItem `bson:"basicInfo"`
	SenderUserId  string         `bson:"senderUserId"`
	SenderType    int32          `bson:"senderType"`
	SendTime      int64          `bson:"sendTime"`
	HasUpdateTime bool           `bson:"hasUpdateTime"`
	UpdateTime    int64          `bson:"updateTime"`
	ReplyCount    uint32         `bson:"replyCount"`
}

func (item *MsgDbItem) ToMsg(msgContent, logoUri, displayName string) *project_channel_api.Msg {
	return &project_channel_api.Msg{
		MsgId:     item.MsgId,
		ProjectId: item.ProjectId,
		ChannelId: item.ChannelId,
		BasicMsg: &project_channel_api.BasicMsg{
			MsgData:    msgContent,
			RemindInfo: item.BasicMsg.RemindInfo.ToRemindInfo(),
			LinkType:   project_channel_api.MSG_LINK_TYPE(item.BasicMsg.LinkType),
			LinkDestId: item.BasicMsg.LinkDestId,
		},
		SenderUserId:      item.SenderUserId,
		SenderType:        project_channel_api.SENDER_TYPE(item.SenderType),
		SendTime:          item.SendTime,
		SenderLogoUri:     logoUri,
		SenderDisplayName: displayName,
		HasUpdateTime:     item.HasUpdateTime,
		UpdateTime:        item.UpdateTime,
		ReplyCount:        item.ReplyCount,
	}
}

type _MsgDao struct {
	mc *mongo.Collection
}

func newMsgDao(db *mongo.Database) (*_MsgDao, error) {
	mc := db.Collection(db_ns.DB_NS_CHANNEL + "msg")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"channelId", 1}, {"sendTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_MsgDao{mc: mc}, nil
}

func (db *_MsgDao) Insert(ctx context.Context, dbItem *MsgDbItem) error {
	dbItem.MsgItemId = db.genMsgItemId(dbItem.ChannelId, dbItem.MsgId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_MsgDao) genMsgItemId(channelId, msgId string) string {
	return fmt.Sprintf("%s:%s", channelId, msgId)
}

func (db *_MsgDao) Exist(ctx context.Context, projectId, channelId, msgId string) (bool, error) {
	msgItemId := db.genMsgItemId(channelId, msgId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": msgItemId, "projectId": projectId, "channelId": channelId})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (db *_MsgDao) Update(ctx context.Context, projectId, channelId, msgId string, dbItem *BasicMsgDbItem, updateTime int64) error {
	msgItemId := db.genMsgItemId(channelId, msgId)
	_, err := db.mc.UpdateOne(ctx,
		bson.M{"_id": msgItemId, "projectId": projectId, "channelId": channelId},
		bson.M{"$set": bson.M{"basicInfo": dbItem, "hasUpdateTime": true, "updateTime": updateTime}})
	return err
}

func (db *_MsgDao) UpdateReplyCount(ctx context.Context, projectId, channelId, msgId string, replyCount uint32) error {
	msgItemId := db.genMsgItemId(channelId, msgId)
	_, err := db.mc.UpdateOne(ctx,
		bson.M{"_id": msgItemId, "projectId": projectId, "channelId": channelId},
		bson.M{"$set": bson.M{"replyCount": replyCount}})
	return err
}

func (db *_MsgDao) Remove(ctx context.Context, projectId, channelId, msgId string) (bool, error) {
	msgItemId := db.genMsgItemId(channelId, msgId)
	result, err := db.mc.DeleteOne(ctx, bson.M{"_id": msgItemId, "projectId": projectId, "channelId": channelId})
	if err != nil {
		return false, err
	}
	return result.DeletedCount > 0, nil
}

func (db *_MsgDao) GetMsg(ctx context.Context, projectId, channelId, msgId string) (*MsgDbItem, error) {
	retItem := &MsgDbItem{}
	msgItemId := db.genMsgItemId(channelId, msgId)
	err := db.mc.FindOne(ctx, bson.M{"_id": msgItemId, "projectId": projectId, "channelId": channelId}).Decode(retItem)
	return retItem, err
}

type MsgDbItemList []*MsgDbItem

func (l MsgDbItemList) Len() int {
	return len(l)
}

func (l MsgDbItemList) Less(i, j int) bool {
	return l[i].SendTime < l[j].SendTime
}

func (l MsgDbItemList) Swap(i, j int) {
	l[i], l[j] = l[j], l[i]
}

func (db *_MsgDao) List(ctx context.Context, projectId, channelId string, sendTime int64,
	includeRefMsg bool, listType project_channel_api.LIST_MSG_TYPE, limit int64) ([]*MsgDbItem, error) {
	query := bson.M{"projectId": projectId, "channelId": channelId}
	sortIndex := 1
	if listType == project_channel_api.LIST_MSG_TYPE_LIST_MSG_TYPE_AFTER {
		query["sendTime"] = bson.M{"$gt": sendTime}
		if includeRefMsg {
			query["sendTime"] = bson.M{"$gte": sendTime}
		}
		sortIndex = 1
	} else if listType == project_channel_api.LIST_MSG_TYPE_LIST_MSG_TYPE_BEFORE {
		query["sendTime"] = bson.M{"$lt": sendTime}
		if includeRefMsg {
			query["sendTime"] = bson.M{"$lte": sendTime}
		}
		sortIndex = -1
	} else {
		return []*MsgDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSort(bson.M{"sendTime": sortIndex}).SetLimit(limit))
	if err != nil {
		return nil, err
	}
	retList := []*MsgDbItem{}
	err = cursor.All(ctx, &retList)
	if err != nil {
		return nil, err
	}
	if sortIndex == -1 {
		sort.Sort(MsgDbItemList(retList))
	}
	return retList, nil
}

func (db *_MsgDao) ListByChannelId(ctx context.Context, projectId, channelId string) ([]*MsgDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "channelId": channelId})
	if err != nil {
		return nil, err
	}
	retList := []*MsgDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MsgDao) GetLastMsgId(ctx context.Context, projectId, channelId string) (string, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "channelId": channelId}, options.Find().SetSort(bson.M{"sendTime": -1}).SetLimit(1))
	if err != nil {
		return "", err
	}
	tmpList := []*MsgDbItem{}
	err = cursor.All(ctx, &tmpList)
	if err != nil {
		return "", err
	}
	if len(tmpList) == 0 {
		return "", nil
	}
	return tmpList[0].MsgId, nil
}
