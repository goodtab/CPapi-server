package channel_dao

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicChannelInfoDbItem struct {
	ChannelName string `bson:"channelName"`
	PubChannel  bool   `bson:"pubChannel"`
}

type ChannelInfoDbItem struct {
	ChannelId     string                 `bson:"_id"`
	ProjectId     string                 `bson:"projectId"`
	BasicInfo     BasicChannelInfoDbItem `bson:"basicInfo"`
	CreateTime    int64                  `bson:"createTime"`
	UpdateTime    int64                  `bson:"updateTime"`
	Closed        bool                   `bson:"closed"`
	OwnerUserId   string                 `bson:"ownerUserId"`
	SystemChannel bool                   `bson:"systemChannel"`
	ReadOnly      bool                   `bson:"readOnly"`
	TopWeight     int64                  `bson:"topWeight"`
	Orphan        bool                   `bson:"orphan"` //表示频道没有成员
}

func (item *ChannelInfoDbItem) ToChannelInfo(userChannelPerm *project_channel_api.UserChannelPerm, myWatch bool) *project_channel_api.ChannelInfo {
	return &project_channel_api.ChannelInfo{
		ChannelId: item.ChannelId,
		BasicInfo: &project_channel_api.BasicChannelInfo{
			ChannelName: item.BasicInfo.ChannelName,
			PubChannel:  item.BasicInfo.PubChannel,
		},
		ProjectId:       item.ProjectId,
		CreateTime:      item.CreateTime,
		UpdateTime:      item.UpdateTime,
		Closed:          item.Closed,
		OwnerUserId:     item.OwnerUserId,
		SystemChannel:   item.SystemChannel,
		Readonly:        item.ReadOnly,
		UserChannelPerm: userChannelPerm,
		TopWeight:       item.TopWeight,
		MyWatch:         myWatch,
	}
}

type ChannelInfoDbItemList []*ChannelInfoDbItem

func (l ChannelInfoDbItemList) Less(i, j int) bool {
	if l[i].SystemChannel == l[j].SystemChannel {
		if l[i].TopWeight == l[j].TopWeight {
			return l[i].CreateTime < l[j].CreateTime
		}
		return l[i].TopWeight < l[j].TopWeight
	} else if (!l[i].SystemChannel) && l[j].SystemChannel {
		return true
	} else {
		return false
	}

}

func (l ChannelInfoDbItemList) Len() int {
	return len(l)
}

func (l ChannelInfoDbItemList) Swap(i, j int) {
	l[i], l[j] = l[j], l[i]
}

type ListChannelInfoParam struct {
	FilterPub         bool
	PubChannel        bool
	FilterClosed      bool
	Closed            bool
	FilterByChannelId bool
	ChannelIdList     []string
}

type ListChannelInfoAdminParam struct {
	ProjectId       string
	FilterByClosed  bool
	Closed          bool
	MyChannelIdList []string
	FilterByScope   bool
	ScopeList       []project_channel_api.LIST_CHAN_SCOPE
}

func (p *ListChannelInfoAdminParam) GenQuery() bson.M {
	if p == nil {
		return bson.M{"systemChannel": false}
	}
	andList := []bson.M{}
	andList = append(andList, bson.M{"projectId": p.ProjectId})
	andList = append(andList, bson.M{"systemChannel": false})
	if p.FilterByClosed {
		andList = append(andList, bson.M{"closed": p.Closed})
	}
	if p.FilterByScope {
		orList := []bson.M{}
		for _, scope := range p.ScopeList {
			if scope == project_channel_api.LIST_CHAN_SCOPE_LIST_CHAN_SCOPE_INCLUDE_ME {
				orList = append(orList, bson.M{"_id": bson.M{"$in": p.MyChannelIdList}})
			} else if scope == project_channel_api.LIST_CHAN_SCOPE_LIST_CHAN_SCOPE_WITHOUT_ME {
				orList = append(orList, bson.M{"_id": bson.M{"$nin": p.MyChannelIdList}, "orphan": false})
			} else if scope == project_channel_api.LIST_CHAN_SCOPE_LIST_CHAN_SCOPE_ORPHAN {
				orList = append(orList, bson.M{"orphan": true})
			}
		}
		if len(orList) > 0 {
			andList = append(andList, bson.M{"$or": orList})
		}
	}
	return bson.M{"$and": andList}
}

