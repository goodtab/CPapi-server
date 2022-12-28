package test_case_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicResultImageDbItem struct {
	ThumbFileId string `bson:"thumbFileId"`
	FileId      string `bson:"fileId"`
}

type BasicResultDbItem struct {
	Desc            string                   `bson:"desc"`
	ResultType      uint32                   `bson:"resultType"`
	ResultFrom      uint32                   `bson:"resultFrom"`
	ImageList       []BasicResultImageDbItem `bson:"imageList"`
	ExtraFileIdList []string                 `bson:"extraFileIdList"`
}

type ResultDbItem struct {
	ResultId     string            `bson:"_id"`
	EntryId      string            `bson:"entryId"`
	ProjectId    string            `bson:"projectId"`
	BasicResult  BasicResultDbItem `bson:"basicResult"`
	CreateTime   int64             `bson:"createTime"`
	CreateUserId string            `bson:"createUserId"`
}

func (item *ResultDbItem) ToResult() *project_test_case_api.Result {
	imageList := []*project_test_case_api.ResultImage{}
	for _, img := range item.BasicResult.ImageList {
		imageList = append(imageList, &project_test_case_api.ResultImage{
			ThumbFileId: img.ThumbFileId,
			FileId:      img.FileId,
		})
	}
	fileList := []*project_test_case_api.ResultFile{}
	for _, fileId := range item.BasicResult.ExtraFileIdList {
		fileList = append(fileList, &project_test_case_api.ResultFile{
			FileId: fileId,
		})
	}
	return &project_test_case_api.Result{
		ResultId:      item.ResultId,
		EntryId:       item.EntryId,
		ProjectId:     item.ProjectId,
		Desc:          item.BasicResult.Desc,
		ResultType:    project_test_case_api.RESULT_TYPE(item.BasicResult.ResultType),
		ResultFrom:    project_test_case_api.RESULT_FROM(item.BasicResult.ResultFrom),
		ImageList:     imageList,
		ExtraFileList: fileList,
		CreateTime:    item.CreateTime,
		CreateUserId:  item.CreateUserId,
	}
}

type _ResultDao struct {
	mc *mongo.Collection
}

func newResultDao(db *mongo.Database) (*_ResultDao, error) {
	mc := db.Collection(db_ns.DB_NS_TEST_CASE + "result")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"entryId", 1}, {"createTime", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"createUserId", 1}, {"createTime", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"createTime", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_ResultDao{mc: mc}, nil
}

func (db *_ResultDao) Insert(ctx context.Context, dbItem *ResultDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ResultDao) Exist(ctx context.Context, projectId, entryId, resultId string) (bool, error) {
	query := bson.M{"_id": resultId, "projectId": projectId}
	if entryId != "" {
		query["entryId"] = entryId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return count > 0, err
}

func (db *_ResultDao) Get(ctx context.Context, projectId, entryId, resultId string) (*ResultDbItem, error) {
	query := bson.M{"_id": resultId, "projectId": projectId}
	if entryId != "" {
		query["entryId"] = entryId
	}
	retItem := &ResultDbItem{}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}

func (db *_ResultDao) Remove(ctx context.Context, projectId, entryId, resultId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": resultId, "projectId": projectId, "entryId": entryId})
	return err
}

func (db *_ResultDao) RemoveByEntry(ctx context.Context, projectId, entryId string) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"projectId": projectId, "entryId": entryId})
	return err
}

func (db *_ResultDao) Count(ctx context.Context, projectId string, listParam *project_test_case_api.ListResultParam) (uint32, error) {
	query := db.genListQuery(projectId, listParam)
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_ResultDao) List(ctx context.Context, projectId string, listParam *project_test_case_api.ListResultParam, offset, limit int64) ([]*ResultDbItem, error) {
	query := db.genListQuery(projectId, listParam)
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"createTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*ResultDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ResultDao) genListQuery(projectId string, listParam *project_test_case_api.ListResultParam) bson.M {
	query := bson.M{
		"projectId": projectId,
	}
	if listParam.FilterByEntryId {
		query["entryId"] = listParam.EntryId
	}
	if listParam.FilterByMemberUserId {
		query["createUserId"] = listParam.MemberUserId
	}
	if listParam.FilterByResultType {
		query["basicResult.resultType"] = uint32(listParam.ResultType)
	}
	return query
}
