package project_vc_dao

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_vc_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BaseBlockDbItem struct {
	Title string `bson:"title"`
}

type BlockDbItem struct {
	BlockId          string          `bson:"_id"`
	BaseInfo         BaseBlockDbItem `bson:"baseInfo"`
	BlockCollId      string          `bson:"blockCollId"`
	ProjectId        string          `bson:"projectId"`
	CreateTime       int64           `bson:"createTime"`
	UpdateTime       int64           `bson:"updateTime"`
	CreateUserId     string          `bson:"createUserId"`
	RecvContentCount uint32          `bson:"recvContentCount"`
	Removed          bool            `bson:"removed"`
}

func (item *BlockDbItem) ToBlock() *project_vc_api.Block {
	return &project_vc_api.Block{
		BlockId: item.BlockId,
		BaseInfo: &project_vc_api.BaseBlock{
			Title: item.BaseInfo.Title,
		},
		BlockCollId:      item.BlockCollId,
		ProjectId:        item.ProjectId,
		CreateTime:       item.CreateTime,
		UpdateTime:       item.UpdateTime,
		CreateUserId:     item.CreateUserId,
		RecvContentCount: item.RecvContentCount,
	}
}

type _BlockDao struct {
	mc *mongo.Collection
}

func newBlockDao(db *mongo.Database) (*_BlockDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_VC + "block")
	_, err := mc.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{
			Keys: bson.D{{"blockCollId", 1}, {"updateTime", 1}},
		},
		{
			Keys: bson.D{{"projectId", 1}, {"updateTime", 1}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &_BlockDao{mc: mc}, nil
}

func (db *_BlockDao) Insert(ctx context.Context, dbItem *BlockDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_BlockDao) UpdateBaseInfo(ctx context.Context, projectId, blockCollId, blockId string, dbItem *BaseBlockDbItem) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": blockId, "blockCollId": blockCollId, "projectId": projectId},
		bson.M{"$set": bson.M{"baseInfo": dbItem, "updateTime": nowTime}})
	return err
}

func (db *_BlockDao) UpdateRemoveFlag(ctx context.Context, projectId, blockCollId, blockId string, removeFlag bool) (uint32, error) {
	nowTime := time.Now().UnixNano() / 1e6
	result, err := db.mc.UpdateOne(ctx, bson.M{"_id": blockId, "blockCollId": blockCollId, "projectId": projectId},
		bson.M{"$set": bson.M{"removed": removeFlag, "updateTime": nowTime}})
	if err != nil {
		return 0, err
	}
	return uint32(result.ModifiedCount), nil
}

func (db *_BlockDao) Count(ctx context.Context, projectId, blockCollId string, filterRemoveFlag, removeFlag bool) (uint32, error) {
	query := bson.M{"blockCollId": blockCollId, "projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_BlockDao) List(ctx context.Context, projectId, blockCollId string, filterRemoveFlag, removeFlag bool, offset, limit int64) ([]*BlockDbItem, error) {
	query := bson.M{"blockCollId": blockCollId, "projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*BlockDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_BlockDao) ListByProjectId(ctx context.Context, projectId string, filterRemoveFlag, removeFlag bool) ([]*BlockDbItem, error) {
	query := bson.M{"projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*BlockDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_BlockDao) Exist(ctx context.Context, projectId, blockCollId, blockId string, filterRemoveFlag, removeFlag bool) (bool, error) {
	query := bson.M{"_id": blockId, "blockCollId": blockCollId, "projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return count > 0, err
}

func (db *_BlockDao) Get(ctx context.Context, projectId, blockCollId, blockId string) (*BlockDbItem, error) {
	query := bson.M{"_id": blockId, "blockCollId": blockCollId, "projectId": projectId}
	retItem := &BlockDbItem{}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}

func (db *_BlockDao) GetByBlockId(ctx context.Context, blockId string) (*BlockDbItem, error) {
	query := bson.M{"_id": blockId}
	retItem := &BlockDbItem{}
	err := db.mc.FindOne(ctx, query).Decode(retItem)
	return retItem, err
}

func (db *_BlockDao) IncRecvContentCount(ctx context.Context, blockId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": blockId}, bson.M{"$inc": bson.M{"recvContentCount": 1}})
	return err
}
