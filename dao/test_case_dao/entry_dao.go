package test_case_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type EntryDbItem struct {
	EntryId       string `bson:"_id"`
	ProjectId     string `bson:"projectId"`
	EntryType     uint32 `bson:"entryType"`
	Title         string `bson:"title"`
	ParentEntryId string `bson:"parentEntryId"`
	TestCaseIndex uint32 `bson:"testCaseIndex"`
	CreateTime    int64  `bson:"createTime"`
	CreateUserId  string `bson:"createUserId"`
	UpdateTime    int64  `bson:"updateTime"`
	UpdateUserId  string `bson:"updateUserId"`
}

func (item *EntryDbItem) ToEntry() *project_test_case_api.Entry {
	return &project_test_case_api.Entry{
		EntryId:       item.EntryId,
		EntryType:     project_test_case_api.ENTRY_TYPE(item.EntryType),
		Title:         item.Title,
		ParentEntryId: item.ParentEntryId,
		TestCaseIndex: item.TestCaseIndex,
		CreateTime:    item.CreateTime,
		CreateUserId:  item.CreateUserId,
		UpdateTime:    item.UpdateTime,
		UpdateUserId:  item.UpdateUserId,
	}
}

type _EntryDao struct {
	mc *mongo.Collection
}

func newEntryDao(db *mongo.Database) (*_EntryDao, error) {
	mc := db.Collection(db_ns.DB_NS_TEST_CASE + "entry")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"parentEntryId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_EntryDao{mc: mc}, nil
}

func (db *_EntryDao) Insert(ctx context.Context, dbItem *EntryDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_EntryDao) Exist(ctx context.Context, projectId, entryId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": entryId, "projectId": projectId})
	return count > 0, err
}

func (db *_EntryDao) Get(ctx context.Context, projectId, entryId string) (*EntryDbItem, error) {
	retItem := &EntryDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": entryId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_EntryDao) CountByParent(ctx context.Context, projectId, parentEntryId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"projectId": projectId, "parentEntryId": parentEntryId})
	return uint32(count), err
}

func (db *_EntryDao) ListByParent(ctx context.Context, projectId, parentEntryId string) ([]*EntryDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "parentEntryId": parentEntryId}, options.Find().SetSort(bson.M{"createTime": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*EntryDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_EntryDao) ListById(ctx context.Context, projectId string, entryIdList []string) ([]*EntryDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId, "_id": bson.M{"$in": entryIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*EntryDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_EntryDao) UpdateTitle(ctx context.Context, projectId, entryId, title string, nowTime int64, updateUserId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": entryId, "projectId": projectId},
		bson.M{"$set": bson.M{
			"title":        title,
			"updateTime":   nowTime,
			"updateUserId": updateUserId,
		}})
	return err
}

func (db *_EntryDao) UpdateParent(ctx context.Context, projectId, entryId, parentEntryId string, nowTime int64, updateUserId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": entryId, "projectId": projectId},
		bson.M{"$set": bson.M{
			"parentEntryId": parentEntryId,
			"updateTime":    nowTime,
			"updateUserId":  updateUserId,
		}})
	return err
}

func (db *_EntryDao) Remove(ctx context.Context, projectId, entryId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": entryId, "projectId": projectId})
	return err
}
