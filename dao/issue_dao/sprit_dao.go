package issue_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_sprit_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicSpritInfoDbItem struct {
	Title             string  `bson:"title"`
	StartTime         int64   `bson:"startTime"`
	EndTime           int64   `bson:"endTime"`
	NonWorkDayList    []int64 `bson:"nonWorkDayList"`
	IssueListType     uint32  `bson:"issueListType"`
	HideDocPanel      bool    `bson:"hideDocPanel"`
	HideGanttPanel    bool    `bson:"hideGanttPanel"`
	HideBurndownPanel bool    `bson:"hideBurndownPanel"`
	HideStatPanel     bool    `bson:"hideStatPanel"`
	HideSummaryPanel  bool    `bson:"hideSummaryPanel"`
	HideChannel       bool    `bson:"hideChannel"`
}

type SpritInfoDbItem struct {
	SpritId       string               `bson:"_id"`
	BasicInfo     BasicSpritInfoDbItem `bson:"basicInfo"`
	ProjectId     string               `bson:"projectId"`
	CreateTime    int64                `bson:"createTime"`
	UpdateTime    int64                `bson:"updateTime"`
	CreateUserId  string               `bson:"createUserId"`
	UpdateUserId  string               `bson:"updateUserId"`
	LinkChannelId string               `bson:"linkChannelId"`
	SummaryState  uint32               `bson:"summaryState"`
}

func (item *SpritInfoDbItem) ToSpritInfo(taskCount, bugCount uint32, channelTitle string) *project_sprit_api.SpritInfo {
	return &project_sprit_api.SpritInfo{
		SpritId: item.SpritId,
		BasicInfo: &project_sprit_api.BasicSpritInfo{
			Title:             item.BasicInfo.Title,
			StartTime:         item.BasicInfo.StartTime,
			EndTime:           item.BasicInfo.EndTime,
			NonWorkDayList:    item.BasicInfo.NonWorkDayList,
			IssueListType:     project_sprit_api.ISSUE_LIST_TYPE(item.BasicInfo.IssueListType),
			HideDocPanel:      item.BasicInfo.HideDocPanel,
			HideGanttPanel:    item.BasicInfo.HideGanttPanel,
			HideBurndownPanel: item.BasicInfo.HideBurndownPanel,
			HideStatPanel:     item.BasicInfo.HideStatPanel,
			HideSummaryPanel:  item.BasicInfo.HideSummaryPanel,
			HideChannel:       item.BasicInfo.HideChannel,
		},
		ProjectId:        item.ProjectId,
		CreateTime:       item.CreateTime,
		UpdateTime:       item.UpdateTime,
		CreateUserId:     item.CreateUserId,
		UpdateUserId:     item.UpdateUserId,
		TaskCount:        taskCount,
		BugCount:         bugCount,
		LinkChannelId:    item.LinkChannelId,
		LinkChannelTitle: channelTitle,
		SummaryState:     project_sprit_api.SUMMARY_STATE(item.SummaryState),
	}
}

type _SpritDao struct {
	mc *mongo.Collection
}

func newSpritDao(db *mongo.Database) (*_SpritDao, error) {
	mc := db.Collection(db_ns.DB_NS_ISSUE + "sprit")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_SpritDao{mc: mc}, nil
}

func (db *_SpritDao) Insert(ctx context.Context, dbItem *SpritInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_SpritDao) Get(ctx context.Context, projectId, spritId string) (*SpritInfoDbItem, error) {
	retItem := &SpritInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": spritId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_SpritDao) Exist(ctx context.Context, projectId, spritId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": spritId, "projectId": projectId})
	return count > 0, err
}

func (db *_SpritDao) Remove(ctx context.Context, projectId, spritId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": spritId, "projectId": projectId})
	return err
}

func (db *_SpritDao) Update(ctx context.Context, projectId, spritId string, basicItem *BasicSpritInfoDbItem, nowTime int64, updateUserId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": spritId, "projectId": projectId},
		bson.M{"$set": bson.M{"basicInfo": basicItem, "updateUserId": updateUserId, "updateTime": nowTime}})
	return err
}

func (db *_SpritDao) UpdateSummaryState(ctx context.Context, projectId, spritId string, summaryState uint32, nowTime int64, updateUserId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": spritId, "projectId": projectId},
		bson.M{"$set": bson.M{"summaryState": summaryState, "updateUserId": updateUserId, "updateTime": nowTime}})
	return err
}

func (db *_SpritDao) SetLinkChannelId(ctx context.Context, projectId, spritId, channelId string, nowTime int64, updateUserId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": spritId, "projectId": projectId},
		bson.M{"$set": bson.M{"linkChannelId": channelId, "updateUserId": updateUserId, "updateTime": nowTime}})
	return err
}

func (db *_SpritDao) Count(ctx context.Context, projectId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId})
	return uint32(count), err
}

func (db *_SpritDao) List(ctx context.Context, projectId string, offset, limit int64) ([]*SpritInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId},
		options.Find().SetSort(bson.M{"updateTime": -1}).SetSkip(offset).SetLimit(limit))
	if err != nil {
		return nil, err
	}
	retList := []*SpritInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_SpritDao) ListById(ctx context.Context, projectId string, sprintIdList []string) ([]*SpritInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": sprintIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*SpritInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_SpritDao) ListMapById(ctx context.Context, projectId string, sprintIdList []string) (map[string]*SpritInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": sprintIdList}})
	if err != nil {
		return nil, err
	}
	tmpList := []*SpritInfoDbItem{}
	err = cursor.All(ctx, &tmpList)
	if err != nil {
		return nil, err
	}
	retMap := map[string]*SpritInfoDbItem{}
	for _, item := range tmpList {
		retMap[item.SpritId] = item
	}
	return retMap, nil
}

func (db *_SpritDao) ListMapByProjectAndId(ctx context.Context, projectIdList []string, sprintIdList []string) (map[string]*SpritInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": bson.M{"$in": projectIdList}, "_id": bson.M{"$in": sprintIdList}})
	if err != nil {
		return nil, err
	}
	tmpList := []*SpritInfoDbItem{}
	err = cursor.All(ctx, &tmpList)
	if err != nil {
		return nil, err
	}
	retMap := map[string]*SpritInfoDbItem{}
	for _, item := range tmpList {
		key := fmt.Sprintf("%s:%s", item.ProjectId, item.SpritId)
		retMap[key] = item
	}
	return retMap, nil
}

func (db *_SpritDao) ClearChannelId(ctx context.Context, projectId, channelId string, nowTime int64, updateUserId string) error {
	_, err := db.mc.UpdateMany(ctx, bson.M{"projectId": projectId, "linkChannelId": channelId},
		bson.M{"$set": bson.M{"linkChannelId": "", "updateUserId": updateUserId, "updateTime": nowTime}})
	return err
}
