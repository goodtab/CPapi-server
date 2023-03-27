package requirement_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_requirement_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type KanoInfoDbItem struct {
	RequirementId    string `bson:"_id"`
	LikePositive     uint32 `bson:"likePositive"`
	ExpectPositive   uint32 `bson:"expectPositive"`
	NeutralPositive  uint32 `bson:"neutralPositive"`
	ToleratePositive uint32 `bson:"toleratePositive"`
	DislikePositive  uint32 `bson:"dislikePositive"`
	LikeNegative     uint32 `bson:"likeNegative"`
	ExpectNegative   uint32 `bson:"expectNegative"`
	NeutralNegative  uint32 `bson:"neutralNegative"`
	TolerateNegative uint32 `bson:"tolerateNegative"`
	DislikeNegative  uint32 `bson:"dislikeNegative"`
}

func (item *KanoInfoDbItem) ToKanoInfo() *project_requirement_api.KanoInfo {
	return &project_requirement_api.KanoInfo{
		RequirementId:    item.RequirementId,
		LikePositive:     item.LikePositive,
		ExpectPositive:   item.ExpectPositive,
		NeutralPositive:  item.NeutralPositive,
		ToleratePositive: item.ToleratePositive,
		DislikePositive:  item.DislikePositive,
		LikeNegative:     item.LikeNegative,
		ExpectNegative:   item.ExpectNegative,
		NeutralNegative:  item.NeutralNegative,
		TolerateNegative: item.TolerateNegative,
		DislikeNegative:  item.DislikeNegative,
	}
}

type _KanoInfoDao struct {
	mc *mongo.Collection
}

func newKanoInfoDao(db *mongo.Database) (*_KanoInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_REQUIRE_MENT + "kano_info")
	return &_KanoInfoDao{mc: mc}, nil
}

func (db *_KanoInfoDao) Set(ctx context.Context, dbItem *KanoInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": dbItem.RequirementId}, bson.M{"$set": dbItem},
		options.Update().SetUpsert(true))
	return err
}

func (db *_KanoInfoDao) Get(ctx context.Context, requirementId string) (*KanoInfoDbItem, error) {
	retItem := &KanoInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": requirementId}).Decode(retItem)
	return retItem, err
}

func (db *_KanoInfoDao) Remove(ctx context.Context, requirementId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": requirementId})
	return err
}
