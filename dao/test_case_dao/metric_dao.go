package test_case_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicMetricDbItem struct {
	Desc  string  `bson:"desc"`
	Value float32 `bson:"value"`
}

type MetricDbItem struct {
	MetricId     string            `bson:"_id"`
	EntryId      string            `bson:"entryId"`
	ProjectId    string            `bson:"projectId"`
	BasicMetric  BasicMetricDbItem `bson:"basicMetric"`
	CreateTime   int64             `bson:"createTime"`
	CreateUserId string            `bson:"createUserId"`
	UpdateTime   int64             `bson:"updateTime"`
	UpdateUserId string            `bson:"updateUserId"`
}

func (item *MetricDbItem) ToMetric() *project_test_case_api.Metric {
	return &project_test_case_api.Metric{
		MetricId:  item.MetricId,
		EntryId:   item.EntryId,
		ProjectId: item.ProjectId,
		BasicMetric: &project_test_case_api.BasicMetric{
			Desc:  item.BasicMetric.Desc,
			Value: item.BasicMetric.Value,
		},
		CreateTime:   item.CreateTime,
		CreateUserId: item.CreateUserId,
		UpdateTime:   item.UpdateTime,
		UpdateUserId: item.UpdateUserId,
	}
}

type _MetricDao struct {
	mc *mongo.Collection
}

func newMetricDao(db *mongo.Database) (*_MetricDao, error) {
	mc := db.Collection(db_ns.DB_NS_TEST_CASE + "metric")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"entryId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_MetricDao{mc: mc}, nil
}

func (db *_MetricDao) Insert(ctx context.Context, dbItem *MetricDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_MetricDao) Exist(ctx context.Context, projectId, entryId, metricId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": metricId, "projectId": projectId, "entryId": entryId})
	return count > 0, err
}

func (db *_MetricDao) Get(ctx context.Context, projectId, entryId, metricId string) (*MetricDbItem, error) {
	retItem := &MetricDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": metricId, "projectId": projectId, "entryId": entryId}).Decode(retItem)
	return retItem, err
}

func (db *_MetricDao) ListByEntry(ctx context.Context, projectId, entryId string) ([]*MetricDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "entryId": entryId}, options.Find().SetSort(bson.M{"createTime": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*MetricDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MetricDao) UpdateBasicMetric(ctx context.Context, projectId, entryId, metricId string, dbItem *BasicMetricDbItem, nowTime int64, updateUserId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": metricId, "projectId": projectId, "entryId": entryId},
		bson.M{"$set": bson.M{
			"basicMetric":  dbItem,
			"updateTime":   nowTime,
			"updateUserId": updateUserId,
		}})
	return err
}

func (db *_MetricDao) Remove(ctx context.Context, projectId, entryId, metricId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": metricId, "projectId": projectId, "entryId": entryId})
	return err
}

func (db *_MetricDao) RemoveByEntry(ctx context.Context, projectId, entryId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "entryId": entryId})
	return err
}
