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

type ExtraMenuDbItem struct {
	MenuId    string `bson:"_id"`
	Name      string `bson:"name"`
	Url       string `bson:"url"`
	TimeStamp int64  `bson:"timeStamp"`
	Weight    int32  `bson:"weight"`
}

func (item *ExtraMenuDbItem) ToExtraMenuItem() *client_cfg_api.ExtraMenuItem {
	return &client_cfg_api.ExtraMenuItem{
		Name:   item.Name,
		Url:    item.Url,
		MenuId: item.MenuId,
		Weight: item.Weight,
	}
}

func (item *ExtraMenuDbItem) ToExtraMenuAdminItem() *client_cfg_admin.ExtraMenuItem {
	return &client_cfg_admin.ExtraMenuItem{
		MenuId: item.MenuId,
		BasicInfo: &client_cfg_admin.BasicExtraMenuItem{
			Name: item.Name,
			Url:  item.Url,
		},
		TimeStamp: item.TimeStamp,
	}
}

type _ExtraMenuDao struct {
	mc *mongo.Collection
}

func newExtraMenuDao(db *mongo.Database) (*_ExtraMenuDao, error) {
	mc := db.Collection(db_ns.DB_NS_CLIENT_CFG + "menu")
	return &_ExtraMenuDao{mc: mc}, nil
}

func (db *_ExtraMenuDao) Insert(ctx context.Context, dbItem *ExtraMenuDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ExtraMenuDao) Exist(ctx context.Context, menuId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": menuId})
	return count > 0, err
}

func (db *_ExtraMenuDao) UpdateWeight(ctx context.Context, menuId string, weight int32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": menuId}, bson.M{"$set": bson.M{"weight": weight}})
	return err
}

func (db *_ExtraMenuDao) List(ctx context.Context) ([]*ExtraMenuDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"weight": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*ExtraMenuDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ExtraMenuDao) Remove(ctx context.Context, menuId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": menuId})
	return err
}
