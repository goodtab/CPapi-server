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

type SkillFolderInfoDbItem struct {
	FolderId       string `bson:"_id" json:"_id"`
	FolderName     string `bson:"folderName" json:"folderName"`
	ParentFolderId string `bson:"parentFolderId" json:"parentFolderId"`
	CateId         string `bson:"cateId" json:"cateId"`
	Weight         uint32 `bson:"weight" json:"weight"`
	SubFolderCount uint32 `bson:"subFolderCount" json:"subFolderCount"`
	SubPointCount  uint32 `bson:"subPointCount" json:"subPointCount"`
	CreateTime     int64  `bson:"createTime" json:"createTime"`
	UpdateTime     int64  `bson:"updateTime" json:"updateTime"`
}

func (item *SkillFolderInfoDbItem) ToSkillFolderInfo() *skill_center_api.SkillFolderInfo {
	return &skill_center_api.SkillFolderInfo{
		FolderId:       item.FolderId,
		FolderName:     item.FolderName,
		ParentFolderId: item.ParentFolderId,
		CateId:         item.CateId,
		Weight:         item.Weight,
		SubFolderCount: item.SubFolderCount,
		SubPointCount:  item.SubPointCount,
		CreateTime:     item.CreateTime,
		UpdateTime:     item.UpdateTime,
	}
}

type _FolderDao struct {
	mc *mongo.Collection
}

func newFolderDao(db *mongo.Database) (*_FolderDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_CENTER + "folder")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"cateId", 1}, {"parentFolderId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_FolderDao{mc: mc}, nil
}

func (db *_FolderDao) Insert(ctx context.Context, dbItem *SkillFolderInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_FolderDao) Exist(ctx context.Context, cateId, folderId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"cateId": cateId, "_id": folderId})
	return count > 0, err
}

func (db *_FolderDao) Get(ctx context.Context, cateId, folderId string) (*SkillFolderInfoDbItem, error) {
	retItem := &SkillFolderInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"cateId": cateId, "_id": folderId}).Decode(&retItem)
	return retItem, err
}

func (db *_FolderDao) Remove(ctx context.Context, cateId, folderId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"cateId": cateId, "_id": folderId})
	return err
}

func (db *_FolderDao) Count(ctx context.Context, cateId string, filterByParentFolderId bool, parentFolderId string) (uint32, error) {
	query := bson.M{"cateId": cateId}
	if filterByParentFolderId {
		query["parentFolderId"] = parentFolderId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_FolderDao) List(ctx context.Context, cateId string, filterByParentFolderId bool, parentFolderId string) ([]*SkillFolderInfoDbItem, error) {
	query := bson.M{"cateId": cateId}
	if filterByParentFolderId {
		query["parentFolderId"] = parentFolderId
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSort(bson.D{{"weight", -1}, {"createTime", -1}}))
	if err != nil {
		return nil, err
	}
	retList := []*SkillFolderInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_FolderDao) Update(ctx context.Context, cateId, folderId, folderName string, weight uint32, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": folderId},
		bson.M{"$set": bson.M{"folderName": folderName, "weight": weight, "updateTime": updateTime}})
	return err
}

func (db *_FolderDao) UpdateParentFolder(ctx context.Context, cateId, folderId, parentFolderId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": folderId},
		bson.M{"$set": bson.M{"parentFolderId": parentFolderId}})
	return err
}

func (db *_FolderDao) UpdateSubFolderCount(ctx context.Context, cateId, folderId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": folderId},
		bson.M{"$set": bson.M{"subFolderCount": count}})
	return err
}

func (db *_FolderDao) UpdateSubPointCount(ctx context.Context, cateId, folderId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"cateId": cateId, "_id": folderId},
		bson.M{"$set": bson.M{"subPointCount": count}})
	return err
}
