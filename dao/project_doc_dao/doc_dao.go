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

type DocPermDbItem struct {
	ReadForAll           bool     `bson:"readForAll"`
	ExtraReadUserIdList  []string `bson:"readUserList"`
	WriteForAll          bool     `bson:"writeForAll"`
	ExtraWriteUserIdList []string `bson:"writeUserList"`
}

type BaseDocDbItem struct {
	Title   string        `bson:"title"`
	TagList []string      `bson:"tagList"`
	DocPerm DocPermDbItem `bson:"docPerm"`
}

type DocDbItem struct {
	DocId        string        `bson:"_id"`
	BaseInfo     BaseDocDbItem `bson:"baseInfo"`
	DocSpaceId   string        `bson:"docSpaceId"`
	ProjectId    string        `bson:"projectId"`
	CreateTime   int64         `bson:"createTime"`
	UpdateTime   int64         `bson:"updateTime"`
	CreateUserId string        `bson:"createUserId"`
	UpdateUserId string        `bson:"updateUserId"`
	MsgCount     uint32        `bson:"msgCount"`
}

func (item *DocDbItem) ToDoc(content string, userPerm *project_doc_api.UserPerm) *project_doc_api.Doc {
	return &project_doc_api.Doc{
		DocId: item.DocId,
		BaseInfo: &project_doc_api.BaseDoc{
			Title:   item.BaseInfo.Title,
			Content: content,
			TagList: item.BaseInfo.TagList,
			DocPerm: &project_doc_api.DocPerm{
				ReadForAll:           item.BaseInfo.DocPerm.ReadForAll,
				ExtraReadUserIdList:  item.BaseInfo.DocPerm.ExtraReadUserIdList,
				WriteForAll:          item.BaseInfo.DocPerm.WriteForAll,
				ExtraWriteUserIdList: item.BaseInfo.DocPerm.ExtraWriteUserIdList,
			},
		},
		DocSpaceId:   item.DocSpaceId,
		ProjectId:    item.ProjectId,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
		CreateUserId: item.CreateUserId,
		UpdateUserId: item.UpdateUserId,
		MsgCount:     item.MsgCount,
		UserPerm:     userPerm,
	}
}

func (item *DocDbItem) ToDocKey(userPerm *project_doc_api.UserPerm) *project_doc_api.DocKey {
	return &project_doc_api.DocKey{
		DocSpaceId:   item.DocSpaceId,
		ProjectId:    item.ProjectId,
		DocId:        item.DocId,
		Title:        item.BaseInfo.Title,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
		CreateUserId: item.CreateUserId,
		UpdateUserId: item.UpdateUserId,
		TagList:      item.BaseInfo.TagList,
		MsgCount:     item.MsgCount,
		UserPerm:     userPerm,
	}
}

type ListDocParam struct {
	ProjectId          string
	FilterByDocSpaceId bool
	DocSpaceId         string
	CurUserId          string
	SkipPermCheck      bool
	FilterByTag        bool
	TagList            []string
	FilterByWatch      bool
	Watch              bool
	WatchDocIdList     []string
}

func (param *ListDocParam) GenQuery() bson.M {
	andList := []bson.M{
		{
			"projectId": param.ProjectId,
		}}
	if param.FilterByDocSpaceId {
		andList = append(andList, bson.M{"docSpaceId": param.DocSpaceId})
	}
	if !param.SkipPermCheck {
		andList = append(andList, bson.M{"$or": []bson.M{
			{"baseInfo.docPerm.readForAll": true},
			{"baseInfo.docPerm.readUserList": param.CurUserId},
		}})
	}
	if param.FilterByTag {
		andList = append(andList, bson.M{"baseInfo.tagList": bson.M{"$in": param.TagList}})
	}
	if param.FilterByWatch {
		if param.Watch {
			andList = append(andList, bson.M{"_id": bson.M{"$in": param.WatchDocIdList}})
		} else {
			andList = append(andList, bson.M{"_id": bson.M{"$nin": param.WatchDocIdList}})
		}
	}
	return bson.M{"$and": andList}
}

type _DocDao struct {
	mc *mongo.Collection
}

func newDocDao(db *mongo.Database) (*_DocDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_DOC + "doc")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"projectId", 1}, {"docSpaceId", 1}, {"baseInfo.docPerm.readForAll", 1}, {"baseInfo.docPerm.readUserList", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"docSpaceId", 1}, {"baseInfo.tagList", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_DocDao{mc: mc}, nil
}

