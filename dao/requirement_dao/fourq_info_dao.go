package requirement_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_requirement_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type FourQInfoDbItem struct {
	RequirementId     string `bson:"_id"`
	UrgentValue       uint32 `bson:"urgentValue"`
	NotUrgentValue    uint32 `bson:"notUrgentValue"`
	ImportantValue    uint32 `bson:"importantValue"`
	NotImportantValue uint32 `bson:"notImportantValue"`
}

func (item *FourQInfoDbItem) ToFourQInfo() *project_requirement_api.FourQInfo {
	return &project_requirement_api.FourQInfo{
		RequirementId:     item.RequirementId,
		UrgentValue:       item.UrgentValue,
		NotUrgentValue:    item.NotUrgentValue,
		ImportantValue:    item.ImportantValue,
		NotImportantValue: item.NotImportantValue,
	}
}

type _FourQInfoDao struct {
	mc *mongo.Collection
}

func newFourQInfoDao(db *mongo.Database) (*_FourQInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_REQUIRE_MENT + "fourq_info")
	return &_FourQInfoDao{mc: mc}, nil
}

func (db *_FourQInfoDao) Set(ctx context.Context, dbItem *FourQInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.RequirementId}, bson.M{"$set": dbItem},
		options.Update().SetUpsert(true))
	return err
}

func (db *_FourQInfoDao) Get(ctx context.Context, requirementId string) (*FourQInfoDbItem, error) {
	retItem := &FourQInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": requirementId}).Decode(retItem)
	return retItem, err
}

func (db *_FourQInfoDao) Remove(ctx context.Context, requirementId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": requirementId})
	return err
}
