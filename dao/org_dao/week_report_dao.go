//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package org_dao

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao/db_ns"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_report_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type BasicWeekReportInfoDbItem struct {
	FromTime int64  `bson:"fromTime"`
	ToTime   int64  `bson:"toTime"`
	Content  string `bson:"content"`
}

type WeekReportInfoDbItem struct {
	ReportId     string                    `bson:"_id"`
	OrgId        string                    `bson:"orgId"`
	BasicInfo    BasicWeekReportInfoDbItem `bson:"basicInfo"`
	MemberUserId string                    `bson:"memberUserId"`
	CreateTime   int64                     `bson:"createTime"`
	UpdateTime   int64                     `bson:"updateTime"`
}

func (item *WeekReportInfoDbItem) ToWeekReportInfo() *org_report_api.WeekReportInfo {
	return &org_report_api.WeekReportInfo{
		ReportId: item.ReportId,
		BasicInfo: &org_report_api.BasicWeekReportInfo{
			FromTime: item.BasicInfo.FromTime,
			ToTime:   item.BasicInfo.ToTime,
			Content:  item.BasicInfo.Content,
		},
		MemberUserId: item.MemberUserId,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
		UserPerm:     &org_report_api.UserPerm{},
	}
}

type _WeekReportDao struct {
	mc *mongo.Collection
}

func newWeekReportDao(db *mongo.Database) (*_WeekReportDao, error) {
	mc := db.Collection(db_ns.DB_NS_ORG + "week_report")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"orgId", 1}, {"memberUserId", 1}, {"basicInfo.fromTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_WeekReportDao{mc: mc}, nil
}

func (db *_WeekReportDao) Insert(ctx context.Context, dbItem *WeekReportInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_WeekReportDao) Exist(ctx context.Context, orgId, memberUserId, reportId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": reportId, "orgId": orgId, "memberUserId": memberUserId})
	return count > 0, err
}

func (db *_WeekReportDao) Get(ctx context.Context, orgId, memberUserId, reportId string) (*WeekReportInfoDbItem, error) {
	retItem := &WeekReportInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": reportId, "orgId": orgId, "memberUserId": memberUserId}).Decode(retItem)
	return retItem, err
}

func (db *_WeekReportDao) Remove(ctx context.Context, orgId, memberUserId, reportId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": reportId, "orgId": orgId, "memberUserId": memberUserId})
	return err
}

func (db *_WeekReportDao) RemoveByOrg(ctx context.Context, orgId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"orgId": orgId})
	return err
}

func (db *_WeekReportDao) Count(ctx context.Context, orgId, memberUserId string) (uint32, error) {
	query := bson.M{"orgId": orgId, "memberUserId": memberUserId}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_WeekReportDao) List(ctx context.Context, orgId, memberUserId string, offset, limit int64) ([]*WeekReportInfoDbItem, error) {
	query := bson.M{"orgId": orgId, "memberUserId": memberUserId}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"basicInfo.fromTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*WeekReportInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_WeekReportDao) Update(ctx context.Context, orgId, memberUserId, reportId string, dbItem *BasicWeekReportInfoDbItem, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": reportId, "orgId": orgId, "memberUserId": memberUserId},
		bson.M{"$set": bson.M{"basicInfo": dbItem, "updateTime": updateTime}})
	return err
}
