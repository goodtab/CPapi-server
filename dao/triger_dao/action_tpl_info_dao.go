//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package triger_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_tpl_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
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

//TODO
