package group_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type RecommendAuditDbItem struct {
	PostId     string `bson:"_id"`
	GroupId    string `bson:"groupId"`
	AuditState uint32 `bson:"auditState"`
	ApplyTime  int64  `bson:"applyTime"`
}

type _RecommendAuditDao struct {
	mc *mongo.Collection
}

func newRecommendAuditDao(db *mongo.Database) (*_RecommendAuditDao, error) {
	mc := db.Collection(db_ns.DB_NS_GROUP + "recommend_audit")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"groupId", 1}},
		},
		{
			Keys: bson.D{{"auditState", 1}, {"applyTime", -1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_RecommendAuditDao{mc: mc}, nil
}

func (db *_RecommendAuditDao) Insert(ctx context.Context, dbItem *RecommendAuditDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_RecommendAuditDao) Exist(ctx context.Context, groupId, postId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": postId, "groupId": groupId})
	return count > 0, err
}

func (db *_RecommendAuditDao) Get(ctx context.Context, groupId, postId string) (*RecommendAuditDbItem, error) {
	retItem := &RecommendAuditDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": postId, "groupId": groupId}).Decode(retItem)
	return retItem, err
}

func (db *_RecommendAuditDao) Remove(ctx context.Context, groupId, postId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": postId, "groupId": groupId})
	return err
}

func (db *_RecommendAuditDao) RemoveByGroup(ctx context.Context, groupId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"groupId": groupId})
	return err
}

func (db *_RecommendAuditDao) Count(ctx context.Context, auditState uint32) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"auditState": auditState})
	return uint32(count), err
}

func (db *_RecommendAuditDao) List(ctx context.Context, auditState uint32, offset, limit int64) ([]*RecommendAuditDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"auditState": auditState}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"applyTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*RecommendAuditDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RecommendAuditDao) ListById(ctx context.Context, postIdList []string) ([]*RecommendAuditDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": postIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*RecommendAuditDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_RecommendAuditDao) UpdateAuditState(ctx context.Context, groupId, postId string, auditState uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": postId, "groupId": groupId}, bson.M{"$set": bson.M{"auditState": auditState}})
	return err
}
