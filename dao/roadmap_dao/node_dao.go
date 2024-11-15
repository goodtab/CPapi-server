//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package roadmap_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/roadmap_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type NodeDataTextDbItem struct {
	FontSize   uint32 `bson:"fontSize"`
	FontWeight uint32 `bson:"fontWeight"`
	FontColor  string `bson:"fontColor"`
	Content    string `bson:"content"`
}

type NodeDataTopicDbItem struct {
	FontSize   uint32 `bson:"fontSize"`
	FontWeight uint32 `bson:"fontWeight"`
	FontColor  string `bson:"fontColor"`
	Title      string `bson:"title"`
	BgColor    string `bson:"bgColor"`
}

type NodeTodoItemDbItem struct {
	TodoId string `bson:"todoId"`
	Title  string `bson:"title"`
}

type NodeDataTodoListDbItem struct {
	ItemList []NodeTodoItemDbItem `bson:"itemList"`
}

type NodeDataGroupDbItem struct {
	BgColor      string `bson:"bgColor"`
	BorderColor  string `bson:"borderColor"`
	BorderRadius uint32 `bson:"borderRadius"`
}

type BasicNodeInfoDbItem struct {
	NodeType uint32  `bson:"nodeType"`
	W        float32 `bson:"w"`
	H        float32 `bson:"h"`
	X        float32 `bson:"x"`
	Y        float32 `bson:"y"`

	TextData     *NodeDataTextDbItem     `bson:"textData"`
	TopicData    *NodeDataTopicDbItem    `bson:"topicData"`
	TodoListData *NodeDataTodoListDbItem `bson:"todoListData"`
	GroupData    *NodeDataGroupDbItem    `bson:"groupData"`
}

type NodeInfoDbItem struct {
	ItemId    string              `bson:"_id"` //自动生成
	NodeId    string              `bson:"nodeId"`
	BasicInfo BasicNodeInfoDbItem `bson:"basicInfo"`
	RoadmapId string              `bson:"roadmapId"`
}

func (item *NodeInfoDbItem) ToNodeInfo() *roadmap_api.NodeInfo {
	retItem := &roadmap_api.NodeInfo{
		NodeId: item.NodeId,
		BasicInfo: &roadmap_api.BasicNodeInfo{
			NodeType: roadmap_api.NODE_TYPE(item.BasicInfo.NodeType),
			NodeSize: &roadmap_api.NodeSize{
				W: item.BasicInfo.W,
				H: item.BasicInfo.H,
			},
			NodePosition: &roadmap_api.NodePosition{
				X: item.BasicInfo.X,
				Y: item.BasicInfo.Y,
			},
		},
		RoadmapId: item.RoadmapId,
	}
	if item.BasicInfo.NodeType == uint32(roadmap_api.NODE_TYPE_NODE_LABEL) || item.BasicInfo.NodeType == uint32(roadmap_api.NODE_TYPE_NODE_TEXT) {
		if item.BasicInfo.TextData == nil {
			item.BasicInfo.TextData = &NodeDataTextDbItem{
				FontSize:   14,
				FontWeight: 500,
				FontColor:  "black",
				Content:    "",
			}
		}
		retItem.BasicInfo.NodeData = &roadmap_api.BasicNodeInfo_TextData{
			TextData: &roadmap_api.NodeDataText{
				FontSize:   item.BasicInfo.TextData.FontSize,
				FontWeight: item.BasicInfo.TextData.FontWeight,
				FontColor:  item.BasicInfo.TextData.FontColor,
				Content:    item.BasicInfo.TextData.Content,
			},
		}
	} else if item.BasicInfo.NodeType == uint32(roadmap_api.NODE_TYPE_NODE_TOPIC) || item.BasicInfo.NodeType == uint32(roadmap_api.NODE_TYPE_NODE_SUB_TOPIC) {
		if item.BasicInfo.TopicData == nil {
			item.BasicInfo.TopicData = &NodeDataTopicDbItem{
				FontSize:   14,
				FontWeight: 500,
				FontColor:  "black",
				Title:      "",
				BgColor:    "white",
			}
		}
		retItem.BasicInfo.NodeData = &roadmap_api.BasicNodeInfo_TopicData{
			TopicData: &roadmap_api.NodeDataTopic{
				FontSize:   item.BasicInfo.TopicData.FontSize,
				FontWeight: item.BasicInfo.TopicData.FontWeight,
				FontColor:  item.BasicInfo.TopicData.FontColor,
				Title:      item.BasicInfo.TopicData.Title,
				BgColor:    item.BasicInfo.TopicData.BgColor,
			},
		}
	} else if item.BasicInfo.NodeType == uint32(roadmap_api.NODE_TYPE_NODE_TODO_LIST) {
		if item.BasicInfo.TodoListData == nil {
			item.BasicInfo.TodoListData = &NodeDataTodoListDbItem{
				ItemList: []NodeTodoItemDbItem{},
			}
		}
		todoList := []*roadmap_api.NodeTodoItem{}
		for _, todoItem := range item.BasicInfo.TodoListData.ItemList {
			todoList = append(todoList, &roadmap_api.NodeTodoItem{
				TodoId: todoItem.TodoId,
				Title:  todoItem.Title,
			})
		}
		retItem.BasicInfo.NodeData = &roadmap_api.BasicNodeInfo_TodoListData{
			TodoListData: &roadmap_api.NodeDataTodoList{
				ItemList: todoList,
			},
		}
	} else if item.BasicInfo.NodeType == uint32(roadmap_api.NODE_TYPE_NODE_GROUP) {
		if item.BasicInfo.GroupData == nil {
			item.BasicInfo.GroupData = &NodeDataGroupDbItem{
				BgColor:      "white",
				BorderColor:  "black",
				BorderRadius: 0,
			}
		}
	}
	return retItem
}

type _NodeDao struct {
	mc *mongo.Collection
}

func newNodeDao(db *mongo.Database) (*_NodeDao, error) {
	mc := db.Collection(db_ns.DB_NS_ROADMAP + "node")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"roadmapId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_NodeDao{mc: mc}, nil
}
