//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_entry_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_entry_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type FolderInfoDbItem struct {
	FolderId       string `bson:"_id"`
	ProjectId      string `bson:"projectId"`
	FolderTitle    string `bson:"folderTitle"`
	ParentFolderId string `bson:"parentFolderId"`
	SubEntryCount  uint32 `bson:"subEntryCount"`
	SubFolderCount uint32 `bson:"subFolderCount"`
	CreateUserId   string `bson:"createUserId"`
	CreateTime     int64  `bson:"createTime"`
	UpdateUserId   string `bson:"updateUserId"`
	UpdateTime     int64  `bson:"updateTime"`
}

func (item *FolderInfoDbItem) ToFolderInfo() *project_entry_api.FolderInfo {
	return &project_entry_api.FolderInfo{
		FolderId:       item.FolderId,
		FolderTitle:    item.FolderTitle,
		ParentFolderId: item.ParentFolderId,
		SubEntryCount:  item.SubEntryCount,
		SubFolderCount: item.SubFolderCount,
		CreateUserId:   item.CreateUserId,
		CreateTime:     item.CreateTime,
		UpdateUserId:   item.UpdateUserId,
		UpdateTime:     item.UpdateTime,
	}
}

type _FolderDao struct {
	mc *mongo.Collection
}

func newFolderDao(db *mongo.Database) (*_FolderDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_ENTRY + "folder")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"parentFolderId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_FolderDao{mc: mc}, nil
}

func (db *_FolderDao) Insert(ctx context.Context, dbItem *FolderInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_FolderDao) Get(ctx context.Context, projectId, folderId string) (*FolderInfoDbItem, error) {
	retItem := &FolderInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": folderId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_FolderDao) Exist(ctx context.Context, projectId, folderId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": folderId, "projectId": projectId})
	return count > 0, err
}

func (db *_FolderDao) Remove(ctx context.Context, projectId, folderId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": folderId, "projectId": projectId})
	return err
}

func (db *_FolderDao) List(ctx context.Context, projectId, parentFolderId string) ([]*FolderInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "parentFolderId": parentFolderId})
	if err != nil {
		return nil, err
	}
	retList := []*FolderInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_FolderDao) ListAll(ctx context.Context, projectId string) ([]*FolderInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*FolderInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_FolderDao) CountSubFolder(ctx context.Context, projectId, parentFolderId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "parentFolderId": parentFolderId})
	return uint32(count), err
}

func (db *_FolderDao) UpdateSubEntryCount(ctx context.Context, projectId, folderId string, subEntryCount uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": folderId, "projectId": projectId}, bson.M{"$set": bson.M{"subEntryCount": subEntryCount}})
	return err
}

func (db *_FolderDao) UpdateSubFolderCount(ctx context.Context, projectId, folderId string, subFolderCount uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": folderId, "projectId": projectId}, bson.M{"$set": bson.M{"subFolderCount": subFolderCount}})
	return err
}

func (db *_FolderDao) UpdateTitle(ctx context.Context, projectId, folderId, folderTitle, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": folderId, "projectId": projectId},
		bson.M{"$set": bson.M{"folderTitle": folderTitle, "updateUserId": updateUserId, "updateTime": updateTime}})
	return err
}

func (db *_FolderDao) UpdateParentFolder(ctx context.Context, projectId, folderId, parentFolderId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": folderId, "projectId": projectId}, bson.M{"$set": bson.M{"parentFolderId": parentFolderId}})
	return err
}
