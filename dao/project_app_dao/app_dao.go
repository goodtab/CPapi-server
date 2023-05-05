package project_app_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_app_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicAppDbItem struct {
	ProjectId   string `bson:"projectId"`
	AppName     string `bson:"appName"`
	AppIconUrl  string `bson:"appIconUrl"`
	AppUrl      string `bson:"appUrl"`
	AppOpenType uint32 `bson:"appOpenType"`
}

func (item *BasicAppDbItem) ToBasicApp() *project_app_api.BasicApp {
	return &project_app_api.BasicApp{
		ProjectId:   item.ProjectId,
		AppName:     item.AppName,
		AppIconUrl:  item.AppIconUrl,
		AppUrl:      item.AppUrl,
		AppOpenType: project_app_api.APP_OPEN_TYPE(item.AppOpenType),
	}
}

type AppDbItem struct {
	AppId        string         `bson:"_id"`
	BasicInfo    BasicAppDbItem `bson:"basicInfo"`
	CreateTime   int64          `bson:"createTime"`
	CreateUserId string         `bson:"createUserId"`
}

func (item *AppDbItem) ToApp() *project_app_api.App {
	return &project_app_api.App{
		AppId:        item.AppId,
		BasicInfo:    item.BasicInfo.ToBasicApp(),
		CreateTime:   item.CreateTime,
		CreateUserId: item.CreateUserId,
	}
}

type _AppDao struct {
	mc *mongo.Collection
}

func newAppDao(db *mongo.Database) (*_AppDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_APP + "app")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"basicInfo.projectId", 1}, {"createTime", 1}},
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

func (db *_AppDao) Exist(ctx context.Context, projectId, appId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": appId, "basicInfo.projectId": projectId})
	return count > 0, err
}

func (db *_AppDao) Get(ctx context.Context, projectId, appId string) (*AppDbItem, error) {
	retItem := &AppDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": appId, "basicInfo.projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_AppDao) List(ctx context.Context, projectId string) ([]*AppDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"basicInfo.projectId": projectId},
		options.Find().SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*AppDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_AppDao) Remove(ctx context.Context, projectId string, appId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": appId, "basicInfo.projectId": projectId})
	return err
}

func (db *_AppDao) ListInstallProject(ctx context.Context, projectIdList []string, appIdInStore string) ([]string, error) {
	idList, err := db.mc.Distinct(ctx, "basicInfo.projectId",
		bson.M{
			"basicInfo.projectId":   bson.M{"$in": projectIdList},
			"basicInfo.appOpenType": int32(project_app_api.APP_OPEN_TYPE_OPEN_TYPE_MIN_APP_IN_STORE),
			"basicInfo.appUrl":      appIdInStore})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, id := range idList {
		retList = append(retList, id.(string))
	}
	return retList, nil
}

func (db *_AppDao) QueryAppInStore(ctx context.Context, projectId, appIdInStore string) ([]string, error) {
	idList, err := db.mc.Distinct(ctx, "_id",
		bson.M{
			"basicInfo.projectId":   projectId,
			"basicInfo.appOpenType": int32(project_app_api.APP_OPEN_TYPE_OPEN_TYPE_MIN_APP_IN_STORE),
			"basicInfo.appUrl":      appIdInStore})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, id := range idList {
		retList = append(retList, id.(string))
	}
	return retList, nil
}
