package script_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type ScriptContentDbItem struct {
	ScriptContentId string `bson:"_id"`
	ScriptSuiteId   string `bson:"scriptSuiteId"`
	CreateTime      int64  `bson:"createTime"`
	CreateUserId    string `bson:"createUserId"`
	Content         string `bson:"content"`
}

type _ScriptContentDao struct {
	mc *mongo.Collection
}

func newScriptContentDao(db *mongo.Database) (*_ScriptContentDao, error) {
	mc := db.Collection(db_ns.DB_NS_SCRIPT + "content")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"scriptSuiteId", 1}, {"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_ScriptContentDao{mc: mc}, nil
}

func (db *_ScriptContentDao) Insert(ctx context.Context, dbItem *ScriptContentDbItem) error {
	dbItem.ScriptContentId = db.genScriptContentId(dbItem.ScriptSuiteId, dbItem.CreateTime)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ScriptContentDao) genScriptContentId(scriptSuiteId string, createTime int64) string {
	return fmt.Sprintf("%s:%d", scriptSuiteId, createTime)
}

func (db *_ScriptContentDao) Exist(ctx context.Context, scriptSuiteId string, createTime int64) (bool, error) {
	scriptContentId := db.genScriptContentId(scriptSuiteId, createTime)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": scriptContentId})
	return count > 0, err
}

func (db *_ScriptContentDao) Get(ctx context.Context, scriptSuiteId string, createTime int64) (*ScriptContentDbItem, error) {
	scriptContentId := db.genScriptContentId(scriptSuiteId, createTime)
	retItem := &ScriptContentDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": scriptContentId}).Decode(retItem)
	return retItem, err
}

func (db *_ScriptContentDao) CountByScriptSuite(ctx context.Context, scriptSuiteId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"scriptSuiteId": scriptSuiteId})
	return uint32(count), err
}

func (db *_ScriptContentDao) ListByScriptSuite(ctx context.Context, scriptSuiteId string, offset, limit int64) ([]*ScriptContentDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"scriptSuiteId": scriptSuiteId},
		options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}).SetProjection(bson.M{"scriptSuiteId": 1, "createTime": 1, "createUserId": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*ScriptContentDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ScriptContentDao) RemoveByScriptSuite(ctx context.Context, scriptSuiteId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"scriptSuiteId": scriptSuiteId})
	return err
}
