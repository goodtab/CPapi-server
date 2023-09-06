package pub_search_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type UserSiteDbItem struct {
	UserId     string   `bson:"_id"`
	SiteIdList []string `bson:"siteIdList"`
}

type _UserSiteDao struct {
	mc *mongo.Collection
}

func newUserSiteDao(db *mongo.Database) (*_UserSiteDao, error) {
	mc := db.Collection(db_ns.DB_NS_PUB_SEARCH + "user_site")
	return &_UserSiteDao{mc: mc}, nil
}

func (db *_UserSiteDao) Insert(ctx context.Context, dbItem *UserSiteDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_UserSiteDao) Exist(ctx context.Context, userId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": userId})
	return count > 0, err
}

func (db *_UserSiteDao) Get(ctx context.Context, userId string) (*UserSiteDbItem, error) {
	retItem := &UserSiteDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": userId}).Decode(retItem)
	return retItem, err
}

func (db *_UserSiteDao) Update(ctx context.Context, userId string, siteIdList []string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": userId}, bson.M{"$set": bson.M{"siteIdList": siteIdList}})
	return err
}
