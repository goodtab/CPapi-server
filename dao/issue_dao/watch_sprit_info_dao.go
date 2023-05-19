package issue_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type WatchSpritInfoDbItem struct {
	WatchInfoId string `bson:"_id"` //合成ID，不用指定
	UserId      string `bson:"userId"`
	ProjectId   string `bson:"projectId"`
	SpritId     string `bson:"spritId"`
}

type _WatchSpritInfoDao struct {
	mc *mongo.Collection
}

func newWatchSpritInfoDao(db *mongo.Database) (*_WatchSpritInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_ISSUE + "watch_sprit_info")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"userId", 1}, {"projectId", 1}},
		},
		{
			Keys: bson.D{{"spritId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_WatchSpritInfoDao{mc: mc}, nil
}

func (db *_WatchSpritInfoDao) Insert(ctx context.Context, dbItem *WatchSpritInfoDbItem) error {
	dbItem.WatchInfoId = db.genWatchInfoId(dbItem.UserId, dbItem.SpritId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_WatchSpritInfoDao) genWatchInfoId(userId, spritId string) string {
	return fmt.Sprintf("%s:%s", userId, spritId)
}

func (db *_WatchSpritInfoDao) Exist(ctx context.Context, userId, projectId, spritId string) (bool, error) {
	watchInfoId := db.genWatchInfoId(userId, spritId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": watchInfoId, "projectId": projectId})
	return count > 0, err
}

func (db *_WatchSpritInfoDao) Remove(ctx context.Context, userId, projectId, spritId string) error {
	watchInfoId := db.genWatchInfoId(userId, spritId)
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": watchInfoId, "projectId": projectId})
	return err
}

func (db *_WatchSpritInfoDao) RemoveByUser(ctx context.Context, userId, projectId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"userId": userId, "projectId": projectId})
	return err
}

func (db *_WatchSpritInfoDao) RemoveBySprit(ctx context.Context, projectId, spritId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"spritId": spritId, "projectId": projectId})
	return err
}

func (db *_WatchSpritInfoDao) ListByUser(ctx context.Context, userId, projectId string) ([]*WatchSpritInfoDbItem, error) {
	query := bson.M{"userId": userId, "projectId": projectId}
	cursor, err := db.mc.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	retList := []*WatchSpritInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
