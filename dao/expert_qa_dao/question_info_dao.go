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

type QuestionInfoDbItem struct {
	QuestionId   string `bson:"_id"` //在msgDataDao中作为消息ID
	ProjectId    string `bson:"projectId"`
	Title        string `bson:"title"`
	ExpertUserId string `bson:"expertUserId"`
	CreateUserId string `bson:"createUserId"`
	CreateTime   int64  `bson:"createTime"`
	UpdateTime   int64  `bson:"updateTime"`
	Removed      bool   `bson:"removed"`
}

func (item *QuestionInfoDbItem) ToQuestionKeyInfo() *project_expert_qa_api.QuestionKeyInfo {
	return &project_expert_qa_api.QuestionKeyInfo{
		QuestionId:   item.QuestionId,
		ProjectId:    item.ProjectId,
		Title:        item.Title,
		ExpertUserId: item.ExpertUserId,
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
	}
}

func (item *QuestionInfoDbItem) ToQuestionInfo(content string) *project_expert_qa_api.QuestionInfo {
	return &project_expert_qa_api.QuestionInfo{
		QuestionId: item.QuestionId,
		ProjectId:  item.ProjectId,
		BasicInfo: &project_expert_qa_api.BasicQuestionInfo{
			Title:        item.Title,
			Content:      content,
			ExpertUserId: item.ExpertUserId,
		},
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
	}
}

type ListQuestionParam struct {
	ProjectId            string
	FilterByExpertUserId bool
	ExpertUserId         string
	FilterByRemoved      bool
	Removed              bool
}

func (p *ListQuestionParam) genQuery() bson.M {
	query := bson.M{
		"projectId": p.ProjectId,
	}
	if p.FilterByExpertUserId {
		query["expertUserId"] = p.ExpertUserId
	}
	if p.FilterByRemoved {
		query["removed"] = p.Removed
	}
	return query
}

type _QuestionInfoDao struct {
	mc *mongo.Collection
}

func newQuestionInfoDao(db *mongo.Database) (*_QuestionInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_EXPERT_QA + "question")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"updateTime", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"expertUserId", 1}, {"updateTime", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_QuestionInfoDao{mc: mc}, nil
}

func (db *_QuestionInfoDao) Insert(ctx context.Context, dbItem *QuestionInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_QuestionInfoDao) Update(ctx context.Context, dbItem *QuestionInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.QuestionId, "projectId": dbItem.ProjectId},
		bson.M{"$set": dbItem})
	return err
}

func (db *_QuestionInfoDao) Get(ctx context.Context, projectId, questionId string) (*QuestionInfoDbItem, error) {
	retItem := &QuestionInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": questionId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_QuestionInfoDao) Count(ctx context.Context, listParam *ListQuestionParam) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, listParam.genQuery())
	return uint32(count), err
}

func (db *_QuestionInfoDao) List(ctx context.Context, listParam *ListQuestionParam, offset, limit int64) ([]*QuestionInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, listParam.genQuery(), options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*QuestionInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_QuestionInfoDao) ListById(ctx context.Context, projectId string, questionIdList []string) ([]*QuestionInfoDbItem, error) {
	if len(questionIdList) == 0 {
		return []*QuestionInfoDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": questionIdList}, "projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*QuestionInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_QuestionInfoDao) UpdateRemoveFlag(ctx context.Context, projectId, questionId string, removeFlag bool) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": questionId, "projectId": projectId}, bson.M{"$set": bson.M{"removed": removeFlag, "updateTime": nowTime}})
	return err
}
