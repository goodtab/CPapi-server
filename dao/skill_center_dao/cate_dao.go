//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_center_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_center_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SkillCateInfoDbItem struct {
	CateId        string `bson:"_id" json:"_id"`
	CateName      string `bson:"cateName" json:"cateName"`
	Weight        uint32 `bson:"weight" json:"weight"`
	Publish       bool   `bson:"publish" json:"publish"`
	FolderCount   uint32 `bson:"folderCount" json:"folderCount"`
	PointCount    uint32 `bson:"pointCount" json:"pointCount"`
	ResourceCount uint32 `bson:"resourceCount" json:"resourceCount"`
	QuestionCount uint32 `bson:"questionCount" json:"questionCount"`
	CreateTime    int64  `bson:"createTime" json:"createTime"`
	UpdateTime    int64  `bson:"updateTime" json:"updateTime"`
}

func (item *SkillCateInfoDbItem) ToSkillCateInfo() *skill_center_api.SkillCateInfo {
	return &skill_center_api.SkillCateInfo{
		CateId:        item.CateId,
		CateName:      item.CateName,
		Weight:        item.Weight,
		Publish:       item.Publish,
		FolderCount:   item.FolderCount,
		PointCount:    item.PointCount,
		ResourceCount: item.ResourceCount,
		QuestionCount: item.QuestionCount,
		CreateTime:    item.CreateTime,
		UpdateTime:    item.UpdateTime,
	}
}

type _CateDao struct {
	mc *mongo.Collection
}

func newCateDao(db *mongo.Database) (*_CateDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_CENTER + "cate")
	return &_CateDao{mc: mc}, nil
}

func (db *_CateDao) Insert(ctx context.Context, dbItem *SkillCateInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_CateDao) Exist(ctx context.Context, cateId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": cateId})
	return count > 0, err
}

func (db *_CateDao) Get(ctx context.Context, cateId string) (*SkillCateInfoDbItem, error) {
	retItem := &SkillCateInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": cateId}).Decode(retItem)
	return retItem, err
}

func (db *_CateDao) Remove(ctx context.Context, cateId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": cateId})
	return err
}

func (db *_CateDao) List(ctx context.Context, filterByPublish, publish bool) ([]*SkillCateInfoDbItem, error) {
	query := bson.M{}
	if filterByPublish {
		query["publish"] = publish
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSort(bson.D{{"weight", -1}, {"createTime", -1}}))
	if err != nil {
		return nil, err
	}
	retList := []*SkillCateInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_CateDao) ListById(ctx context.Context, cateIdList []string) ([]*SkillCateInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": cateIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*SkillCateInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_CateDao) Update(ctx context.Context, cateId, cateName string, weight uint32, publish bool, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId},
		bson.M{"$set": bson.M{"cateName": cateName, "weight": weight, "publish": publish, "updateTime": updateTime}})
	return err
}

func (db *_CateDao) UpdateFolderCount(ctx context.Context, cateId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId},
		bson.M{"$set": bson.M{"folderCount": count}})
	return err
}

func (db *_CateDao) UpdatePointCount(ctx context.Context, cateId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId},
		bson.M{"$set": bson.M{"pointCount": count}})
	return err
}

func (db *_CateDao) UpdateResourceCount(ctx context.Context, cateId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId},
		bson.M{"$set": bson.M{"resourceCount": count}})
	return err
}

func (db *_CateDao) UpdateQuestionCount(ctx context.Context, cateId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId},
		bson.M{"$set": bson.M{"questionCount": count}})
	return err
}
