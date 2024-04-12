package skill_learn_dao

import (
	"context"
	"fmt"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PointLearnIndexDbItem struct {
	IndexId   string `bson:"_id"` //自动生成
	UserId    string `bson:"userId"`
	PointId   string `bson:"pointId"`
	SortValue uint32 `bson:"sortValue"`
	TimeStamp int64  `bson:"timeStamp"`
}

type _PointLearnIndexDao struct {
	mc *mongo.Collection
}

func newPointLearnIndexDao(db *mongo.Database) (*_PointLearnIndexDao, error) {
	mc := db.Collection(db_ns.DB_NS_SKILL_LEARN + "point_index")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"pointId", 1}, {"sortValue", 1}, {"timeStamp", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_PointLearnIndexDao{mc: mc}, nil
}

func (db *_PointLearnIndexDao) Insert(ctx context.Context, dbItem *PointLearnIndexDbItem) error {
	dbItem.IndexId = db.genIndexId(dbItem.PointId, dbItem.UserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_PointLearnIndexDao) genIndexId(pointId, userId string) string {
	return fmt.Sprintf("%s:%s", pointId, userId)
}

func (db *_PointLearnIndexDao) Exist(ctx context.Context, pointId, userId string) (bool, error) {
	indexId := db.genIndexId(pointId, userId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": indexId})
	return count > 0, err
}

func (db *_PointLearnIndexDao) Remove(ctx context.Context, pointId, userId string) error {
	indexId := db.genIndexId(pointId, userId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": indexId})
	return err
}

func (db *_PointLearnIndexDao) RemoveByPoint(ctx context.Context, pointId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"pointId": pointId})
	return err
}

func (db *_PointLearnIndexDao) Count(ctx context.Context, pointId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"pointId": pointId})
	return uint32(count), err
}

func (db *_PointLearnIndexDao) List(ctx context.Context, pointId string, offset, limit int64) ([]*PointLearnIndexDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"pointId": pointId}, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.D{{"sortValue", -1}, {"timeStamp", -1}}))
	if err != nil {
		return nil, err
	}
	retList := []*PointLearnIndexDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_PointLearnIndexDao) UpdateSortValue(ctx context.Context, pointId, userId string, sortValue uint32) error {
	indexId := db.genIndexId(pointId, userId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": indexId}, bson.M{"$set": bson.M{"sortValue": sortValue}})
	return err
}
