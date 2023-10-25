package project_doc_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type DocPermDbItem struct {
	ReadForAll           bool     `bson:"readForAll"`
	ExtraReadUserIdList  []string `bson:"readUserList"`
	WriteForAll          bool     `bson:"writeForAll"`
	ExtraWriteUserIdList []string `bson:"writeUserList"`
}

type BaseDocDbItem struct {
	Title     string        `bson:"title"`
	TagIdList []string      `bson:"tagIdList"`
	DocPerm   DocPermDbItem `bson:"docPerm"`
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

type ListDocParam struct {
	ProjectId          string
	FilterByDocSpaceId bool
	DocSpaceId         string
	CurUserId          string
	SkipPermCheck      bool
	// FilterByWatch      bool
	// Watch              bool
	FilterByTagIdList bool
	TagIdList         []string
	// WatchDocIdList    []string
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
	if param.FilterByTagIdList {
		andList = append(andList, bson.M{"baseInfo.tagIdList": bson.M{"$in": param.TagIdList}})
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
	})
	if err != nil {
		return nil, err
	}
	return &_DocDao{mc: mc}, nil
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
