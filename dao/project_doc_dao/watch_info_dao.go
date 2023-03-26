package project_doc_dao

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type WatchInfoDbItem struct {
	WatchInfoId string `bson:"_id"`
	UserId      string `bson:"userId"`
	ProjectId   string `bson:"projectId"`
	DocSpaceId  string `bson:"docSpaceId"`
	DocId       string `bson:"docId"`
}

type _WatchInfoDao struct {
	mc *mongo.Collection
}

func newWatchInfoDao(db *mongo.Database) (*_WatchInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_DOC + "watch_info")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"userId", 1}, {"projectId", 1}, {"docSpaceId", 1}},
		},
		{
			Keys: bson.D{{"docId", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_WatchInfoDao{mc: mc}, nil
}

func (db *_WatchInfoDao) Insert(ctx context.Context, dbItem *WatchInfoDbItem) error {
	dbItem.WatchInfoId = db.genWatchInfoId(dbItem.UserId, dbItem.DocId)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_WatchInfoDao) genWatchInfoId(userId, docId string) string {
	return fmt.Sprintf("%s:%s", userId, docId)
}

func (db *_WatchInfoDao) Exist(ctx context.Context, userId, projectId, docSpaceId, docId string) (bool, error) {
	watchInfoId := db.genWatchInfoId(userId, docId)
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": watchInfoId, "projectId": projectId, "docSpaceId": docSpaceId})
	return count > 0, err
}

func (db *_WatchInfoDao) Remove(ctx context.Context, userId, projectId, docSpaceId, docId string) error {
	watchInfoId := db.genWatchInfoId(userId, docId)
	query := bson.M{"_id": watchInfoId, "projectId": projectId}
	if docSpaceId != "" {
		query["docSpaceId"] = docSpaceId
	}
	_, err := db.mc.DeleteOne(ctx, query)
	return err
}

func (db *_WatchInfoDao) RemoveByUser(ctx context.Context, userId, projectId string) error {
	query := bson.M{"userId": userId, "projectId": projectId}
	_, err := db.mc.DeleteMany(ctx, query)
	return err
}

func (db *_WatchInfoDao) RemoveByDoc(ctx context.Context, projectId, docId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"docId": docId, "projectId": projectId})
	return err
}

func (db *_WatchInfoDao) ListByUser(ctx context.Context, userId, projectId string, filterByDocSpaceId bool, docSpaceId string) ([]*WatchInfoDbItem, error) {
	query := bson.M{"userId": userId, "projectId": projectId}
	if filterByDocSpaceId {
		query["docSpaceId"] = docSpaceId
	}
	cursor, err := db.mc.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	retList := []*WatchInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_WatchInfoDao) ChangeDocSpace(ctx context.Context, userId, projectId, docSpaceId, docId, destDocSpaceId string) error {
	watchInfoId := db.genWatchInfoId(userId, docId)
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": watchInfoId, "docSpaceId": docSpaceId, "projectId": projectId},
		bson.M{"$set": bson.M{"docSpaceId": destDocSpaceId}})
	return err
}
