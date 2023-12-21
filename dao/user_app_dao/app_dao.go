package user_app_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/user_app_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type BasicAppDbItem struct {
	AppName      string `bson:"appName"`
	IconFileId   string `bson:"iconFileId"`
	AppIdInStore string `bson:"appIdInStore"`
}

func (item *BasicAppDbItem) ToBasicApp() *user_app_api.BasicApp {
	return &user_app_api.BasicApp{
		AppName:      item.AppName,
		IconFileId:   item.IconFileId,
		AppIdInStore: item.AppIdInStore,
	}
}

type AppDbItem struct {
	AppId      string         `bson:"_id"`
	UserId     string         `bson:"userId"`
	BasicInfo  BasicAppDbItem `bson:"basicInfo"`
	CreateTime int64          `bson:"createTime"`
}

func (item *AppDbItem) ToApp() *user_app_api.App {
	return &user_app_api.App{
		AppId:      item.AppId,
		BasicInfo:  item.BasicInfo.ToBasicApp(),
		CreateTime: item.CreateTime,
	}
}

type _AppDao struct {
	mc *mongo.Collection
}

func newAppDao(db *mongo.Database) (*_AppDao, error) {
	mc := db.Collection(db_ns.DB_NS_USER_APP + "app")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"userId", 1}, {"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_AppDao{mc: mc}, nil
}

func (db *_AppDao) Insert(ctx context.Context, dbItem *AppDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AppDao) Exist(ctx context.Context, userId, appId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": appId, "userId": userId})
	return count > 0, err
}

func (db *_AppDao) Get(ctx context.Context, userId, appId string) (*AppDbItem, error) {
	retItem := &AppDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": appId, "userId": userId}).Decode(retItem)
	return retItem, err
}

func (db *_AppDao) List(ctx context.Context, userId string) ([]*AppDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"userId": userId},
		options.Find().SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*AppDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_AppDao) Remove(ctx context.Context, userId string, appId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": appId, "userId": userId})
	return err
}

func (db *_AppDao) ExistAppIdInStore(ctx context.Context, userId, appIdInStore string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"userId": userId, "basicInfo.appIdInStore": appIdInStore})
	return count > 0, err
}

func (db *_AppDao) QueryAppInStore(ctx context.Context, userId, appIdInStore string) ([]string, error) {
	idList, err := db.mc.Distinct(ctx, "_id",
		bson.M{"userId": userId, "basicInfo.appIdInStore": appIdInStore})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, id := range idList {
		retList = append(retList, id.(string))
	}
	return retList, nil
}

func (db *_AppDao) DistinctAppInStore(ctx context.Context, userId string) ([]string, error) {
	idList, err := db.mc.Distinct(ctx, "basicInfo.appIdInStore",
		bson.M{"userId": userId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, id := range idList {
		retList = append(retList, id.(string))
	}
	return retList, nil
}
