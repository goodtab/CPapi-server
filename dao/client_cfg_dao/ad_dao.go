package client_cfg_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/client_cfg_api"
	"jihulab.com/linksaas/server/admin-proto-gen-go/client_cfg_admin"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type AdDbItem struct {
	AdId      string `bson:"_id"`
	Url       string `bson:"url"`
	ImgUrl    string `bson:"imgUrl"`
	TimeStamp int64  `bson:"timeStamp"`
	Weight    int32  `bson:"weight"`
}

func (item *AdDbItem) ToAdItem() *client_cfg_api.AdItem {
	return &client_cfg_api.AdItem{
		Url:    item.Url,
		ImgUrl: item.ImgUrl,
		AdId:   item.AdId,
		Weight: item.Weight,
	}
}

func (item *AdDbItem) ToAdAdminItem() *client_cfg_admin.AdItem {
	return &client_cfg_admin.AdItem{
		AdId: item.AdId,
		BasicInfo: &client_cfg_admin.BasicAdItem{
			Url:    item.Url,
			ImgUrl: item.ImgUrl,
		},
		TimeStamp: item.TimeStamp,
	}
}

type _AdDao struct {
	mc *mongo.Collection
}

func newAdDao(db *mongo.Database) (*_AdDao, error) {
	mc := db.Collection(db_ns.DB_NS_CLIENT_CFG + "ad")
	return &_AdDao{mc: mc}, nil
}

func (db *_AdDao) Insert(ctx context.Context, dbItem *AdDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AdDao) Exist(ctx context.Context, adId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": adId})
	return count > 0, err
}

func (db *_AdDao) UpdateWeight(ctx context.Context, adId string, weight int32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": adId}, bson.M{"$set": bson.M{"weight": weight}})
	return err
}

func (db *_AdDao) List(ctx context.Context) ([]*AdDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"weight": -1}))
	if err != nil {
		return nil, err
	}
	retList := []*AdDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_AdDao) Remove(ctx context.Context, adId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": adId})
	return err
}
