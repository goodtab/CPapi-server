package cicd_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ExecAgentDbItem struct {
	AgentId      string `bson:"_id"`
	ProjectId    string `bson:"projectId"`
	ServAddr     string `bson:"servAddr"`
	PlatFormType uint32 `bson:"platFormType"`
	TimeStamp    int64  `bson:"timeStamp"`
}

func (item *ExecAgentDbItem) ToExecAgent() *project_cicd_api.ExecAgent {
	return &project_cicd_api.ExecAgent{
		AgentId:      item.AgentId,
		ServAddr:     item.ServAddr,
		PlatFormType: project_cicd_api.PLATFORM_TYPE(item.PlatFormType),
	}
}

type _AgentDao struct {
	mc *mongo.Collection
}

func newAgentDao(db *mongo.Database) (*_AgentDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_CICD + "agent")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_AgentDao{mc: mc}, nil
}

func (db *_AgentDao) Insert(ctx context.Context, dbItem *ExecAgentDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AgentDao) Exist(ctx context.Context, projectId, agentId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "_id": agentId})
	return count > 0, err
}

func (db *_AgentDao) Get(ctx context.Context, projectId, agentId string) (*ExecAgentDbItem, error) {
	retItem := &ExecAgentDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"projectId": projectId, "_id": agentId}).Decode(retItem)
	return retItem, err
}

func (db *_AgentDao) Remove(ctx context.Context, projectId, agentId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"projectId": projectId, "_id": agentId})
	return err
}

func (db *_AgentDao) List(ctx context.Context, projectId string) ([]*ExecAgentDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExecAgentDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
