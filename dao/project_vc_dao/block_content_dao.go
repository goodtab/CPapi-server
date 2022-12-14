package project_vc_dao

import (
	"context"
	"fmt"
	"sort"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_vc_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BlockContentDbItem struct {
	ContentId   string `bson:"_id"`
	BlockId     string `bson:"blockId"`
	TimeStamp   int64  `bson:"timeStamp"`
	ContentType uint32 `bson:"contentType"`
	Content     string `bson:"content"`
}

func (item *BlockContentDbItem) ToBlockContent() *project_vc_api.BlockContent {
	return &project_vc_api.BlockContent{
		BlockId:     item.BlockId,
		TimeStamp:   item.TimeStamp,
		ContentType: project_vc_api.BLOCK_CONTENT_TYPE(item.ContentType),
		Content:     item.Content,
	}
}

type _BlockContentDao struct {
	mc *mongo.Collection
}

func newBlockContentDao(db *mongo.Database) (*_BlockContentDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_VC + "block_content")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"blockId", 1}, {"timeStamp", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_BlockContentDao{mc: mc}, nil
}

func (db *_BlockContentDao) Insert(ctx context.Context, dbItem *BlockContentDbItem) error {
	dbItem.ContentId = db.genContentId(dbItem.BlockId, dbItem.TimeStamp)
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_BlockContentDao) genContentId(blockId string, timeStamp int64) string {
	return fmt.Sprintf("%s:%d", blockId, timeStamp)
}

func (db *_BlockContentDao) List(ctx context.Context, blockId string, limit int64) ([]*BlockContentDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"blockId": blockId}, options.Find().SetLimit(limit).SetSort(bson.M{"timeStamp": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*BlockContentDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_BlockContentDao) DistinctTimeStamp(ctx context.Context, blockId string) ([]int64, error) {
	tmpList, err := db.mc.Distinct(ctx, "timeStamp", bson.M{"blockId": blockId})
	if err != nil {
		return nil, err
	}
	retList := []int64{}
	for _, tmpValue := range tmpList {
		retList = append(retList, tmpValue.(int64))
	}
	sort.Slice(retList, func(i, j int) bool { return !(retList[i] < retList[j]) })
	return retList, nil
}

func (db *_BlockContentDao) RemoveTimeStamp(ctx context.Context, blockId string, timeStmapList []int64) error {
	_, err := db.mc.DeleteMany(ctx, bson.M{"blockId": blockId, "timeStamp": bson.M{"$in": timeStmapList}})
	return err
}
