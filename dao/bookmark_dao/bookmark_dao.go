package bookmark_dao

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_bookmark_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BookMarkInfoDbItem struct {
	BookMarkId   string `bson:"_id"`
	ProjectId    string `bson:"projectId"`
	Title        string `bson:"title"`
	Url          string `bson:"url"`
	CateId       string `bson:"cateId"`
	CreateUserId string `bson:"createUserId"`
	CreateTime   int64  `bson:"createTime"`
}

func (item *BookMarkInfoDbItem) ToBookMarkInfo() *project_bookmark_api.BookMarkInfo {
	return &project_bookmark_api.BookMarkInfo{
		BookMarkId:   item.BookMarkId,
		Title:        item.Title,
		Url:          item.Url,
		CateId:       item.CateId,
		CreateUserId: item.CreateUserId,
		CreateTime:   item.CreateTime,
	}
}

type _BookMarkInfoDao struct {
	mc *mongo.Collection
}

func newBookMarkInfoDao(db *mongo.Database) (*_BookMarkInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_BOOKMARK + "bookmark")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"cateId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_BookMarkInfoDao{mc: mc}, nil
}

func (db *_BookMarkInfoDao) Insert(ctx context.Context, dbItem *BookMarkInfoDbItem) (string, error) {
	dbItem.BookMarkId = db.GenBookMarkId(dbItem.ProjectId, dbItem.Url)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return dbItem.BookMarkId, err
}

func (db *_BookMarkInfoDao) GenBookMarkId(projectId, url string) string {
	h := sha1.New()
	h.Write([]byte(url))
	urlData := h.Sum(nil)
	hashStr := strings.ToLower(hex.EncodeToString(urlData))
	return fmt.Sprintf("%s:%s", projectId, hashStr)
}

func (db *_BookMarkInfoDao) Exist(ctx context.Context, projectId, bookMarkId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": bookMarkId, "projectId": projectId})
	return count > 0, err
}

func (db *_BookMarkInfoDao) Get(ctx context.Context, projectId, bookMarkId string) (*BookMarkInfoDbItem, error) {
	retItem := &BookMarkInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": bookMarkId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_BookMarkInfoDao) UpdateCateId(ctx context.Context, projectId, bookMarkId, cateId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": bookMarkId, "projectId": projectId}, bson.M{"$set": bson.M{"cateId": cateId}})
	return err
}

func (db *_BookMarkInfoDao) Count(ctx context.Context, projectId string, filterByCateId bool, cateId string) (uint32, error) {
	query := bson.M{"projectId": projectId}
	if filterByCateId {
		query["cateId"] = cateId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_BookMarkInfoDao) List(ctx context.Context, projectId string, filterByCateId bool, cateId string, offset, limit int64) ([]*BookMarkInfoDbItem, error) {
	query := bson.M{"projectId": projectId}
	if filterByCateId {
		query["cateId"] = cateId
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*BookMarkInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_BookMarkInfoDao) Remove(ctx context.Context, projectId, bookMarkId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": bookMarkId, "projectId": projectId})
	return err
}
