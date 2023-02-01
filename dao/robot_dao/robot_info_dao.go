package robot_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/robot_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicRobotInfoDbItem struct {
	Name string `bson:"name"`
}

type RobotCapDbItem struct {
	Earthly    bool `bson:"earthly"`
	Artifact   bool `bson:"artifact"`
	DenoScript bool `bson:"denoScript"`
	PushImage  bool `bson:"pushImage"`
}

type RobotInfoDbItem struct {
	RobotId      string               `bson:"_id"`
	ProjectId    string               `bson:"projectId"`
	BasicInfo    BasicRobotInfoDbItem `bson:"basicInfo"`
	CreateUserId string               `bson:"createUserId"`
	CreateTime   int64                `bson:"createTime"`
	UpdateUserId string               `bson:"updateUserId"`
	UpdateTime   int64                `bson:"updateTime"`
	MetricCount  uint32               `bson:"metricCount"`
	Token        string               `bson:"token"`
	RobotVersion string               `bson:"robotVersion"`
	RobotCap     RobotCapDbItem       `bson:"robotCap"`
}

func (item *RobotInfoDbItem) ToRobotInfo(accessMemberIdList []string, canMetric, online bool) *robot_api.RobotInfo {
	robotVersion := item.RobotVersion
	robotCap := &robot_api.RobotCap{
		Earthly:    item.RobotCap.Earthly,
		Artifact:   item.RobotCap.Artifact,
		DenoScript: item.RobotCap.DenoScript,
		PushImage:  item.RobotCap.PushImage,
	}
	if !online {
		robotVersion = ""
		robotCap = &robot_api.RobotCap{}
	}
	return &robot_api.RobotInfo{
		RobotId:   item.RobotId,
		ProjectId: item.ProjectId,
		BasicInfo: &robot_api.BasicRobotInfo{
			Name: item.BasicInfo.Name,
		},
		AccessMemberIdList: accessMemberIdList,
		Online:             online,
		CreateUserId:       item.CreateUserId,
		CreateTime:         item.CreateTime,
		UpdateUserId:       item.UpdateUserId,
		UpdateTime:         item.UpdateTime,
		MetricCount:        item.MetricCount,
		RobotVersion:       robotVersion,
		RobotCap:           robotCap,
		CanMetric:          canMetric,
	}
}

type _RobotInfoDao struct {
	mc *mongo.Collection
}

func newRobotInfoDao(db *mongo.Database) (*_RobotInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROBOT + "info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_RobotInfoDao{mc: mc}, nil
}

func (db *_RobotInfoDao) Insert(ctx context.Context, dbItem *RobotInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RobotInfoDao) UpdateBasicInfo(ctx context.Context, projectId, robotId string, dbItem *BasicRobotInfoDbItem, updateUserId string, nowTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": robotId, "projectId": projectId},
		bson.M{"$set": bson.M{"basicInfo": dbItem, "updateUserId": updateUserId, "updateTime": nowTime}})
	return err
}

func (db *_RobotInfoDao) Count(ctx context.Context, projectId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId})
	return uint32(count), err
}

func (db *_RobotInfoDao) CountById(ctx context.Context, projectId string, robotIdList []string) (uint32, error) {
	if len(robotIdList) == 0 {
		return 0, nil
	}
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": robotIdList}})
	return uint32(count), err
}

func (db *_RobotInfoDao) List(ctx context.Context, projectId string, offset, limit int64) ([]*RobotInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*RobotInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RobotInfoDao) ListById(ctx context.Context, projectId string, robotIdList []string, offset, limit int64) ([]*RobotInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": robotIdList}}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*RobotInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RobotInfoDao) Remove(ctx context.Context, projectId, robotId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": robotId, "projectId": projectId})
	return err
}

func (db *_RobotInfoDao) Get(ctx context.Context, projectId, robotId string) (*RobotInfoDbItem, error) {
	retItem := &RobotInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": robotId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_RobotInfoDao) Exist(ctx context.Context, projectId, robotId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": robotId, "projectId": projectId})
	return count > 0, err
}

func (db *_RobotInfoDao) UpdateToken(ctx context.Context, projectId, robotId, token string, updateUserId string, nowTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": robotId, "projectId": projectId},
		bson.M{"$set": bson.M{"token": token, "updateUserId": updateUserId, "updateTime": nowTime}})
	return err
}

func (db *_RobotInfoDao) UpdateMetricCount(ctx context.Context, projectId, robotId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": robotId, "projectId": projectId},
		bson.M{"$set": bson.M{"metricCount": count}})
	return err
}

func (db *_RobotInfoDao) UpdateRunnerCount(ctx context.Context, projectId, robotId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": robotId, "projectId": projectId},
		bson.M{"$set": bson.M{"runnerCount": count}})
	return err
}

func (db *_RobotInfoDao) UpdateVersionAndCap(ctx context.Context, projectId, robotId, version string, capDbItem *RobotCapDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": robotId, "projectId": projectId},
		bson.M{"$set": bson.M{"robotVersion": version, "robotCap": capDbItem}})
	return err
}
