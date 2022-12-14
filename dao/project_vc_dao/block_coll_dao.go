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

type BaseBlockCollDbItem struct {
	Title string `bson:"title"`
}

type BlockCollDbItem struct {
	BlockCollId  string              `bson:"_id"`
	BaseInfo     BaseBlockCollDbItem `bson:"baseInfo"`
	ProjectId    string              `bson:"projectId"`
	AccessToken  string              `bson:"accessToken"`
	CreateTime   int64               `bson:"createTime"`
	UpdateTime   int64               `bson:"updateTime"`
	CreateUserId string              `bson:"createUserId"`
	BlockCount   uint32              `bson:"blockCount"`
	Removed      bool                `bson:"removed"`
}

func (item *BlockCollDbItem) ToBlockColl() *project_vc_api.BlockColl {
	return &project_vc_api.BlockColl{
		BlockCollId: item.BlockCollId,
		BaseInfo: &project_vc_api.BaseBlockColl{
			Title: item.BaseInfo.Title,
		},
		ProjectId:    item.ProjectId,
		AccessToken:  item.AccessToken,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
		CreateUserId: item.CreateUserId,
		BlockCount:   item.BlockCount,
	}
}

type _BlockCollDao struct {
	mc *mongo.Collection
}

func newBlockCollDao(db *mongo.Database) (*_BlockCollDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_VC + "block_coll")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"projectId", 1}, {"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_BlockCollDao{mc: mc}, nil
}

func (db *_BlockCollDao) Insert(ctx context.Context, dbItem *BlockCollDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_BlockCollDao) UpdateBaseInfo(ctx context.Context, projectId, blockCollId string, dbItem *BaseBlockCollDbItem) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": blockCollId, "projectId": projectId}, bson.M{"$set": bson.M{"baseInfo": dbItem, "updateTime": nowTime}})
	return err
}

func (db *_BlockCollDao) UpdateAccessToken(ctx context.Context, projectId, blockCollId, accessToken string) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": blockCollId, "projectId": projectId}, bson.M{"$set": bson.M{"accessToken": accessToken, "updateTime": nowTime}})
	return err
}

func (db *_BlockCollDao) Get(ctx context.Context, projectId, blockCollId string) (*BlockCollDbItem, error) {
	retItem := &BlockCollDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": blockCollId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_BlockCollDao) Exist(ctx context.Context, projectId, blockCollId string, filterRemoveFlag, removeFlag bool) (bool, error) {
	query := bson.M{"_id": blockCollId, "projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return count > 0, err
}

func (db *_BlockCollDao) Count(ctx context.Context, projectId string, filterRemoveFlag, removeFlag bool) (uint32, error) {
	query := bson.M{"projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_BlockCollDao) List(ctx context.Context, projectId string, filterRemoveFlag, removeFlag bool, offset, limit int64) ([]*BlockCollDbItem, error) {
	query := bson.M{"projectId": projectId}
	if filterRemoveFlag {
		query["removed"] = removeFlag
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(bson.M{"updateTime": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*BlockCollDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
func (db *_BlockCollDao) UpdateRemoveFlag(ctx context.Context, projectId, blockCollId string, removeFlag bool) error {
	nowTime := time.Now().UnixNano() / 1e6
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": blockCollId, "projectId": projectId}, bson.M{"$set": bson.M{"removed": removeFlag, "updateTime": nowTime}})
	return err

}

func (db *_BlockCollDao) IncBlockCount(ctx context.Context, projectId, blockCollId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": blockCollId, "projectId": projectId}, bson.M{"$inc": bson.M{"blockCount": 1}})
	return err
}

func (db *_BlockCollDao) DecBlockCount(ctx context.Context, projectId, blockCollId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": blockCollId, "projectId": projectId}, bson.M{"$inc": bson.M{"blockCount": -1}})
	return err
}
