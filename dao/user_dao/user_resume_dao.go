//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package user_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/user_resume_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type BasicInfoDbItem struct {
	TrueName               string `bson:"trueName"`
	TrueNameAccessScope    int32  `bson:"trueNameAccessScope"`
	Gender                 int32  `bson:"gender"`
	GenderAccessScope      int32  `bson:"genderAccessScope"`
	Birthday               int64  `bson:"birthday"`
	HasBirthDay            bool   `bson:"hasBirthDay"`
	BirthdayAccessScope    int32  `bson:"birthdayAccessScope"`
	Province               string `bson:"province"`
	ProvinceAccessScope    int32  `bson:"provinceAccessScope"`
	City                   string `bson:"city"`
	CityAccessScope        int32  `bson:"cityAccessScope"`
	MobilePhone            string `bson:"mobilePhone"`
	MobilePhoneAccessScope int32  `bson:"mobilePhoneAccessScope"`
	Email                  string `bson:"email"`
	EmailAccessScope       int32  `bson:"emailAccessScope"`
	SelfIntro              string `bson:"selfIntro"`
	SelfIntroAccessScope   int32  `bson:"selfIntroAccessScope"`
}

type WorkExpDbItem struct {
	AccessScope int32  `bson:"accessScope"`
	FromTime    int64  `bson:"fromTime"`
	HasFromTime bool   `bson:"hasFromTime"`
	ToTime      int64  `bson:"toTime"`
	HasToTime   bool   `bson:"hasToTime"`
	Positon     string `bson:"positon"`
	WorkDesc    string `bson:"workDesc"`
}

type EduExpDbItem struct {
	AccessScope int32  `bson:"accessScope"`
	FromTime    int64  `bson:"fromTime"`
	HasFromTime bool   `bson:"hasFromTime"`
	ToTime      int64  `bson:"toTime"`
	HasToTime   bool   `bson:"hasToTime"`
	SchoolName  string `bson:"schoolName"`
	MajorName   string `bson:"majorName"`
}

type UserResumeInfoDbItem struct {
	UserId          string          `bson:"_id"`
	BasicInfo       BasicInfoDbItem `bson:"basicInfo"`
	WorkExpItemList []WorkExpDbItem `bson:"workExpItemList"`
	EduExpItemList  []EduExpDbItem  `bson:"dduExpItemList"`
}

func (item *UserResumeInfoDbItem) ToUserResumeInfo() *user_resume_api.UserResumeInfo {
	basicInfo := &user_resume_api.BasicInfo{
		TrueName:               item.BasicInfo.TrueName,
		TrueNameAccessScope:    user_resume_api.ACCESS_SCOPE(item.BasicInfo.TrueNameAccessScope),
		Gender:                 user_resume_api.GENDER_TYPE(item.BasicInfo.Gender),
		GenderAccessScope:      user_resume_api.ACCESS_SCOPE(item.BasicInfo.GenderAccessScope),
		Birthday:               item.BasicInfo.Birthday,
		HasBirthDay:            item.BasicInfo.HasBirthDay,
		BirthdayAccessScope:    user_resume_api.ACCESS_SCOPE(item.BasicInfo.BirthdayAccessScope),
		Province:               item.BasicInfo.Province,
		ProvinceAccessScope:    user_resume_api.ACCESS_SCOPE(item.BasicInfo.ProvinceAccessScope),
		City:                   item.BasicInfo.City,
		CityAccessScope:        user_resume_api.ACCESS_SCOPE(item.BasicInfo.CityAccessScope),
		MobilePhone:            item.BasicInfo.MobilePhone,
		MobilePhoneAccessScope: user_resume_api.ACCESS_SCOPE(item.BasicInfo.MobilePhoneAccessScope),
		Email:                  item.BasicInfo.Email,
		EmailAccessScope:       user_resume_api.ACCESS_SCOPE(item.BasicInfo.EmailAccessScope),
		SelfIntro:              item.BasicInfo.SelfIntro,
		SelfIntroAccessScope:   user_resume_api.ACCESS_SCOPE(item.BasicInfo.SelfIntroAccessScope),
	}
	workExpList := []*user_resume_api.WorkExpItem{}
	for _, workExpItem := range item.WorkExpItemList {
		workExpList = append(workExpList, &user_resume_api.WorkExpItem{
			AccessScope: user_resume_api.ACCESS_SCOPE(workExpItem.AccessScope),
			FromTime:    workExpItem.FromTime,
			HasFromTime: workExpItem.HasFromTime,
			ToTime:      workExpItem.ToTime,
			HasToTime:   workExpItem.HasToTime,
			Positon:     workExpItem.Positon,
			WorkDesc:    workExpItem.WorkDesc,
		})
	}
	eduExpList := []*user_resume_api.EduExpItem{}
	for _, eduExpItem := range item.EduExpItemList {
		eduExpList = append(eduExpList, &user_resume_api.EduExpItem{
			AccessScope: user_resume_api.ACCESS_SCOPE(eduExpItem.AccessScope),
			FromTime:    eduExpItem.FromTime,
			HasFromTime: eduExpItem.HasFromTime,
			ToTime:      eduExpItem.ToTime,
			HasToTime:   eduExpItem.HasToTime,
			SchoolName:  eduExpItem.SchoolName,
			MajorName:   eduExpItem.MajorName,
		})
	}
	return &user_resume_api.UserResumeInfo{
		BasicInfo:       basicInfo,
		WorkExpItemList: workExpList,
		EduExpItemList:  eduExpList,
	}
}

type _UserResumeDao struct {
	mc *mongo.Collection
}

func newUserResumeDao(db *mongo.Database) (*_UserResumeDao, error) {
	mc := db.Collection(db_ns.DB_NS_USER + "resume")
	return &_UserResumeDao{mc: mc}, nil
}

func (db *_UserResumeDao) Set(ctx context.Context, dbItem *UserResumeInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.UserId}, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_UserResumeDao) Get(ctx context.Context, userId string) (*UserResumeInfoDbItem, error) {
	retItem := &UserResumeInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": userId}).Decode(retItem)
	return retItem, err
}
