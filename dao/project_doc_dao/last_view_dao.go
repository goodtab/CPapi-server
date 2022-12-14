package project_doc_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type LastViewDocDbItem struct {
	LastViewId string `bson:"_id"`
	ProjectId  string `bson:"projectId"`
	UserId     string `bson:"userId"`
	DocSpaceId string `bson:"docSpaceId"`
	DocId      string `bson:"docId"`
}

type _LastViewDocDao struct {
	mc *mongo.Collection
}

func newLastViewDocDao(db *mongo.Database) (*_LastViewDocDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_DOC + "last_view")
	return &_LastViewDocDao{mc: mc}, nil
}

func (db *_LastViewDocDao) Upsert(ctx context.Context, dbItem *LastViewDocDbItem) error {
	dbItem.LastViewId = db.genLastViewId(dbItem.ProjectId, dbItem.UserId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.LastViewId}, bson.M{"$set": dbItem},
		options.Update().SetUpsert(true))
	return err
}

func (db *_LastViewDocDao) genLastViewId(projectId, userId string) string {
	return fmt.Sprintf("%s:%s", projectId, userId)
}

func (db *_LastViewDocDao) Exist(ctx context.Context, projectId, userId string) (bool, error) {
	lastViewId := db.genLastViewId(projectId, userId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": lastViewId})
	return count > 0, err
}

func (db *_LastViewDocDao) Get(ctx context.Context, projectId, userId string) (*LastViewDocDbItem, error) {
	lastViewId := db.genLastViewId(projectId, userId)
	retItem := &LastViewDocDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": lastViewId}).Decode(retItem)
	return retItem, err
}
