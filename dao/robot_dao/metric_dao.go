package robot_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/robot_metric_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type MetricLabelDbItem struct {
	Label    string `bson:"label"`
	Name     string `bson:"name"`
	UnitType int32  `bson:"UnitType"`
}

type MetricDbItem struct {
	MetricId  string              `bson:"_id"`
	RobotId   string              `bson:"robotId"`
	Name      string              `bson:"name"`
	LabelList []MetricLabelDbItem `bson:"labelList"`
	SortIndex int                 `bson:"sortIndex"`
}

func (item *MetricDbItem) ToMetric() *robot_metric_api.Metric {
	labelList := []*robot_metric_api.MetricLabel{}
	for _, labelItem := range item.LabelList {
		labelList = append(labelList, &robot_metric_api.MetricLabel{
			Label:    labelItem.Label,
			Name:     labelItem.Name,
			UnitType: robot_metric_api.METRIC_UNIT_TYPE(labelItem.UnitType),
		})
	}
	return &robot_metric_api.Metric{
		MetricId:  item.MetricId,
		RobotId:   item.RobotId,
		Name:      item.Name,
		LabelList: labelList,
	}
}

type _MetricDao struct {
	mc *mongo.Collection
}

func newMetricDao(db *mongo.Database) (*_MetricDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROBOT + "metric")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"robotId", 1}},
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

func (db *_MetricDao) List(ctx context.Context, robotId string) ([]*MetricDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"robotId": robotId}, options.Find().SetSort(bson.M{"sortIndex": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*MetricDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_MetricDao) RemoveByRobot(ctx context.Context, robotId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"robotId": robotId})
	return err
}
