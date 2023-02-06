package earthly_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/robot_earthly_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ParamDbItem struct {
	Name  string `bson:"name"`
	Value string `bson:"value"`
}

type ExecInfoDbItem struct {
	ExecId     string        `bson:"_id"`
	ProjectId  string        `bson:"projectId"`
	RepoId     string        `bson:"repoId"`
	ActionId   string        `bson:"actionId"`
	ExecUserId string        `bson:"execUserId"`
	ExecTime   int64         `bson:"execTime"`
	ExecState  int32         `bson:"execState"`
	Branch     string        `bson:"branch"`
	ParamList  []ParamDbItem `bson:"paramList"`

	PushImage bool `bson:"pushImage"`
}

func (item *ExecInfoDbItem) ToExecInfo(artifactList []*robot_earthly_api.ArtifactInfo) *robot_earthly_api.ExecInfo {
	paramList := []*robot_earthly_api.Param{}
	if item.ParamList != nil {
		for _, p := range item.ParamList {
			paramList = append(paramList, &robot_earthly_api.Param{
				Name:  p.Name,
				Value: p.Value,
			})
		}
	}
	return &robot_earthly_api.ExecInfo{
		ExecId:       item.ExecId,
		ProjectId:    item.ProjectId,
		RepoId:       item.RepoId,
		ActionId:     item.ActionId,
		ExecUserId:   item.ExecUserId,
		ExecTime:     item.ExecTime,
		ExecState:    robot_earthly_api.EXEC_STATE(item.ExecState),
		Branch:       item.Branch,
		ParamList:    paramList,
		ArtifactList: artifactList,
		PushImage:    item.PushImage,
	}
}

type _ExecInfoDao struct {
	mc *mongo.Collection
}

func newExecInfoDao(db *mongo.Database) (*_ExecInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_EARTHLY + "exec")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"actionId", 1}, {"execTime", 1}},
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

func (db *_ExecInfoDao) UpdateState(ctx context.Context, projectId, repoId, actionId, execId string, state int32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"projectId": projectId, "repoId": repoId, "actionId": actionId, "_id": execId},
		bson.M{"$set": bson.M{"execState": state}})
	return err
}

func (db *_ExecInfoDao) Count(ctx context.Context, projectId, repoId, actionId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "repoId": repoId, "actionId": actionId})
	return uint32(count), err
}

func (db *_ExecInfoDao) List(ctx context.Context, projectId, repoId, actionId string, offset, limit int64) ([]*ExecInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "repoId": repoId, "actionId": actionId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"execTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExecInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ExecInfoDao) Exist(ctx context.Context, projectId, repoId, actionId, execId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "repoId": repoId, "actionId": actionId, "_id": execId})
	return count > 0, err
}

func (db *_ExecInfoDao) Get(ctx context.Context, projectId, repoId, actionId, execId string) (*ExecInfoDbItem, error) {
	retItem := &ExecInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"projectId": projectId, "repoId": repoId, "actionId": actionId, "_id": execId}).Decode(retItem)
	return retItem, err
}

func (db *_ExecInfoDao) RemoveByAction(ctx context.Context, projectId, repoId, actionId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "repoId": repoId, "actionId": actionId})
	return err
}