type _ChannelInfoDao struct {
	mc *mongo.Collection
}

func newChannelInfoDao(db *mongo.Database) (*_ChannelInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_CHANNEL + "info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ChannelInfoDao{mc: mc}, nil
}

func (db *_ChannelInfoDao) Insert(ctx context.Context, dbItem *ChannelInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ChannelInfoDao) Remove(ctx context.Context, projectId, channelId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": channelId, "projectId": projectId})
	return err
}

func (db *_ChannelInfoDao) List(ctx context.Context, projectId string, params *ListChannelInfoParam) ([]*ChannelInfoDbItem, error) {
	query := bson.M{"projectId": projectId}
	query["systemChannel"] = false
	if params.FilterPub {
		query["basicInfo.pubChannel"] = params.PubChannel
	}
	if params.FilterClosed {
		query["closed"] = params.Closed
	}
	if params.FilterByChannelId {
		if len(params.ChannelIdList) == 0 {
			return []*ChannelInfoDbItem{}, nil
		}
		query["_id"] = bson.M{"$in": params.ChannelIdList}
	}
	cursor, err := db.mc.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	retList := []*ChannelInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ChannelInfoDao) ListPub(ctx context.Context, projectId string) ([]*ChannelInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "basicInfo.pubChannel": true})
	if err != nil {
		return nil, err
	}
	retList := []*ChannelInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ChannelInfoDao) ListById(ctx context.Context, projectId string, channelIdList []string) ([]*ChannelInfoDbItem, error) {
	if len(channelIdList) == 0 {
		return []*ChannelInfoDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": channelIdList}, "projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*ChannelInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ChannelInfoDao) Get(ctx context.Context, projectId, channelId string) (*ChannelInfoDbItem, error) {
	retItem := &ChannelInfoDbItem{}
	query := bson.M{"_id": channelId, "projectId": projectId}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}

func (db *_ChannelInfoDao) Exist(ctx context.Context, projectId, channelId string) (bool, error) {
	query := bson.M{"_id": channelId, "projectId": projectId}
	count, err := db.mc.CountDocuments(ctx, query)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (db *_ChannelInfoDao) UpdateBasicInfo(ctx context.Context, projectId, channelId string, basicItem *BasicChannelInfoDbItem) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": channelId, "projectId": projectId}, bson.M{"$set": bson.M{"basicInfo": basicItem, "updateTime": nowTime}})
	return err
}

func (db *_ChannelInfoDao) UpdateCloseFlag(ctx context.Context, projectId, channelId string, closeFlag bool) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": channelId, "projectId": projectId}, bson.M{"$set": bson.M{"closed": closeFlag, "updateTime": nowTime}})
	return err
}

func (db *_ChannelInfoDao) SetTop(ctx context.Context, projectId, channelId string, topFlag bool) error {
	topWeight := int64(0)
	if topFlag {
		topWeight = time.Now().UnixNano() / 1e6
	}
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": channelId, "projectId": projectId}, bson.M{"$set": bson.M{"topWeight": topWeight, "updateTime": nowTime}})
	return err
}

func (db *_ChannelInfoDao) SetOrphan(ctx context.Context, projectId, channelId string, orphanFlat bool) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": channelId, "projectId": projectId}, bson.M{"$set": bson.M{"orphan": orphanFlat, "updateTime": nowTime}})
	return err
}

func (db *_ChannelInfoDao) ListByAdmin(ctx context.Context,
	params *ListChannelInfoAdminParam) ([]*ChannelInfoDbItem, error) {
	query := params.GenQuery()

	cursor, err := db.mc.Find(ctx, query, options.Find().SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ChannelInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ChannelInfoDao) ListAll(ctx context.Context) ([]*ChannelInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	retList := []*ChannelInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