func (db *_DocDao) Insert(ctx context.Context, dbItem *DocDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_DocDao) UpdateUpdateTime(ctx context.Context, projectId, docSpaceId, docId, userId string, timeStamp int64) error {
	query := bson.M{"_id": docId, "projectId": projectId, "docSpaceId": docSpaceId}
	_, err := db.mc.UpdateOne(ctx, query, bson.M{"$set": bson.M{"updateTime": timeStamp, "updateUserId": userId}})
	return err
}

func (db *_DocDao) UpdateTitle(ctx context.Context, projectId, docSpaceId, docId, title, userId string) error {
	query := bson.M{"_id": docId, "projectId": projectId, "docSpaceId": docSpaceId}
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, query, bson.M{"$set": bson.M{"baseInfo.title": title, "updateTime": nowTime, "updateUserId": userId}})
	return err
}

func (db *_DocDao) UpdateDocPerm(ctx context.Context, projectId, docSpaceId, docId, userId string, dbItem *DocPermDbItem) error {
	query := bson.M{"_id": docId, "projectId": projectId, "docSpaceId": docSpaceId}
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, query, bson.M{"$set": bson.M{"baseInfo.docPerm": dbItem, "updateTime": nowTime, "updateUserId": userId}})
	return err
}

func (db *_DocDao) UpdateDocTags(ctx context.Context, projectId, docSpaceId, docId, userId string, tagList []string) error {
	query := bson.M{"_id": docId, "projectId": projectId, "docSpaceId": docSpaceId}
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, query, bson.M{"$set": bson.M{"baseInfo.tagList": tagList, "updateTime": nowTime, "updateUserId": userId}})
	return err
}

func (db *_DocDao) Exist(ctx context.Context, projectId, docSpaceId, docId string) (bool, error) {
	query := bson.M{"_id": docId, "projectId": projectId}
	if docSpaceId != "" {
		query["docSpaceId"] = docSpaceId
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return count > 0, err
}

func (db *_DocDao) Get(ctx context.Context, projectId, docSpaceId, docId string) (*DocDbItem, error) {
	query := bson.M{"_id": docId, "projectId": projectId}
	if docSpaceId != "" {
		query["docSpaceId"] = docSpaceId
	}
	retItem := &DocDbItem{}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}

func (db *_DocDao) Remove(ctx context.Context, projectId, docSpaceId, docId string) (uint32, error) {
	query := bson.M{"_id": docId, "projectId": projectId, "docSpaceId": docSpaceId}
	result, err := db.mc.DeleteOne(ctx, query)
	if err != nil {
		return 0, err
	}
	return uint32(result.DeletedCount), nil
}

func (db *_DocDao) ListTag(ctx context.Context, param *ListDocParam) ([]string, error) {
	tmpList, err := db.mc.Distinct(ctx, "baseInfo.tagList", param.GenQuery())
	if err != nil {
		return nil, err
	}
	retList := []string{}
	for _, tmpValue := range tmpList {
		if tmpValue.(string) != "" {
			retList = append(retList, tmpValue.(string))
		}
	}
	return retList, nil
}

func (db *_DocDao) Count(ctx context.Context, param *ListDocParam) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, param.GenQuery())
	return uint32(count), err
}

func (db *_DocDao) List(ctx context.Context, param *ListDocParam, offset, limit int64) ([]*DocDbItem, error) {
	cursor, err := db.mc.Find(ctx, param.GenQuery(), options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*DocDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_DocDao) ListById(ctx context.Context, projectId string, docIdList []string) ([]*DocDbItem, error) {
	if len(docIdList) == 0 {
		return []*DocDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": docIdList}, "projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*DocDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_DocDao) ListByIdOnly(ctx context.Context, docIdList []string) ([]*DocDbItem, error) {
	if len(docIdList) == 0 {
		return []*DocDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": docIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*DocDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_DocDao) IncMsgCount(ctx context.Context, projectId, docSpaceId, docId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": docId, "projectId": projectId, "docSpaceId": docSpaceId},
		bson.M{"$inc": bson.M{"msgCount": 1}})
	return err
}

func (db *_DocDao) DecMsgCount(ctx context.Context, projectId, docSpaceId, docId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": docId, "projectId": projectId, "docSpaceId": docSpaceId},
		bson.M{"$inc": bson.M{"msgCount": -1}})
	return err
}

func (db *_DocDao) ListByProject(ctx context.Context, projectId string) ([]*DocDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*DocDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_DocDao) ChangeDocSpace(ctx context.Context, projectId, docSpaceId, docId string, destDocSpaceId string) (bool, error) {
	result, err := db.mc.UpdateOne(ctx,
		bson.M{"_id": docId, "projectId": projectId, "docSpaceId": docSpaceId},
		bson.M{"$set": bson.M{"docSpaceId": destDocSpaceId}})
	if err != nil {
		return false, err
	}
	return result.ModifiedCount > 0, nil
}
