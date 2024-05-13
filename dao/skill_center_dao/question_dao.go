//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_center_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_test_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SkillQuestionDbItem struct {
	QuestionId string `bson:"_id" json:"_id"`
	Content    string `bson:"content" json:"content"`
	Weight     uint32 `bson:"weight" json:"weight"`
	CateId     string `bson:"cateId" json:"cateId"`
	CreateTime int64  `bson:"createTime" json:"createTime"`
	UpdateTime int64  `bson:"updateTime" json:"updateTime"`
}

func (item *SkillQuestionDbItem) ToSkillQuestion() *skill_test_api.SkillQuestion {
	return &skill_test_api.SkillQuestion{
		QuestionId: item.QuestionId,
		Content:    item.Content,
		Weight:     item.Weight,
		CateId:     item.CateId,
		CreateTime: item.CreateTime,
		UpdateTime: item.UpdateTime,
	}
}

type _QuestionDao struct {
	mc *mongo.Collection
}

func newQuestionDao(db *mongo.Database) (*_QuestionDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_CENTER + "question")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"cateId", 1}, {"weight", 1}, {"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_QuestionDao{mc: mc}, nil
}

func (db *_QuestionDao) Insert(ctx context.Context, dbItem *SkillQuestionDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_QuestionDao) Exist(ctx context.Context, cateId, questionId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"cateId": cateId, "_id": questionId})
	return count > 0, err
}

func (db *_QuestionDao) Get(ctx context.Context, cateId, questionId string) (*SkillQuestionDbItem, error) {
	retItem := &SkillQuestionDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"cateId": cateId, "_id": questionId}).Decode(retItem)
	return retItem, err
}

func (db *_QuestionDao) Remove(ctx context.Context, cateId, questionId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"cateId": cateId, "_id": questionId})
	return err
}

func (db *_QuestionDao) Count(ctx context.Context, cateId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"cateId": cateId})
	return uint32(count), err
}

func (db *_QuestionDao) List(ctx context.Context, cateId string, offset, limit int64) ([]*SkillQuestionDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"cateId": cateId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.D{{"weight", -1}, {"updateTime", -1}}))
	if err != nil {
		return nil, err
	}
	retList := []*SkillQuestionDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_QuestionDao) Update(ctx context.Context, cateId, questionId, content string, weight uint32, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": questionId},
		bson.M{"$set": bson.M{
			"content":    content,
			"weight":     weight,
			"updateTime": updateTime,
		}})
	return err
}
