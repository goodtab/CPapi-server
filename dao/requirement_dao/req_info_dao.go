package requirement_dao

import (
	"context"
	"regexp"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_requirement_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BaseRequirementInfoDbItem struct {
	Title   string `bson:"title"`
	Content string `bson:"content"`
}

type RequirementInfoDbItem struct {
	RequirementId  string                    `bson:"_id"`
	CateId         string                    `bson:"cateId"`
	ProjectId      string                    `bson:"projectId"`
	BaseInfo       BaseRequirementInfoDbItem `bson:"baseInfo"`
	IssueLinkCount uint32                    `bson:"issueLinkCount"`
	CommentCount   uint32                    `bson:"commentCount"`
	CreateUserId   string                    `bson:"createUserId"`
	CreateTime     int64                     `bson:"createTime"`
	UpdateUserId   string                    `bson:"updateUserId"`
	UpdateTime     int64                     `bson:"updateTime"`
}

func (item *RequirementInfoDbItem) ToRequirementInfo() *project_requirement_api.RequirementInfo {
	return &project_requirement_api.RequirementInfo{
		RequirementId: item.RequirementId,
		CateId:        item.CateId,
		ProjectId:     item.ProjectId,
		BaseInfo: &project_requirement_api.BaseRequirementInfo{
			Title:   item.BaseInfo.Title,
			Content: item.BaseInfo.Content,
		},
		IssueLinkCount: item.IssueLinkCount,
		CommentCount:   item.CommentCount,
		CreateUserId:   item.CreateUserId,
		CreateTime:     item.CreateTime,
		UpdateUserId:   item.UpdateUserId,
		UpdateTime:     item.UpdateTime,
	}
}

type LinkRequirementParam struct {
	ProjectId            string
	FilterByCateId       bool
	CateId               string
	FilterByKeyword      bool
	Keyword              string
	FilterByHasLinkIssue bool
	HasLinkIssue         bool
}

func (param *LinkRequirementParam) genQuery() bson.M {
	query := bson.M{"projectId": param.ProjectId}
	if param.FilterByCateId {
		query["cateId"] = param.CateId
	}
	if param.FilterByKeyword {
		query["baseInfo.title"] = primitive.Regex{
			Pattern: regexp.QuoteMeta(param.Keyword),
			Options: "i",
		}
	}
	if param.FilterByHasLinkIssue {
		if param.HasLinkIssue {
			query["issueLinkCount"] = bson.M{"$gt": 0}
		} else {
			query["issueLinkCount"] = 0
		}
	}
	return query
}

type _RequirementInfoDao struct {
	mc *mongo.Collection
}

func newRequirementInfoDao(db *mongo.Database) (*_RequirementInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_REQUIRE_MENT + "req_info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"cateId", 1}, {"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_RequirementInfoDao{mc: mc}, nil
}

func (db *_RequirementInfoDao) Insert(ctx context.Context, dbItem *RequirementInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RequirementInfoDao) Count(ctx context.Context, param *LinkRequirementParam) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, param.genQuery())
	return uint32(count), err
}

func (db *_RequirementInfoDao) List(ctx context.Context, param *LinkRequirementParam, offset, limit int64) ([]*RequirementInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, param.genQuery(), options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*RequirementInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RequirementInfoDao) ListById(ctx context.Context, projectId string, requirementIdList []string) ([]*RequirementInfoDbItem, error) {
	if len(requirementIdList) == 0 {
		return []*RequirementInfoDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": requirementIdList}, "projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*RequirementInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RequirementInfoDao) Exist(ctx context.Context, projectId, requirementId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": requirementId, "projectId": projectId})
	return count > 0, err
}

func (db *_RequirementInfoDao) Get(ctx context.Context, projectId, requirementId string) (*RequirementInfoDbItem, error) {
	retItem := &RequirementInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": requirementId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_RequirementInfoDao) Remove(ctx context.Context, projectId, cateId, requirementId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": requirementId, "projectId": projectId, "cateId": cateId})
	return err
}

func (db *_RequirementInfoDao) UpdateBaseInfo(ctx context.Context, projectId, requirementId string, dbItem *BaseRequirementInfoDbItem, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": requirementId, "projectId": projectId},
		bson.M{"$set": bson.M{"baseInfo": dbItem, "updateUserId": updateUserId, "updateTime": updateTime}})
	return err
}

func (db *_RequirementInfoDao) UpdateCateId(ctx context.Context, projectId, requirementId, cateId, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": requirementId, "projectId": projectId},
		bson.M{"$set": bson.M{"cateId": cateId, "updateUserId": updateUserId, "updateTime": updateTime}})
	return err
}

func (db *_RequirementInfoDao) UpdateIssueLinkCount(ctx context.Context, projectId, requirementId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": requirementId, "projectId": projectId},
		bson.M{"$set": bson.M{"issueLinkCount": count}})
	return err
}

func (db *_RequirementInfoDao) UpdateCommentCount(ctx context.Context, projectId, requirementId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": requirementId, "projectId": projectId},
		bson.M{"$set": bson.M{"commentCount": count}})
	return err
}

func (db *_RequirementInfoDao) GetTitleMapById(ctx context.Context, projectId string, requirementIdList []string) (map[string]string, error) {
	query := bson.M{"_id": bson.M{"$in": requirementIdList}}
	if projectId != "" {
		query["projectId"] = projectId
	}
	cursor, err := db.mc.Find(ctx, query,
		options.Find().SetProjection(bson.M{"_id": 1, "baseInfo.title": 1}))
	if err != nil {
		return nil, err
	}
	tmpList := []*RequirementInfoDbItem{}
	err = cursor.All(ctx, &tmpList)
	retMap := map[string]string{}
	for _, tmpItem := range tmpList {
		retMap[tmpItem.RequirementId] = tmpItem.BaseInfo.Title
	}
	return retMap, nil
}
