package pub_search_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/pub_search_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SiteCateDbItem struct {
	CateId     string `bson:"_id"`
	CateName   string `bson:"cateName"`
	OrderIndex uint32 `bson:"orderIndex"`
	SiteCount  uint32 `bson:"siteCount"`
}

func (item *SiteCateDbItem) ToSiteCate() *pub_search_api.SiteCate {
	return &pub_search_api.SiteCate{
		CateId:     item.CateId,
		CateName:   item.CateName,
		OrderIndex: item.OrderIndex,
		SiteCount:  item.SiteCount,
	}
}

type _SiteCateDao struct {
	mc *mongo.Collection
}

func newSiteCateDao(db *mongo.Database) (*_SiteCateDao, error) {
	mc := db.Collection(db_ns.DB_NS_PUB_SEARCH + "cate")
	return &_SiteCateDao{mc: mc}, nil
}

func (db *_SiteCateDao) Insert(ctx context.Context, dbItem *SiteCateDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_SiteCateDao) Exist(ctx context.Context, cateId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": cateId})
	return count > 0, err
}

func (db *_SiteCateDao) Get(ctx context.Context, cateId string) (*SiteCateDbItem, error) {
	retItem := &SiteCateDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": cateId}).Decode(retItem)
	return retItem, err
}

func (db *_SiteCateDao) List(ctx context.Context) ([]*SiteCateDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"orderIndex": 1}))
	if err != nil {
		return nil, err
	}

	retList := []*SiteCateDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_SiteCateDao) Remove(ctx context.Context, cateId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": cateId})
	return err
}

func (db *_SiteCateDao) Update(ctx context.Context, cateId, cateName string, orderIndex uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId}, bson.M{"$set": bson.M{
		"cateName":   cateName,
		"orderIndex": orderIndex,
	}})
	return err
}

func (db *_SiteCateDao) UpdateSiteCount(ctx context.Context, cateId string, siteCount uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": cateId}, bson.M{"$set": bson.M{"siteCount": siteCount}})
	return err
}
