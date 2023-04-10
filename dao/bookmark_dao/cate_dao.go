package bookmark_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_bookmark_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type CateInfoDbItem struct {
	CateId        string `bson:"_id"`
	ProjectId     string `bson:"projectId"`
	CateName      string `bson:"cateName"`
	BookMarkCount uint32 `bson:"bookMarkCount"`
	CreateUserId  string `bson:"createUserId"`
	CreateTime    int64  `bson:"createTime"`
	UpdateUserId  string `bson:"updateUserId"`
	UpdateTime    int64  `bson:"updateTime"`
}

func (item *CateInfoDbItem) ToCateInfo() *project_bookmark_api.CateInfo {
	return &project_bookmark_api.CateInfo{
		CateId:        item.CateId,
		CateName:      item.CateName,
		BookMarkCount: item.BookMarkCount,
		CreateUserId:  item.CreateUserId,
		CreateTime:    item.CreateTime,
		UpdateUserId:  item.UpdateUserId,
		UpdateTime:    item.UpdateTime,
	}
}

type _CateInfoDao struct {
	mc *mongo.Collection
}

func newCateInfoDao(db *mongo.Database) (*_CateInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_BOOKMARK + "cate")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_CateInfoDao{mc: mc}, nil
}

func (db *_CateInfoDao) Insert(ctx context.Context, dbItem *CateInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_CateInfoDao) UpdateName(ctx context.Context, projectId, cateId string, cateName, updateUserId string, updateTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId, "projectId": projectId},
		bson.M{"$set": bson.M{
			"cateName":     cateName,
			"updateUserId": updateUserId,
			"updateTime":   updateTime,
		}})
	return err
}

func (db *_CateInfoDao) UpdateBookMarkCount(ctx context.Context, projectId, cateId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId, "projectId": projectId},
		bson.M{"$set": bson.M{
			"bookMarkCount": count,
		}})
	return err
}

func (db *_CateInfoDao) Remove(ctx context.Context, projectId, cateId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": cateId, "projectId": projectId})
	return err
}

func (db *_CateInfoDao) Get(ctx context.Context, projectId, cateId string) (*CateInfoDbItem, error) {
	retItem := &CateInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": cateId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_CateInfoDao) Exist(ctx context.Context, projectId, cateId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": cateId, "projectId": projectId})
	return count > 0, err
}

func (db *_CateInfoDao) List(ctx context.Context, projectId string) ([]*CateInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId}, options.Find().SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*CateInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_CateInfoDao) ListById(ctx context.Context, projectId string, cateIdList []string) ([]*CateInfoDbItem, error) {
	if len(cateIdList) == 0 {
		return []*CateInfoDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": cateIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*CateInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
