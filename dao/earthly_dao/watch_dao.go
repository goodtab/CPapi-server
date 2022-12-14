package earthly_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type WatchDbItem struct {
	WatchId      string `bson:"_id"`
	ExecId       string `bson:"execId"`
	MemberUserId string `bson:"memberUserId"`
}

type _WatchDao struct {
	mc *mongo.Collection
}

func newWatchDao(db *mongo.Database) (*_WatchDao, error) {
	mc := db.Collection(db_ns.DB_NS_EARTHLY + "watch")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"execId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_WatchDao{mc: mc}, nil
}

func (db *_WatchDao) Insert(ctx context.Context, dbItem *WatchDbItem) error {
	dbItem.WatchId = db.genWatchId(dbItem.ExecId, dbItem.MemberUserId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_WatchDao) genWatchId(execId, memberUserId string) string {
	return fmt.Sprintf("%s:%s", execId, memberUserId)
}

func (db *_WatchDao) Exist(ctx context.Context, execId, memberUserId string) (bool, error) {
	watchId := db.genWatchId(execId, memberUserId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": watchId, "execId": execId})
	return count > 0, err
}

func (db *_WatchDao) RemoveByExec(ctx context.Context, execId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"execId": execId})
	return err
}

func (db *_WatchDao) DistinctMemberUserId(ctx context.Context, execId string) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "memberUserId", bson.M{"execId": execId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmp := range tmpList {
		retList = append(retList, tmp.(string))
	}
	return retList, nil
}
