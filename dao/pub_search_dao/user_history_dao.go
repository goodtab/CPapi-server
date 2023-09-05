package pub_search_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type UserHistoryDbItem struct {
	UserId        string   `bson:"_id"`
	SearchStrList []string `bson:"searchStrList"`
}

type _UserHistoryDao struct {
	mc *mongo.Collection
}

func newUserHistoryDao(db *mongo.Database) (*_UserHistoryDao, error) {
	mc := db.Collection(db_ns.DB_NS_PUB_SEARCH + "user_history")
	return &_UserHistoryDao{mc: mc}, nil
}

func (db *_UserHistoryDao) Insert(ctx context.Context, dbItem *UserHistoryDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserHistoryDao) Exist(ctx context.Context, userId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": userId})
	return count > 0, err
}

func (db *_UserHistoryDao) Get(ctx context.Context, userId string) (*UserHistoryDbItem, error) {
	retItem := &UserHistoryDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": userId}).Decode(retItem)
	return retItem, err
}

func (db *_UserHistoryDao) Update(ctx context.Context, userId string, searchStrList []string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": userId}, bson.M{"$set": bson.M{"searchStrList": searchStrList}})
	return err
}
