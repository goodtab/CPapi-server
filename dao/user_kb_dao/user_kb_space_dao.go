package user_kb_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/user_kb_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BasicKbSpaceInfoDbItem struct {
	SpaceName string `bson:"spaceName"`
}

type KbSpaceInfoDbItem struct {
	SpaceId     string                 `bson:"_id"`
	BasicInfo   BasicKbSpaceInfoDbItem `bson:"basicInfo"`
	CreateTime  int64                  `bson:"createTime"`
	UpdateTime  int64                  `bson:"updateTime"`
	Default     bool                   `bson:"default"`
	OwnerUserId string                 `bson:"ownerUserId"`
	KbSpaceType uint32                 `bson:"kbSpaceType"`
	SshPubKey   string                 `bson:"sshPubKey"`
	DocCount    uint32                 `bson:"docCount"`
}

func (item *KbSpaceInfoDbItem) ToKbSpaceInfo() *user_kb_api.KbSpaceInfo {
	return &user_kb_api.KbSpaceInfo{
		SpaceId: item.SpaceId,
		BasicInfo: &user_kb_api.BasicKbSpaceInfo{
			SpaceName: item.BasicInfo.SpaceName,
		},
		CreateTime:  item.CreateTime,
		UpdateTime:  item.UpdateTime,
		Default:     item.Default,
		OwnerUserId: item.OwnerUserId,
		KbSpaceType: user_kb_api.KB_SPACE_TYPE(item.KbSpaceType),
		SshPubKey:   item.SshPubKey,
		DocCount:    item.DocCount,
	}
}

type _UserKbSpaceInfoDao struct {
	mc *mongo.Collection
}

func newUserKbSpaceInfoDao(db *mongo.Database) (*_UserKbSpaceInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_USER_KB + "space")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"ownerUserId", 1}, {"createTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_UserKbSpaceInfoDao{mc: mc}, nil
}

func (db *_UserKbSpaceInfoDao) Insert(ctx context.Context, dbItem *KbSpaceInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserKbSpaceInfoDao) UpdateBasicInfo(ctx context.Context, ownerUserId, spaceId string, dbItem *BasicKbSpaceInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": spaceId, "ownerUserId": ownerUserId}, bson.M{"$set": bson.M{"basicInfo": dbItem}})
	return err
}

func (db *_UserKbSpaceInfoDao) UpdateDocCount(ctx context.Context, ownerUserId, spaceId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": spaceId, "ownerUserId": ownerUserId}, bson.M{"$set": bson.M{"docCount": count}})
	return err
}

func (db *_UserKbSpaceInfoDao) Exist(ctx context.Context, ownerUserId, spaceId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": spaceId, "ownerUserId": ownerUserId})
	return count > 0, err
}

func (db *_UserKbSpaceInfoDao) Remove(ctx context.Context, ownerUserId, spaceId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": spaceId, "ownerUserId": ownerUserId})
	return err
}

func (db *_UserKbSpaceInfoDao) Get(ctx context.Context, ownerUserId, spaceId string) (*KbSpaceInfoDbItem, error) {
	retItem := &KbSpaceInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": spaceId, "ownerUserId": ownerUserId}).Decode(retItem)
	return retItem, err
}

func (db *_UserKbSpaceInfoDao) List(ctx context.Context, ownerUserId string) ([]*KbSpaceInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"ownerUserId": ownerUserId}, options.Find().SetSort(bson.M{"createTime": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*KbSpaceInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}
