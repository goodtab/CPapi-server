//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_state_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type NodeTopicStateDbItem struct {
	State uint32 `bson:"state"`
	Title string `bson:"string"`
}

type NodeTodoStateItemDbItem struct {
	TodoId string `bson:"todoId"`
	Title  string `bson:"title"`
}

type NodeTodoListStateDbItem struct {
	DoneList []NodeTodoStateItemDbItem `bson:"doneList"`
}

type BasicStateInfoDbItem struct {
	TopicState    *NodeTopicStateDbItem    `bson:"topicState"`
	TodoListState *NodeTodoListStateDbItem `bson:"todoListState"`
}

type StateInfoDbItem struct {
	ItemId    string               `bson:"_id"` //自动生成
	RoadmapId string               `bson:"roadmapId"`
	NodeId    string               `bson:"nodeId"`
	UserId    string               `bson:"userId"`
	TimeStamp int64                `bson:"timeStamp"`
	BasicInfo BasicStateInfoDbItem `bson:"basicInfo"`
}

func (item *StateInfoDbItem) ToStateInfo() *roadmap_state_api.StateInfo {
	retItem := &roadmap_state_api.StateInfo{
		RoadmapId: item.RoadmapId,
		NodeId:    item.NodeId,
		TimeStamp: item.TimeStamp,
		BasicInfo: &roadmap_state_api.BasicStateInfo{},
	}
	if item.BasicInfo.TopicState != nil {
		retItem.BasicInfo.StateData = &roadmap_state_api.BasicStateInfo_TopicState{
			TopicState: &roadmap_state_api.NodeTopicState{
				State: roadmap_state_api.TOPIC_STATE_TYPE(item.BasicInfo.TopicState.State),
				Title: item.BasicInfo.TopicState.Title,
			},
		}
	} else if item.BasicInfo.TodoListState != nil {
		doneList := []*roadmap_state_api.NodeTodoStateItem{}
		for _, todoItem := range item.BasicInfo.TodoListState.DoneList {
			doneList = append(doneList, &roadmap_state_api.NodeTodoStateItem{
				TodoId: todoItem.TodoId,
				Title:  todoItem.Title,
			})
		}
		retItem.BasicInfo.StateData = &roadmap_state_api.BasicStateInfo_TodoListState{
			TodoListState: &roadmap_state_api.NodeTodoListState{
				DoneList: doneList,
			},
		}
	}
	return retItem
}

type _StateDao struct {
	mc *mongo.Collection
}

func newStateDao(db *mongo.Database) (*_StateDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROADMAP + "state")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"roadmapId", 1}, {"userId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_StateDao{mc: mc}, nil
}
