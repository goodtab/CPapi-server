package requirement_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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
	CreateUserId   string                    `bson:"createUserId"`
	CreateTime     int64                     `bson:"createTime"`
	UpdateUserId   string                    `bson:"updateUserId"`
	UpdateTime     int64                     `bson:"updateTime"`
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

func (db *_RequirementInfoDao) Count(ctx context.Context, projectId string, filterByCateId bool, cateId string) (uint32, error) {
	query := bson.M{"projectId": projectId}
	if filterByCateId {
		query["cateId"] = cateId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_RequirementInfoDao) List(ctx context.Context, projectId string, filterByCateId bool, cateId string, offset, limit int64) ([]*RequirementInfoDbItem, error) {
	query := bson.M{"projectId": projectId}
	if filterByCateId {
		query["cateId"] = cateId
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*RequirementInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RequirementInfoDao) Remove(ctx context.Context, projectId, cateId, requirementId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": requirementId, "projectId": projectId, "cateId": cateId})
	return err
}
