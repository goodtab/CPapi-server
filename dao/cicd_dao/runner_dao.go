package cicd_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ExecRunnerDbItem struct {
	RunnerId     string `bson:"_id"`
	ProjectId    string `bson:"projectId"`
	Hostname     string `bson:"hostname"`
	ServAddr     string `bson:"servAddr"`
	PlatFormType uint32 `bson:"platFormType"`
	TimeStamp    int64  `bson:"timeStamp"`
}

func (item *ExecRunnerDbItem) ToExecRunner() *project_cicd_api.ExecRunner {
	return &project_cicd_api.ExecRunner{
		RunnerId:     item.RunnerId,
		Hostname:     item.Hostname,
		ServAddr:     item.ServAddr,
		PlatFormType: project_cicd_api.PLATFORM_TYPE(item.PlatFormType),
	}
}

type _RunnerDao struct {
	mc *mongo.Collection
}

func newRunnerDao(db *mongo.Database) (*_RunnerDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_CICD + "runner")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_RunnerDao{mc: mc}, nil
}

func (db *_RunnerDao) Insert(ctx context.Context, dbItem *ExecRunnerDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RunnerDao) Exist(ctx context.Context, projectId, runnerId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": runnerId})
	return count > 0, err
}

func (db *_RunnerDao) Get(ctx context.Context, projectId, runnerId string) (*ExecRunnerDbItem, error) {
	retItem := &ExecRunnerDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"projectId": projectId, "_id": runnerId}).Decode(retItem)
	return retItem, err
}

func (db *_RunnerDao) Update(ctx context.Context, projectId, runnerId, hostname, servAddr string, platFormType uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "_id": runnerId}, bson.M{"$set": bson.M{
		"hostname":     hostname,
		"servAddr":     servAddr,
		"platFormType": platFormType,
	}})
	return err
}

func (db *_RunnerDao) Remove(ctx context.Context, projectId, runnerId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"projectId": projectId, "_id": runnerId})
	return err
}

func (db *_RunnerDao) List(ctx context.Context, projectId string) ([]*ExecRunnerDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExecRunnerDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RunnerDao) ListById(ctx context.Context, projectId string, runnerIdList []string) ([]*ExecRunnerDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": runnerIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*ExecRunnerDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
