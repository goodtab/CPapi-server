//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_action_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/protobuf/proto"
)

type ExecOptionDbItem struct {
	FiterByLabel bool     `bson:"fiterByLabel"`
	LableList    []string `bson:"lableList"`
	AllExec      bool     `bson:"allExec"`
}

type ActionInfoDbItem struct {
	ActionId      string           `bson:"_id"`
	ActionName    string           `bson:"actionName"`
	TrigerId      string           `bson:"trigerId"`
	FilterData    []byte           `bson:"filterData"`
	PermData      []byte           `bson:"permData"`
	ScriptContent string           `bson:"scriptContent"`
	ExtraAttrList []string         `bson:"extraAttrList"`
	ExecOption    ExecOptionDbItem `bson:"execOption"`
	CreateTime    int64            `bson:"createTime"`
	CreateUserId  string           `bson:"createUserId"`
	UpdateTime    int64            `bson:"updateTime"`
	UpdateUserId  string           `bson:"updateUserId"`
	ExecCount     uint32           `bson:"execCount"`
}

func (item *ActionInfoDbItem) ToActionInfo() (*project_triger_action_api.ActionInfo, error) {
	filter := &project_triger_action_api.ActionFilter{}
	err := proto.Unmarshal(item.FilterData, filter)
	if err != nil {
		return nil, err
	}
	perm := &project_triger_action_api.ScriptPerm{}
	err = proto.Unmarshal(item.PermData, perm)
	if err != nil {
		return nil, err
	}

	return &project_triger_action_api.ActionInfo{
		ActionId:      item.ActionId,
		ActionName:    item.ActionName,
		TrigerId:      item.TrigerId,
		Filter:        filter,
		Perm:          perm,
		ScriptContent: item.ScriptContent,
		ExtraAttrList: item.ExtraAttrList,
		ExecOption: &project_triger_action_api.ExecOption{
			FiterByLabel: item.ExecOption.FiterByLabel,
			LableList:    item.ExecOption.LableList,
			AllExec:      item.ExecOption.AllExec,
		},
		CreateTime:   item.CreateTime,
		CreateUserId: item.CreateUserId,
		UpdateTime:   item.UpdateTime,
		UpdateUserId: item.UpdateUserId,
		ExecCount:    item.ExecCount,
	}, nil
}

type _ActionInfoDao struct {
	mc *mongo.Collection
}

func newActionInfoDao(db *mongo.Database) (*_ActionInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_TRIGER + "action_info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"trigerId", 1}, {"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ActionInfoDao{mc: mc}, nil
}

func (db *_ActionInfoDao) Insert(ctx context.Context, dbItem *ActionInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ActionInfoDao) Exist(ctx context.Context, trigerId, actionId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"trigerId": trigerId, "_id": actionId})
	return count > 0, err
}

func (db *_ActionInfoDao) Get(ctx context.Context, trigerId, actionId string) (*ActionInfoDbItem, error) {
	retItem := &ActionInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"trigerId": trigerId, "_id": actionId}).Decode(retItem)
	return retItem, err
}

func (db *_ActionInfoDao) Remove(ctx context.Context, trigerId, actionId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"trigerId": trigerId, "_id": actionId})
	return err
}

func (db *_ActionInfoDao) RemoveByTriger(ctx context.Context, trigerId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"trigerId": trigerId})
	return err
}

func (db *_ActionInfoDao) UpdateName(ctx context.Context, trigerId, actionId, actionName, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"trigerId": trigerId, "_id": actionId},
		bson.M{"$set": bson.M{
			"actionName":   actionName,
			"updateUserId": updateUserId,
			"updateTime":   updateTime,
		}})
	return err
}

func (db *_ActionInfoDao) UpdateScript(ctx context.Context, trigerId, actionId, scriptContent, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"trigerId": trigerId, "_id": actionId},
		bson.M{"$set": bson.M{
			"scriptContent": scriptContent,
			"updateUserId":  updateUserId,
			"updateTime":    updateTime,
		}})
	return err
}

func (db *_ActionInfoDao) UpdateFilter(ctx context.Context, trigerId, actionId string, filterData []byte, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"trigerId": trigerId, "_id": actionId},
		bson.M{"$set": bson.M{
			"filterData":   filterData,
			"updateUserId": updateUserId,
			"updateTime":   updateTime,
		}})
	return err
}

func (db *_ActionInfoDao) UpdatePerm(ctx context.Context, trigerId, actionId string, permData []byte, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"trigerId": trigerId, "_id": actionId},
		bson.M{"$set": bson.M{
			"permData":     permData,
			"updateUserId": updateUserId,
			"updateTime":   updateTime,
		}})
	return err
}

func (db *_ActionInfoDao) UpdateExtraAttrList(ctx context.Context, trigerId, actionId string, extraAttrList []string, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"trigerId": trigerId, "_id": actionId},
		bson.M{"$set": bson.M{
			"extraAttrList": extraAttrList,
			"updateUserId":  updateUserId,
			"updateTime":    updateTime,
		}})
	return err
}

func (db *_ActionInfoDao) UpdateExecOption(ctx context.Context, trigerId, actionId string, dbItem ExecOptionDbItem, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"trigerId": trigerId, "_id": actionId},
		bson.M{"$set": bson.M{
			"execOption":   dbItem,
			"updateUserId": updateUserId,
			"updateTime":   updateTime,
		}})
	return err
}

func (db *_ActionInfoDao) UpdateExecCount(ctx context.Context, trigerId, actionId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"trigerId": trigerId, "_id": actionId},
		bson.M{"$set": bson.M{
			"execCount": count,
		}})
	return err
}

func (db *_ActionInfoDao) Count(ctx context.Context, trigerId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"trigerId": trigerId})
	return uint32(count), err
}

func (db *_ActionInfoDao) List(ctx context.Context, trigerId string, offset, limit int64) ([]*ActionInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"trigerId": trigerId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ActionInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
