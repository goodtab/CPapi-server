package group_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type RecommendDbItem struct {
	PostId    string `bson:"_id"`
	GroupId   string `bson:"groupId"`
	AgreeTime int64  `bson:"agreeTime"`
}

type _RecommendDao struct {
	mc *mongo.Collection
}

func newRecommendDao(db *mongo.Database) (*_RecommendDao, error) {
	mc := db.Collection(db_ns.DB_NS_GROUP + "recommend")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"groupId", 1}},
		},
		{
			Keys: bson.D{{"agreeTime", -1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_RecommendDao{mc: mc}, nil
}

func (db *_RecommendDao) Insert(ctx context.Context, dbItem *RecommendDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RecommendDao) Exist(ctx context.Context, groupId, postId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": postId, "groupId": groupId})
	return count > 0, err
}

func (db *_RecommendDao) Get(ctx context.Context, groupId, postId string) (*RecommendDbItem, error) {
	retItem := &RecommendDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": postId, "groupId": groupId}).Decode(retItem)
	return retItem, err
}

func (db *_RecommendDao) Remove(ctx context.Context, groupId, postId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": postId, "groupId": groupId})
	return err
}

func (db *_RecommendDao) RemoveByGroup(ctx context.Context, groupId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"groupId": groupId})
	return err
}

func (db *_RecommendDao) Count(ctx context.Context) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{})
	return uint32(count), err
}

func (db *_RecommendDao) List(ctx context.Context, offset, limit int64) ([]*RecommendDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"agreeTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*RecommendDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
