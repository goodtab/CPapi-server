package cicd_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ExecParamDbItem struct {
	Name  string `bson:"name"`
	Value string `bson:"value"`
}

type ExecResultDbItem struct {
	ExecId        string            `bson:"_id"`
	ProjectId     string            `bson:"projectId"`
	PipeLineId    string            `bson:"pipeLineId"`
	PipeLineTime  int64             `bson:"pipeLineTime"`
	RunnerId      string            `bson:"runnerId"`
	Success       bool              `bson:"success"`
	ExecStartTime int64             `bson:"execStartTime"`
	ExecStopTime  int64             `bson:"execStopTime"`
	ExecUserId    string            `bson:"execUserId"`
	ParamList     []ExecParamDbItem `bson:"paramList"`
	GitRefType    uint32            `bson:"gitRefType"`
	GitRefName    string            `bson:"gitRefName"`
}

func (item *ExecResultDbItem) ToExecResult() *project_cicd_api.ExecResult {
	paramList := []*project_cicd_api.ExecParam{}
	for _, param := range item.ParamList {
		paramList = append(paramList, &project_cicd_api.ExecParam{
			Name:  param.Name,
			Value: param.Value,
		})
	}

	return &project_cicd_api.ExecResult{
		ExecId:        item.ExecId,
		PipeLineId:    item.PipeLineId,
		PipeLineTime:  item.PipeLineTime,
		RunnerId:      item.RunnerId,
		Success:       item.Success,
		ExecStartTime: item.ExecStartTime,
		ExecStopTime:  item.ExecStopTime,
		ExecUserId:    item.ExecUserId,
		ParamList:     paramList,
		GitRefType:    project_cicd_api.GIT_REF_TYPE(item.GitRefType),
		GitRefName:    item.GitRefName,
	}
}

type _ExecResultDao struct {
	mc *mongo.Collection
}

func newExecResultDao(db *mongo.Database) (*_ExecResultDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_CICD + "exec_result")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"execStartTime", -1}},
		},
		{
			Keys: bson.D{{"pipeLineId", 1}, {"execStartTime", -1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_ExecResultDao{mc: mc}, nil
}

func (db *_ExecResultDao) Insert(ctx context.Context, dbItem *ExecResultDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ExecResultDao) Exist(ctx context.Context, execId, projectId, pipeLineId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": execId, "projectId": projectId, "pipeLineId": pipeLineId})
	return count > 0, err
}

func (db *_ExecResultDao) Get(ctx context.Context, execId, projectId, pipeLineId string) (*ExecResultDbItem, error) {
	retItem := &ExecResultDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": execId, "projectId": projectId, "pipeLineId": pipeLineId}).Decode(retItem)
	return retItem, err
}

func (db *_ExecResultDao) CountByProject(ctx context.Context, projectId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId})
	return uint32(count), err
}

func (db *_ExecResultDao) CountByPipeLine(ctx context.Context, projectId, pipeLineId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "pipeLineId": pipeLineId})
	return uint32(count), err
}

func (db *_ExecResultDao) ListByProject(ctx context.Context, projectId string, offset, limit int64) ([]*ExecResultDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"execStartTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExecResultDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ExecResultDao) ListByPipeLine(ctx context.Context, projectId, pipeLineId string, offset, limit int64) ([]*ExecResultDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "pipeLineId": pipeLineId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"execStartTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExecResultDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ExecResultDao) Update(ctx context.Context, execId, projectId, pipeLineId string, success bool, stopTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": execId, "projectId": projectId, "pipeLineId": pipeLineId}, bson.M{"$set": bson.M{
		"success":      success,
		"execStopTime": stopTime,
	}})
	return err
}

func (db *_ExecResultDao) RemoveByPipeLine(ctx context.Context, projectId, pipeLineId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "pipeLineId": pipeLineId})
	return err
}
