package project_app_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/project_app_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type MinAppNetPermDbItem struct {
	CrossDomainHttp bool `bson:"crossDomainHttp"`
	ProxyRedis      bool `bson:"proxyRedis"`
	ProxyMysql      bool `bson:"proxyMysql"`
	ProxyPostGres   bool `bson:"proxyPostGres"`
	ProxyMongo      bool `bson:"proxyMongo"`
	ProxySsh        bool `bson:"proxySsh"`
	NetUtil         bool `bson:"netUtil"`
}

type MinAppMemberPermDbItem struct {
	ListMember      bool `bson:"listMember"`
	ListGoalHistory bool `bson:"listGoalHistory"`
}

type MinAppIssuePermDbItem struct {
	ListMyTask  bool `bson:"listMyTask"`
	ListAllTask bool `bson:"listAllTask"`
	ListMyBug   bool `bson:"listMyBug"`
	ListAllBug  bool `bson:"listAllBug"`
}

type MinAppEventPermDbItem struct {
	ListMyEvent  bool `bson:"listMyEvent"`
	ListAllEvent bool `bson:"listAllEvent"`
}

type MinAppFsPermDbItem struct {
	ReadFile  bool `bson:"readFile"`
	WriteFile bool `bson:"writeFile"`
}

type MinAppExtraPermDbItem struct {
	CrossOriginIsolated bool `bson:"crossOriginIsolated"`
	OpenBrowser         bool `bson:"openBrowser"`
}

type MinAppPermDbItem struct {
	AppId      string                 `bson:"_id"`
	NetPerm    MinAppNetPermDbItem    `bson:"netPerm"`
	MemberPerm MinAppMemberPermDbItem `bson:"memberPerm"`
	IssuePerm  MinAppIssuePermDbItem  `bson:"issuePerm"`
	EventPerm  MinAppEventPermDbItem  `bson:"eventPerm"`
	FsPerm     MinAppFsPermDbItem     `bson:"fsPerm"`
	ExtraPerm  MinAppExtraPermDbItem  `bson:"extraPerm"`
}

func (item *MinAppPermDbItem) ToMinAppPerm() *project_app_api.MinAppPerm {
	return &project_app_api.MinAppPerm{
		NetPerm: &project_app_api.MinAppNetPerm{
			CrossDomainHttp: item.NetPerm.CrossDomainHttp,
			ProxyRedis:      item.NetPerm.ProxyRedis,
			ProxyMysql:      item.NetPerm.ProxyMysql,
			ProxyPostGres:   item.NetPerm.ProxyPostGres,
			ProxyMongo:      item.NetPerm.ProxyMongo,
			ProxySsh:        item.NetPerm.ProxySsh,
			NetUtil:         item.NetPerm.NetUtil,
		},
		MemberPerm: &project_app_api.MinAppMemberPerm{
			ListMember:      item.MemberPerm.ListMember,
			ListGoalHistory: item.MemberPerm.ListGoalHistory,
		},
		IssuePerm: &project_app_api.MinAppIssuePerm{
			ListMyTask:  item.IssuePerm.ListMyTask,
			ListAllTask: item.IssuePerm.ListAllTask,
			ListMyBug:   item.IssuePerm.ListMyBug,
			ListAllBug:  item.IssuePerm.ListAllBug,
		},
		EventPerm: &project_app_api.MinAppEventPerm{
			ListMyEvent:  item.EventPerm.ListMyEvent,
			ListAllEvent: item.EventPerm.ListAllEvent,
		},
		FsPerm: &project_app_api.MinAppFsPerm{
			ReadFile:  item.FsPerm.ReadFile,
			WriteFile: item.FsPerm.WriteFile,
		},
		ExtraPerm: &project_app_api.MinAppExtraPerm{
			CrossOriginIsolated: item.ExtraPerm.CrossOriginIsolated,
			OpenBrowser:         item.ExtraPerm.OpenBrowser,
		},
	}
}

type _MinAppPermDao struct {
	mc *mongo.Collection
}

func newMinAppPermDao(db *mongo.Database) (*_MinAppPermDao, error) {
	mc := db.Collection(db_ns.DB_NS_PROJECT_APP + "min_app_perm")
	return &_MinAppPermDao{mc: mc}, nil
}

func (db *_MinAppPermDao) Set(ctx context.Context, dbItem *MinAppPermDbItem) error {
	_, err := db.mc.UpdateByID(ctx, dbItem.AppId, bson.M{"$set": dbItem}, options.Update().SetUpsert(true))
	return err
}

func (db *_MinAppPermDao) Get(ctx context.Context, appId string) (*MinAppPermDbItem, error) {
	retItem := &MinAppPermDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": appId}).Decode(retItem)
	return retItem, err
}

func (db *_MinAppPermDao) Remove(ctx context.Context, appId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": appId})
	return err
}
