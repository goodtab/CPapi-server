package expert_qa_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type MemberStatusDbItem struct {
	MemberStatusId  string `bson:"_id"`
	ProjectId       string `bson:"projectId"`
	MemberUserId    string `bson:"memberUserId"`
	NeedAnswerCount uint32 `bson:"needAnswerCount"`
}

type _MemberStatusDao struct {
	mc *mongo.Collection
}

func newMemberStatusDao(db *mongo.Database) (*_MemberStatusDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_EXPERT_QA + "member_status")
	return &_MemberStatusDao{mc: mc}, nil
}

func (db *_MemberStatusDao) Insert(ctx context.Context, dbItem *MemberStatusDbItem) error {
	dbItem.MemberStatusId = db.genMemberStatusId(dbItem.ProjectId, dbItem.MemberUserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_MemberStatusDao) genMemberStatusId(projectId, userId string) string {
	return fmt.Sprintf("%s:%s", projectId, userId)
}

func (db *_MemberStatusDao) Exist(ctx context.Context, projectId, userId string) (bool, error) {
	memberStatusId := db.genMemberStatusId(projectId, userId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": memberStatusId, "projectId": projectId, "memberUserId": userId})
	return count > 0, err
}

func (db *_MemberStatusDao) Get(ctx context.Context, projectId, userId string) (*MemberStatusDbItem, error) {
	memberStatusId := db.genMemberStatusId(projectId, userId)
	retItem := &MemberStatusDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": memberStatusId, "projectId": projectId, "memberUserId": userId}).Decode(retItem)
	return retItem, err
}

func (db *_MemberStatusDao) IncNeedAnswerCount(ctx context.Context, projectId, userId string) error {
	memberStatusId := db.genMemberStatusId(projectId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberStatusId, "projectId": projectId, "memberUserId": userId},
		bson.M{"$inc": bson.M{"needAnswerCount": 1}})
	return err
}

func (db *_MemberStatusDao) ClearNeedAnswerCount(ctx context.Context, projectId, userId string) error {
	memberStatusId := db.genMemberStatusId(projectId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": memberStatusId, "projectId": projectId, "memberUserId": userId},
		bson.M{"$set": bson.M{"needAnswerCount": 0}})
	return err
}
