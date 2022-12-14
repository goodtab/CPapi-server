package project_doc_dao

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BaseDocSpaceDbItem struct {
	Title string `bson:"title"`
}

type DocSpaceDbItem struct {
	DocSpaceId     string             `bson:"_id"`
	BaseInfo       BaseDocSpaceDbItem `bson:"baseInfo"`
	ProjectId      string             `bson:"projectId"`
	CreateTime     int64              `bson:"createTime"`
	UpdateTime     int64              `bson:"updateTime"`
	CreateUserId   string             `bson:"createUserId"`
	DocCount       uint32             `bson:"docCount"`
	SystemDocSpace bool               `bson:"systemDocSpace"`
	Removed        bool               `bson:"removed"`
}

func (item *DocSpaceDbItem) ToDocSpace(userPerm *project_doc_api.UserPerm) *project_doc_api.DocSpace {
	return &project_doc_api.DocSpace{
		DocSpaceId: item.DocSpaceId,
		BaseInfo: &project_doc_api.BaseDocSpace{
			Title: item.BaseInfo.Title,
		},
		ProjectId:      item.ProjectId,
		CreateTime:     item.CreateTime,
		UpdateTime:     item.UpdateTime,
		CreateUserId:   item.CreateUserId,
		DocCount:       item.DocCount,
		SystemDocSpace: item.SystemDocSpace,
		UserPerm:       userPerm,
	}
}

type _DocSpaceDao struct {
	mc *mongo.Collection
}

func newDocSpaceDao(db *mongo.Database) (*_DocSpaceDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_DOC + "space")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_DocSpaceDao{mc: mc}, nil
}

func (db *_DocSpaceDao) Insert(ctx context.Context, dbItem *DocSpaceDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_DocSpaceDao) List(ctx context.Context, projectId string, filterRemoveFlag, removeFlag bool) ([]*DocSpaceDbItem, error) {
	query := bson.M{"projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*DocSpaceDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_DocSpaceDao) UpdateBaseInfo(ctx context.Context, projectId, docSpaceId string, dbItem *BaseDocSpaceDbItem) error {
	updateTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": docSpaceId, "projectId": projectId}, bson.M{"$set": bson.M{"baseInfo": dbItem, "updateTime": updateTime}})
	return err
}

func (db *_DocSpaceDao) UpdateRemoveFlag(ctx context.Context, projectId, docSpaceId string, removeFlag bool) error {
	updateTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": docSpaceId, "projectId": projectId}, bson.M{"$set": bson.M{"removed": removeFlag, "updateTime": updateTime}})
	return err
}

func (db *_DocSpaceDao) Exist(ctx context.Context, projectId, docSpaceId string, filterRemoveFlag, removeFlag bool) (bool, error) {
	query := bson.M{"_id": docSpaceId, "projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return count > 0, err
}

func (db *_DocSpaceDao) Get(ctx context.Context, projectId, docSpaceId string, filterRemoveFlag, removeFlag bool) (*DocSpaceDbItem, error) {
	query := bson.M{"_id": docSpaceId, "projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	retItem := &DocSpaceDbItem{}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}

func (db *_DocSpaceDao) IncDocCount(ctx context.Context, projectId, docSpaceId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": docSpaceId, "projectId": projectId}, bson.M{"$inc": bson.M{"docCount": 1}})
	return err
}

func (db *_DocSpaceDao) DecDocCount(ctx context.Context, projectId, docSpaceId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": docSpaceId, "projectId": projectId}, bson.M{"$inc": bson.M{"docCount": -1}})
	return err
}
