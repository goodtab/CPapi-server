package test_case_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicRuleDbItem struct {
	Desc         string `bson:""`
	PreCondition string `bson:""`
	ExpectResult string `bson:""`
}

type RuleDbItem struct {
	RuleId       string          `bson:"_id"`
	EntryId      string          `bson:"entryId"`
	ProjectId    string          `bson:"projectId"`
	BasicRule    BasicRuleDbItem `bson:"basicRule"`
	CreateTime   int64           `bson:"createTime"`
	CreateUserId string          `bson:"createUserId"`
	UpdateTime   int64           `bson:"updateTime"`
	UpdateUserId string          `bson:"updateUserId"`
}

func (item *RuleDbItem) ToRule() *project_test_case_api.Rule {
	return &project_test_case_api.Rule{
		RuleId:    item.RuleId,
		EntryId:   item.EntryId,
		ProjectId: item.ProjectId,
		BasicRule: &project_test_case_api.BasicRule{
			Desc:         item.BasicRule.Desc,
			PreCondition: item.BasicRule.PreCondition,
			ExpectResult: item.BasicRule.ExpectResult,
		},
		CreateTime:   item.CreateTime,
		CreateUserId: item.CreateUserId,
		UpdateTime:   item.UpdateTime,
		UpdateUserId: item.UpdateUserId,
	}
}

type _RuleDao struct {
	mc *mongo.Collection
}

func newRuleDao(db *mongo.Database) (*_RuleDao, error) {
	mc := db.Collection(db_ns.DB_NS_TEST_CASE + "rule")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"entryId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_RuleDao{mc: mc}, nil
}

func (db *_RuleDao) Insert(ctx context.Context, dbItem *RuleDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RuleDao) Exist(ctx context.Context, projectId, entryId, ruleId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": ruleId, "projectId": projectId, "entryId": entryId})
	return count > 0, err
}

func (db *_RuleDao) Get(ctx context.Context, projectId, entryId, ruleId string) (*RuleDbItem, error) {
	retItem := &RuleDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": ruleId, "projectId": projectId, "entryId": entryId}).Decode(retItem)
	return retItem, err
}

func (db *_RuleDao) ListByEntry(ctx context.Context, projectId, entryId string) ([]*RuleDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "entryId": entryId}, options.Find().SetSort(bson.M{"createTime": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*RuleDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RuleDao) UpdateBasicRule(ctx context.Context, projectId, entryId, ruleId string, dbItem *BasicRuleDbItem, nowTime int64, updateUserId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": ruleId, "projectId": projectId, "entryId": entryId},
		bson.M{"$set": bson.M{
			"basicRule":    dbItem,
			"updateTime":   nowTime,
			"updateUserId": updateUserId,
		}})
	return err
}

func (db *_RuleDao) Remove(ctx context.Context, projectId, entryId, ruleId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": ruleId, "projectId": projectId, "entryId": entryId})
	return err
}

func (db *_RuleDao) RemoveByEntry(ctx context.Context, projectId, entryId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "entryId": entryId})
	return err
}
