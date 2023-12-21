package pub_search_dao

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/db_ns"
	"atomgit.com/openlinksaas/proto-gen-go.git/pub_search_api"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SiteDbItem struct {
	SiteId      string `bson:"_id"`
	SiteName    string `bson:"siteName"`
	IconFileId  string `bson:"iconFileId"`
	SearchTpl   string `bson:"searchTpl"`
	CateId      string `bson:"cateId"`
	DefaultSite bool   `bson:"defaultSite"`
	UseBrowser  bool   `bson:"useBrowser"`
}

func (item *SiteDbItem) ToSite() *pub_search_api.Site {
	return &pub_search_api.Site{
		SiteId:      item.SiteId,
		SiteName:    item.SiteName,
		IconFileId:  item.IconFileId,
		SearchTpl:   item.SearchTpl,
		CateId:      item.CateId,
		DefaultSite: item.DefaultSite,
		UseBrowser:  item.UseBrowser,
	}
}

type _SiteDao struct {
	mc *mongo.Collection
}

func newSiteDao(db *mongo.Database) (*_SiteDao, error) {
	mc := db.Collection(db_ns.DB_NS_PUB_SEARCH + "site")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"cateId", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_SiteDao{mc: mc}, nil
}

func (db *_SiteDao) Insert(ctx context.Context, dbItem *SiteDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_SiteDao) Exist(ctx context.Context, siteId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": siteId})
	return count > 0, err
}

func (db *_SiteDao) Get(ctx context.Context, siteId string) (*SiteDbItem, error) {
	retItem := &SiteDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": siteId}).Decode(retItem)
	return retItem, err
}

func (db *_SiteDao) CountByCate(ctx context.Context, cateId string) (uint32, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"cateId": cateId})
	return uint32(count), err
}

func (db *_SiteDao) List(ctx context.Context, filterbyCateId bool, cateId string) ([]*SiteDbItem, error) {
	query := bson.M{}
	if filterbyCateId {
		query["cateId"] = cateId
	}
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSort(bson.M{"searchTpl": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*SiteDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_SiteDao) ListDefault(ctx context.Context) ([]*SiteDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"defaultSite": true}, options.Find().SetSort(bson.M{"searchTpl": 1}))
	if err != nil {
		return nil, err
	}
	retList := []*SiteDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_SiteDao) ListById(ctx context.Context, siteIdList []string) ([]*SiteDbItem, error) {
	if len(siteIdList) == 0 {
		return []*SiteDbItem{}, nil
	}
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": siteIdList}})
	if err != nil {
		return nil, err
	}
	retList := []*SiteDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_SiteDao) Remove(ctx context.Context, siteId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": siteId})
	return err
}

func (db *_SiteDao) Update(ctx context.Context, siteId, siteName, iconFileId, searchTpl, cateId string, defaultSite, useBrowser bool) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": siteId}, bson.M{"$set": bson.M{
		"siteName":    siteName,
		"iconFileId":  iconFileId,
		"searchTpl":   searchTpl,
		"cateId":      cateId,
		"defaultSite": defaultSite,
		"useBrowser":  useBrowser,
	}})
	return err
}
