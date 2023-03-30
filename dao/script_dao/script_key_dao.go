package script_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ScriptSuiteKeyDbItem struct {
	ScriptSuiteId   string `bson:"_id"`
	ProjectId       string `bson:"projectId"`
	ScriptSuiteName string `bson:"scriptSuiteName"`
	ExecUser        string `bson:"execUser"`
	CreateUserId    string `bson:"createUserId"`
	CreateTime      int64  `bson:"createTime"`
	UpdateUserId    string `bson:"updateUserId"`
	UpdateTime      int64  `bson:"updateTime"`
	ExecCount       uint32 `bson:"execCount"`
}

func (item *ScriptSuiteKeyDbItem) ToScriptSuiteKey() *robot_script_api.ScriptSuiteKey {
	return &robot_script_api.ScriptSuiteKey{
		ScriptSuiteId:   item.ScriptSuiteId,
		ScriptSuiteName: item.ScriptSuiteName,
		ExecUser:        item.ExecUser,
		ExecCount:       item.ExecCount,
		CreateUserId:    item.CreateUserId,
		CreateTime:      item.CreateTime,
		UpdateUserId:    item.UpdateUserId,
		UpdateTime:      item.UpdateTime,
	}
}

type _ScriptSuiteKeyDao struct {
	mc *mongo.Collection
}

func newScriptSuiteKeyDao(db *mongo.Database) (*_ScriptSuiteKeyDao, error) {
	mc := db.Collection(db_ns.DB_NS_SCRIPT + "suite_key")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ScriptSuiteKeyDao{mc: mc}, nil
}

func (db *_ScriptSuiteKeyDao) Insert(ctx context.Context, dbItem *ScriptSuiteKeyDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ScriptSuiteKeyDao) Count(ctx context.Context, projectId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId})
	return uint32(count), err
}

func (db *_ScriptSuiteKeyDao) List(ctx context.Context, projectId string, offset, limit int64) ([]*ScriptSuiteKeyDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ScriptSuiteKeyDbItem{}
	cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ScriptSuiteKeyDao) ListById(ctx context.Context, projectId string, scriptSuiteIdList []string) ([]*ScriptSuiteKeyDbItem, error) {
	if len(scriptSuiteIdList) == 0 {
		return []*ScriptSuiteKeyDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": scriptSuiteIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*ScriptSuiteKeyDbItem{}
	cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ScriptSuiteKeyDao) Exist(ctx context.Context, projectId, scriptSuiteId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId})
	return count > 0, err
}

func (db *_ScriptSuiteKeyDao) Get(ctx context.Context, projectId, scriptSuiteId string) (*ScriptSuiteKeyDbItem, error) {
	retItem := &ScriptSuiteKeyDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_ScriptSuiteKeyDao) Remove(ctx context.Context, projectId, scriptSuiteId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId})
	return err
}

func (db *_ScriptSuiteKeyDao) UpdateExecUser(ctx context.Context, projectId, scriptSuiteId, execUser string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId},
		bson.M{"$set": bson.M{"execUser": execUser}})
	return err
}

func (db *_ScriptSuiteKeyDao) UpdateScriptSuiteName(ctx context.Context, projectId, scriptSuiteId, scriptSuiteName string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId},
		bson.M{"$set": bson.M{"scriptSuiteName": scriptSuiteName}})
	return err
}

func (db *_ScriptSuiteKeyDao) SetUpdateInfo(ctx context.Context, projectId, scriptSuiteId, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId},
		bson.M{"$set": bson.M{"updateUserId": updateUserId, "updateTime": updateTime}})
	return err
}

func (db *_ScriptSuiteKeyDao) IncExecCount(ctx context.Context, projectId, scriptSuiteId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$inc": bson.M{"execCount": 1}})
	return err
}
