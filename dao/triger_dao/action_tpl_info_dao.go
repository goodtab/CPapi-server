//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_tpl_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/protobuf/proto"
)

type ExtraAttrDefineDbItem struct {
	Key  string `bson:"key"`
	Desc string `bson:"desc"`
}

type ActionTplInfoDbItem struct {
	ActionTplId         string                  `bson:"_id"`
	ActionTplName       string                  `bson:"actionTplName"`
	TrigerTypeIdList    []string                `bson:"trigerTypeIdList"`
	FilterData          []byte                  `bson:"filterData"`
	PermData            []byte                  `bson:"permData"`
	ExtraAttrDefineList []ExtraAttrDefineDbItem `bson:"extraAttrDefineList"`
	ScriptContent       string                  `bson:"scriptContent"`
	CreateTime          int64                   `bson:"createTime"`
	UpdateTime          int64                   `bson:"updateTime"`
}

func (item *ActionTplInfoDbItem) ToActionTplInfo() (*triger_action_tpl_api.ActionTplInfo, error) {
	filter := &triger_action_tpl_api.ActionFilter{}
	err := proto.Unmarshal(item.FilterData, filter)
	if err != nil {
		return nil, err
	}
	perm := &triger_action_tpl_api.ScriptPerm{}
	err = proto.Unmarshal(item.PermData, perm)
	if err != nil {
		return nil, err
	}

	extraDefineList := []*triger_action_tpl_api.ExtraAttrDefine{}

	for _, attrDefine := range item.ExtraAttrDefineList {
		extraDefineList = append(extraDefineList, &triger_action_tpl_api.ExtraAttrDefine{
			Key:  attrDefine.Key,
			Desc: attrDefine.Desc,
		})
	}

	return &triger_action_tpl_api.ActionTplInfo{
		ActionTplId:         item.ActionTplId,
		ActionTplName:       item.ActionTplName,
		TrigerTypeIdList:    item.TrigerTypeIdList,
		Filter:              filter,
		Perm:                perm,
		ExtraAttrDefineList: extraDefineList,
		ScriptContent:       item.ScriptContent,
		CreateTime:          item.CreateTime,
		UpdateTime:          item.UpdateTime,
	}, nil
}

type _ActionTplInfoDao struct {
	mc *mongo.Collection
}

func newActionTplInfoDao(db *mongo.Database) (*_ActionTplInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_TRIGER + "action_tpl_info")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"trigerTypeIdList", 1}, {"createTime", 1}},
		},
		{
			Keys: bson.D{{"createTime", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_ActionTplInfoDao{mc: mc}, nil
}

func (db *_ActionTplInfoDao) Insert(ctx context.Context, dbItem *ActionTplInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ActionTplInfoDao) Exist(ctx context.Context, actionTplId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": actionTplId})
	return count > 0, err
}

func (db *_ActionTplInfoDao) Get(ctx context.Context, actionTplId string) (*ActionTplInfoDbItem, error) {
	retItem := &ActionTplInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": actionTplId}).Decode(retItem)
	return retItem, err
}

func (db *_ActionTplInfoDao) Remove(ctx context.Context, actionTplId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": actionTplId})
	return err
}

func (db *_ActionTplInfoDao) Count(ctx context.Context, filterByTrigerTypeId bool, trigerTypeIdList []string) (uint32, error) {
	query := bson.M{}
	if filterByTrigerTypeId {
		query["trigerTypeIdList"] = bson.M{"$in": trigerTypeIdList}
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_ActionTplInfoDao) List(ctx context.Context, filterByTrigerTypeId bool, trigerTypeIdList []string, offset, limit int64) ([]*ActionTplInfoDbItem, error) {
	query := bson.M{}
	if filterByTrigerTypeId {
		query["trigerTypeIdList"] = bson.M{"$in": trigerTypeIdList}
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ActionTplInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ActionTplInfoDao) UpdateBasic(ctx context.Context, actionTplId, actionTplName string, trigerTypeIdList []string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": actionTplId}, bson.M{"$set": bson.M{
		"actionTplName":    actionTplName,
		"trigerTypeIdList": trigerTypeIdList,
		"updateTime":       updateTime,
	}})
	return err
}

func (db *_ActionTplInfoDao) UpdateFilter(ctx context.Context, actionTplId string, filterData []byte, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": actionTplId}, bson.M{"$set": bson.M{
		"filterData": filterData,
		"updateTime": updateTime,
	}})
	return err
}

func (db *_ActionTplInfoDao) UpdatePerm(ctx context.Context, actionTplId string, permData []byte, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": actionTplId}, bson.M{"$set": bson.M{
		"permData":   permData,
		"updateTime": updateTime,
	}})
	return err
}

func (db *_ActionTplInfoDao) UpdateScriptContent(ctx context.Context, actionTplId, scriptContent string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": actionTplId}, bson.M{"$set": bson.M{
		"scriptContent": scriptContent,
		"updateTime":    updateTime,
	}})
	return err
}

func (db *_ActionTplInfoDao) UpdateExtraAttrDefine(ctx context.Context, actionTplId string, extraAttrDefineList []ExtraAttrDefineDbItem, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": actionTplId}, bson.M{"$set": bson.M{
		"extraAttrDefineList": extraAttrDefineList,
		"updateTime":          updateTime,
	}})
	return err
}
