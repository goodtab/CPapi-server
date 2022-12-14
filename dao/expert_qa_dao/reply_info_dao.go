package expert_qa_dao

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_expert_qa_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ReplyInfoDbItem struct {
	ReplyId      string `bson:"_id"` //在msgDataDao中作为消息ID
	ProjectId    string `bson:"projectId"`
	QuestionId   string `bson:"questionId"`
	CreateUserId string `bson:"createUserId"`
	CreateTime   int64  `bson:"createTime"`
	UpdateTime   int64  `bson:"updateTime"`
	Removed      bool   `bson:"removed"`
}

func (item *ReplyInfoDbItem) ToReplyInfo(content string) *project_expert_qa_api.ReplyInfo {
	return &project_expert_qa_api.ReplyInfo{
		ReplyId:   item.ReplyId,
		ProjectId: item.ProjectId,
		BasicInfo: &project_expert_qa_api.BasicReplyInfo{
			QuestionId: item.QuestionId,
			Content:    content,
		},
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
	}
}

type _ReplyInfoDao struct {
	mc *mongo.Collection
}

func newReplyInfoDao(db *mongo.Database) (*_ReplyInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_EXPERT_QA + "reply")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"questionId", 1}, {"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ReplyInfoDao{mc: mc}, nil
}

func (db *_ReplyInfoDao) Insert(ctx context.Context, dbItem *ReplyInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ReplyInfoDao) Get(ctx context.Context, projectId, replyId string) (*ReplyInfoDbItem, error) {
	retItem := &ReplyInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": replyId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_ReplyInfoDao) Update(ctx context.Context, dbItem *ReplyInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.ReplyId, "projectId": dbItem.ProjectId}, bson.M{"$set": dbItem})
	return err
}

func (db *_ReplyInfoDao) Count(ctx context.Context, projectId, questionId string, filterRemoveFlag, removeFlag bool) (uint32, error) {
	query := bson.M{"projectId": projectId, "questionId": questionId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_ReplyInfoDao) List(ctx context.Context, projectId, questionId string, filterRemoveFlag, removeFlag bool, offset, limit int64) ([]*ReplyInfoDbItem, error) {
	query := bson.M{"projectId": projectId, "questionId": questionId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*ReplyInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ReplyInfoDao) UpdateRemoveFlag(ctx context.Context, projectId, replyId string, removeFlag bool) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": replyId, "projectId": projectId}, bson.M{"$set": bson.M{"removed": removeFlag, "updateTime": nowTime}})
	return err
}
