package api_coll_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/api_collection_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ApiCollInfoDbItem struct {
	ApiCollId            string   `bson:"_id"`
	ProjectId            string   `bson:"projectId"`
	Name                 string   `bson:"name"`
	DefaultAddr          string   `bson:"defaultAddr"`
	ApiCollType          uint32   `bson:"apiCollType"`
	CreateTime           int64    `bson:"createTime"`
	CreateUserId         string   `bson:"createUserId"`
	UpdateTime           int64    `bson:"updateTime"`
	UpdateUserId         string   `bson:"updateUserId"`
	EditMemberUserIdList []string `bson:"editMemberUserIdList"`
}

func (item *ApiCollInfoDbItem) ToApiCollInfo() *api_collection_api.ApiCollInfo {
	return &api_collection_api.ApiCollInfo{
		ApiCollId:            item.ApiCollId,
		Name:                 item.Name,
		DefaultAddr:          item.DefaultAddr,
		ApiCollType:          api_collection_api.API_COLL_TYPE(item.ApiCollType),
		CreateTime:           item.CreateTime,
		CreateUserId:         item.CreateUserId,
		UpdateTime:           item.UpdateTime,
		UpdateUserId:         item.UpdateUserId,
		EditMemberUserIdList: item.EditMemberUserIdList,
		WatchUserList:        []*api_collection_api.WatchUser{},
	}
}

type _InfoDao struct {
	mc *mongo.Collection
}

func newInfoDao(db *mongo.Database) (*_InfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_API_COLLECTION + "info")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"updateTime", -1}},
	})
	if err != nil {
		return nil, err
	}
	return &_InfoDao{mc: mc}, nil
}

func (db *_InfoDao) Insert(ctx context.Context, dbItem *ApiCollInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_InfoDao) UpdateName(ctx context.Context, projectId, apiCollId, name, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": apiCollId, "projectId": projectId}, bson.M{"$set": bson.M{
		"name":         name,
		"updateUserId": updateUserId,
		"updateTime":   updateTime,
	}})
	return err
}

func (db *_InfoDao) UpdateDefaultAddr(ctx context.Context, projectId, apiCollId, defaultAddr, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": apiCollId, "projectId": projectId}, bson.M{"$set": bson.M{
		"defaultAddr":  defaultAddr,
		"updateUserId": updateUserId,
		"updateTime":   updateTime,
	}})
	return err
}

func (db *_InfoDao) UpdateEditMemberList(ctx context.Context, projectId, apiCollId string, memberUserIdList []string, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": apiCollId, "projectId": projectId}, bson.M{"$set": bson.M{
		"editMemberUserIdList": memberUserIdList,
		"updateUserId":         updateUserId,
		"updateTime":           updateTime,
	}})
	return err
}

func (db *_InfoDao) Exist(ctx context.Context, projectId, apiCollId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": apiCollId, "projectId": projectId})
	return count > 0, err
}

func (db *_InfoDao) Get(ctx context.Context, projectId, apiCollId string) (*ApiCollInfoDbItem, error) {
	retItem := &ApiCollInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": apiCollId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_InfoDao) Count(ctx context.Context, projectId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId})
	return uint32(count), err
}

func (db *_InfoDao) List(ctx context.Context, projectId string, filterByWatch bool, watchApiCollIdList []string, offset, limit int64) ([]*ApiCollInfoDbItem, error) {
	query := bson.M{"projectId": projectId}
	if filterByWatch {
		query["_id"] = bson.M{"$in": watchApiCollIdList}
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ApiCollInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_InfoDao) ListById(ctx context.Context, projectId string, apiCollIdList []string) ([]*ApiCollInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": apiCollIdList}, "projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*ApiCollInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_InfoDao) DistinctApiCollIdByProject(ctx context.Context, projectId string) ([]string, error) {
	itemList, err := db.mc.Distinct(ctx, "_id", bson.M{"projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, item := range itemList {
		retList = append(retList, item.(string))
	}
	return retList, nil
}

func (db *_InfoDao) Remove(ctx context.Context, projectId, apiCollId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": apiCollId, "projectId": projectId})
	return err
}
