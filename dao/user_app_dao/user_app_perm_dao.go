package user_app_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/user_app_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type UserAppNetPermDbItem struct {
	CrossDomainHttp bool `bson:"crossDomainHttp"`
	ProxyRedis      bool `bson:"proxyRedis"`
	ProxyMysql      bool `bson:"proxyMysql"`
	ProxyPostGres   bool `bson:"proxyPostGres"`
	ProxyMongo      bool `bson:"proxyMongo"`
	ProxySsh        bool `bson:"proxySsh"`
	NetUtil         bool `bson:"netUtil"`
}

type UserAppFsPermDbItem struct {
	ReadFile  bool `bson:"readFile"`
	WriteFile bool `bson:"writeFile"`
}

type UserAppExtraPermDbItem struct {
	CrossOriginIsolated bool `bson:"crossOriginIsolated"`
	OpenBrowser         bool `bson:"openBrowser"`
}

type UserAppPermDbItem struct {
	AppId     string                 `bson:"_id"`
	NetPerm   UserAppNetPermDbItem   `bson:"netPerm"`
	FsPerm    UserAppFsPermDbItem    `bson:"fsPerm"`
	ExtraPerm UserAppExtraPermDbItem `bson:"extraPerm"`
}

func (item *UserAppPermDbItem) ToUserAppPerm() *user_app_api.UserAppPerm {
	return &user_app_api.UserAppPerm{
		NetPerm: &user_app_api.UserAppNetPerm{
			CrossDomainHttp: item.NetPerm.CrossDomainHttp,
			ProxyRedis:      item.NetPerm.ProxyRedis,
			ProxyMysql:      item.NetPerm.ProxyMysql,
			ProxyPostGres:   item.NetPerm.ProxyPostGres,
			ProxyMongo:      item.NetPerm.ProxyMongo,
			ProxySsh:        item.NetPerm.ProxySsh,
			NetUtil:         item.NetPerm.NetUtil,
		},
		FsPerm: &user_app_api.UserAppFsPerm{
			ReadFile:  item.FsPerm.ReadFile,
			WriteFile: item.FsPerm.WriteFile,
		},
		ExtraPerm: &user_app_api.UserAppExtraPerm{
			CrossOriginIsolated: item.ExtraPerm.CrossOriginIsolated,
			OpenBrowser:         item.ExtraPerm.OpenBrowser,
		},
	}
}

type _UserAppPermDao struct {
	mc *mongo.Collection
}

func newUserAppPermDao(db *mongo.Database) (*_UserAppPermDao, error) {
	mc := db.Collection(db_ns.DB_NS_USER_APP + "user_app_perm")
	return &_UserAppPermDao{mc: mc}, nil
}

func (db *_UserAppPermDao) Set(ctx context.Context, dbItem *UserAppPermDbItem) error {
	_, err := db.mc.UpdateByID(ctx, dbItem.AppId, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_UserAppPermDao) Get(ctx context.Context, appId string) (*UserAppPermDbItem, error) {
	retItem := &UserAppPermDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": appId}).Decode(retItem)
	return retItem, err
}

func (db *_UserAppPermDao) Remove(ctx context.Context, appId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": appId})
	return err
}
