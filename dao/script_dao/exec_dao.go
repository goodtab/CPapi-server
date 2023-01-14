package script_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type EnvParamDbItem struct {
	EnvName  string `bson:"envName"`
	EnvValue string `bson:"envValue"`
}

type ExecParamDbItem struct {
	EnvParamList []EnvParamDbItem `bson:"envParamList"`
	ArgParamList []string         `bson:"argParamList"`
}

type ExecInfoDbItem struct {
	ExecId        string          `bson:"_id"`
	ProjectId     string          `bson:"projectId"`
	ScriptSuiteId string          `bson:"scriptSuiteId"`
	ScriptTime    int64           `bson:"scriptTime"`
	ExecUserId    string          `bson:"execUserId"`
	ExecTime      int64           `bson:"execTime"`
	ExecState     int32           `bson:"execState"`
	ExecParam     ExecParamDbItem `bson:"execParam"`
}

func (item *ExecInfoDbItem) ToExecInfo() *robot_script_api.ExecInfo {
	envParamList := []*robot_script_api.EnvParam{}
	for _, envParam := range item.ExecParam.EnvParamList {
		envParamList = append(envParamList, &robot_script_api.EnvParam{
			EnvName:  envParam.EnvName,
			EnvValue: envParam.EnvValue,
		})
	}
	return &robot_script_api.ExecInfo{
		ExecId:        item.ExecId,
		ProjectId:     item.ProjectId,
		ScriptSuiteId: item.ScriptSuiteId,
		ScriptTime:    item.ScriptTime,
		ExecUserId:    item.ExecUserId,
		ExecTime:      item.ExecTime,
		ExecState:     robot_script_api.EXEC_STATE(item.ExecState),
		ExecParam: &robot_script_api.ExecParam{
			EnvParamList: envParamList,
			ArgParamList: item.ExecParam.ArgParamList,
		},
	}
}

type _ExecInfoDao struct {
	mc *mongo.Collection
}

func newExecInfoDao(db *mongo.Database) (*_ExecInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_SCRIPT + "exec")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"scriptSuiteId", 1}, {"execTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ExecInfoDao{mc: mc}, nil
}

func (db *_ExecInfoDao) Insert(ctx context.Context, dbItem *ExecInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ExecInfoDao) UpdateState(ctx context.Context, projectId, scriptSuiteId, execId string, state int32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "scriptSuiteId": scriptSuiteId, "_id": execId},
		bson.M{"$set": bson.M{"execState": state}})
	return err
}

func (db *_ExecInfoDao) Count(ctx context.Context, projectId, scriptSuiteId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "scriptSuiteId": scriptSuiteId})
	return uint32(count), err
}

func (db *_ExecInfoDao) List(ctx context.Context, projectId, scriptSuiteId string, offset, limit int64) ([]*ExecInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "scriptSuiteId": scriptSuiteId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"execTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExecInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ExecInfoDao) DistinctExecId(ctx context.Context, projectId, scriptSuiteId string) ([]string, error) {
	itemList, err := db.mc.Distinct(ctx, "_id", bson.M{"projectId": projectId, "scriptSuiteId": scriptSuiteId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, item := range itemList {
		retList = append(retList, item.(string))
	}
	return retList, nil
}

func (db *_ExecInfoDao) Exist(ctx context.Context, projectId, scriptSuiteId, execId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "scriptSuiteId": scriptSuiteId, "_id": execId})
	return count > 0, err
}

func (db *_ExecInfoDao) Get(ctx context.Context, projectId, scriptSuiteId, execId string) (*ExecInfoDbItem, error) {
	retItem := &ExecInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"projectId": projectId, "scriptSuiteId": scriptSuiteId, "_id": execId}).Decode(retItem)
	return retItem, err
}

func (db *_ExecInfoDao) RemoveByScriptSuite(ctx context.Context, projectId, scriptSuiteId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "scriptSuiteId": scriptSuiteId})
	return err
}
