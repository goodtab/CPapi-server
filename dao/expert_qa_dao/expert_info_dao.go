package expert_qa_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_expert_qa_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicExpertInfoDbItem struct {
	ExpertUserId     string   `bson:"expertUserId"`
	Title            string   `bson:"title"`
	Intro            string   `bson:"intro"`
	ExpertDomainList []string `bson:"expertDomainList"`
}

type ExpertInfoDbItem struct {
	ExpertId     string                `bson:"_id"`
	ProjectId    string                `bson:"projectId"`
	BasicInfo    BasicExpertInfoDbItem `bson:"basicInfo"`
	CreateTime   int64                 `bson:"createTime"`
	UpdateTime   int64                 `bson:"updateTime"`
	CreateUserId string                `bson:"createUserId"`
}

func (item *ExpertInfoDbItem) ToExpertInfo() *project_expert_qa_api.ExpertInfo {
	return &project_expert_qa_api.ExpertInfo{
		ProjectId: item.ProjectId,
		BasicInfo: &project_expert_qa_api.BasicExpertInfo{
			ExpertUserId:     item.BasicInfo.ExpertUserId,
			Title:            item.BasicInfo.Title,
			Intro:            item.BasicInfo.Intro,
			ExpertDomainList: item.BasicInfo.ExpertDomainList,
		},
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
		CreateUserId: item.CreateUserId,
	}
}

type _ExpertInfoDao struct {
	mc *mongo.Collection
}

func newExpertInfoDao(db *mongo.Database) (*_ExpertInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_EXPERT_QA + "expert")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ExpertInfoDao{mc: mc}, nil
}

func (db *_ExpertInfoDao) Set(ctx context.Context, dbItem *ExpertInfoDbItem) error {
	dbItem.ExpertId = db.genExpertId(dbItem.ProjectId, dbItem.BasicInfo.ExpertUserId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.ExpertId, "projectId": dbItem.ProjectId}, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_ExpertInfoDao) genExpertId(projectId, expertUserId string) string {
	return fmt.Sprintf("%s:%s", projectId, expertUserId)
}

func (db *_ExpertInfoDao) List(ctx context.Context, projectId string) ([]*ExpertInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExpertInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ExpertInfoDao) Remove(ctx context.Context, projectId, expertUserId string) error {
	expertId := db.genExpertId(projectId, expertUserId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": expertId, "projectId": projectId})
	return err
}

func (db *_ExpertInfoDao) Exist(ctx context.Context, projectId, expertUserId string) (bool, error) {
	expertId := db.genExpertId(projectId, expertUserId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": expertId, "projectId": projectId})
	return count > 0, err
}
