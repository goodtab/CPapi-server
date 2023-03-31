package earthly_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/robot_earthly_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ParamDefDbItem struct {
	Name         string `bson:"name"`
	Desc         string `bson:"desc"`
	DefaultValue string `bson:"defaultValue"`
}

type BasicActionInfoDbItem struct {
	ActionName   string           `bson:"actionName"`
	LocalPath    string           `bson:"localPath"`
	Target       string           `bson:"target"`
	ParamDefList []ParamDefDbItem `bson:"paramDefList"`
}

func (item *BasicActionInfoDbItem) ToBasicActionInfo() *robot_earthly_api.BasicActionInfo {
	pdList := []*robot_earthly_api.ParamDef{}
	for _, pdItem := range item.ParamDefList {
		pdList = append(pdList, &robot_earthly_api.ParamDef{
			Name:         pdItem.Name,
			Desc:         pdItem.Desc,
			DefaultValue: pdItem.DefaultValue,
		})
	}
	return &robot_earthly_api.BasicActionInfo{
		ActionName:   item.ActionName,
		LocalPath:    item.LocalPath,
		Target:       item.Target,
		ParamDefList: pdList,
	}
}

type ActionInfoDbItem struct {
	ActionId     string                `bson:"_id"`
	RepoId       string                `bson:"repoId"`
	ProjectId    string                `bson:"projectId"`
	BasicInfo    BasicActionInfoDbItem `bson:"basicInfo"`
	ExecCount    uint32                `bson:"execCount"`
	CreateUserId string                `bson:"createUserId"`
	CreateTime   int64                 `bson:"createTime"`
	UpdateUserId string                `bson:"updateUserId"`
	UpdateTime   int64                 `bson:"updateTime"`
}

func (item *ActionInfoDbItem) ToActionInfo() *robot_earthly_api.ActionInfo {
	return &robot_earthly_api.ActionInfo{
		ActionId:     item.ActionId,
		RepoId:       item.RepoId,
		ProjectId:    item.ProjectId,
		BasicInfo:    item.BasicInfo.ToBasicActionInfo(),
		ExecCount:    item.ExecCount,
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		UpdateUserId: item.UpdateUserId,
		UpdateTime:   item.UpdateTime,
	}
}

type _ActionDao struct {
	mc *mongo.Collection
}

func newActionDao(db *mongo.Database) (*_ActionDao, error) {
	mc := db.Collection(db_ns.DB_NS_EARTHLY + "action")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"repoId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ActionDao{mc: mc}, nil
}

func (db *_ActionDao) Insert(ctx context.Context, dbItem *ActionInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ActionDao) UpdateBasicInfo(ctx context.Context, projectId, repoId, actionId string, dbItem *BasicActionInfoDbItem, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": actionId, "repoId": repoId, "projectId": projectId},
		bson.M{"$set": bson.M{"basicInfo": dbItem, "updateUserId": updateUserId, "updateTime": updateTime}})
	return err
}

func (db *_ActionDao) IncExecCount(ctx context.Context, projectId, repoId, actionId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": actionId, "repoId": repoId, "projectId": projectId}, bson.M{"$inc": bson.M{"execCount": 1}})
	return err
}

func (db *_ActionDao) List(ctx context.Context, projectId, repoId string) ([]*ActionInfoDbItem, error) {
	query := bson.M{"repoId": repoId, "projectId": projectId}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ActionInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ActionDao) ListById(ctx context.Context, projectId string, actionIdList []string) ([]*ActionInfoDbItem, error) {
	if len(actionIdList) == 0 {
		return []*ActionInfoDbItem{}, nil
	}
	query := bson.M{"projectId": projectId, "_id": bson.M{"$in": actionIdList}}
	cursor, err := db.mc.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	retList := []*ActionInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ActionDao) Remove(ctx context.Context, projectId, repoId, actionId string, updateUserId string, updateTime int64) (bool, error) {
	result, err := db.mc.DeleteOne(ctx, bson.M{"_id": actionId, "repoId": repoId, "projectId": projectId})
	if err != nil {
		return false, err
	}
	return result.DeletedCount > 0, nil
}

func (db *_ActionDao) Exist(ctx context.Context, projectId, repoId, actionId string) (bool, error) {
	query := bson.M{"_id": actionId, "repoId": repoId, "projectId": projectId}
	count, err := db.mc.CountDocuments(ctx, query)
	return count > 0, err
}

func (db *_ActionDao) Get(ctx context.Context, projectId, repoId, actionId string) (*ActionInfoDbItem, error) {
	query := bson.M{"_id": actionId, "repoId": repoId, "projectId": projectId}
	retItem := &ActionInfoDbItem{}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}
