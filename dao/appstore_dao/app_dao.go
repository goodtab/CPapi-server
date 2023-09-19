package appstore_dao

import (
	"context"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"jihulab.com/linksaas/proto-gen-go/appstore_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type BaseAppInfoDbItem struct {
	AppName    string `bson:"appName"`
	AppDesc    string `bson:"appDesc"`
	IconFileId string `bson:"iconFileId"`
	SrcUrl     string `bson:"srcUrl"`
}

type AppNetPermDbItem struct {
	CrossDomainHttp bool `bson:"crossDomainHttp"`
	ProxyRedis      bool `bson:"proxyRedis"`
	ProxyMysql      bool `bson:"proxyMysql"`
	ProxyPostGres   bool `bson:"proxyPostGres"`
	ProxyMongo      bool `bson:"proxyMongo"`
	ProxySsh        bool `bson:"proxySsh"`
	NetUtil         bool `bson:"netUtil"`
}

type AppMemberPermDbItem struct {
	ListMember      bool `bson:"listMember"`
	ListGoalHistory bool `bson:"listGoalHistory"`
}

type AppIssuePermDbItem struct {
	ListMyTask  bool `bson:"listMyTask"`
	ListAllTask bool `bson:"listAllTask"`
	ListMyBug   bool `bson:"listMyBug"`
	ListAllBug  bool `bson:"listAllBug"`
}

type AppEventPermDbItem struct {
	ListMyEvent  bool `bson:"listMyEvent"`
	ListAllEvent bool `bson:"listAllEvent"`
}

type AppFsPermDbItem struct {
	ReadFile  bool `bson:"readFile"`
	WriteFile bool `bson:"writeFile"`
}

type AppExtraPermDbItem struct {
	CrossOriginIsolated bool `bson:"crossOriginIsolated"`
	OpenBrowser         bool `bson:"openBrowser"`
}

type AppPermDbItem struct {
	NetPerm    AppNetPermDbItem    `bson:"netPerm"`
	MemberPerm AppMemberPermDbItem `bson:"memberPerm"`
	IssuePerm  AppIssuePermDbItem  `bson:"issuePerm"`
	EventPerm  AppEventPermDbItem  `bson:"eventPerm"`
	FsPerm     AppFsPermDbItem     `bson:"fsPerm"`
	ExtraPerm  AppExtraPermDbItem  `bson:"extraPerm"`
}

type AppInfoDbItem struct {
	AppId          string            `bson:"_id"`
	BaseInfo       BaseAppInfoDbItem `bson:"baseInfo"`
	MajorCateId    string            `bson:"majorCateId"`
	MinorCateId    string            `bson:"minorCateId"`
	SubMinorCateId string            `bson:"subMinorCateId"`
	AppPerm        AppPermDbItem     `bson:"appPerm"`
	FileId         string            `bson:"fileId"`
	OsWindows      bool              `bson:"osWindows"`
	OsMac          bool              `bson:"osMac"`
	OsLinux        bool              `bson:"osLinux"`
	UserApp        bool              `bson:"userApp"`
	ProjectApp     bool              `bson:"projectApp"`
	CreateTime     int64             `bson:"createTime"`
	UpdateTime     int64             `bson:"updateTime"`
	InstallCount   uint32            `bson:"installCount"`
	AgreeCount     uint32            `bson:"agreeCount"`
	CommentCount   uint32            `bson:"commentCount"`
}

func (item *AppInfoDbItem) ToAppInfo() *appstore_api.AppInfo {
	return &appstore_api.AppInfo{
		AppId: item.AppId,
		BaseInfo: &appstore_api.BaseAppInfo{
			AppName:    item.BaseInfo.AppName,
			AppDesc:    item.BaseInfo.AppDesc,
			IconFileId: item.BaseInfo.IconFileId,
			SrcUrl:     item.BaseInfo.SrcUrl,
		},
		MajorCate: &appstore_api.MajorCate{
			CateId: item.MajorCateId,
		},
		MinorCate: &appstore_api.MinorCate{
			CateId: item.MinorCateId,
		},
		SubMinorCate: &appstore_api.SubMinorCate{
			CateId: item.SubMinorCateId,
		},
		AppPerm: &appstore_api.AppPerm{
			NetPerm: &appstore_api.AppNetPerm{
				CrossDomainHttp: item.AppPerm.NetPerm.CrossDomainHttp,
				ProxyRedis:      item.AppPerm.NetPerm.ProxyRedis,
				ProxyMysql:      item.AppPerm.NetPerm.ProxyMysql,
				ProxyPostGres:   item.AppPerm.NetPerm.ProxyPostGres,
				ProxyMongo:      item.AppPerm.NetPerm.ProxyMongo,
				ProxySsh:        item.AppPerm.NetPerm.ProxySsh,
				NetUtil:         item.AppPerm.NetPerm.NetUtil,
			},
			MemberPerm: &appstore_api.AppMemberPerm{
				ListMember:      item.AppPerm.MemberPerm.ListMember,
				ListGoalHistory: item.AppPerm.MemberPerm.ListGoalHistory,
			},
			IssuePerm: &appstore_api.AppIssuePerm{
				ListMyTask:  item.AppPerm.IssuePerm.ListMyTask,
				ListAllTask: item.AppPerm.IssuePerm.ListAllTask,
				ListMyBug:   item.AppPerm.IssuePerm.ListMyBug,
				ListAllBug:  item.AppPerm.IssuePerm.ListAllBug,
			},
			EventPerm: &appstore_api.AppEventPerm{
				ListMyEvent:  item.AppPerm.EventPerm.ListMyEvent,
				ListAllEvent: item.AppPerm.EventPerm.ListAllEvent,
			},
			FsPerm: &appstore_api.AppFsPerm{
				ReadFile:  item.AppPerm.FsPerm.ReadFile,
				WriteFile: item.AppPerm.FsPerm.WriteFile,
			},
			ExtraPerm: &appstore_api.AppExtraPerm{
				CrossOriginIsolated: item.AppPerm.ExtraPerm.CrossOriginIsolated,
				OpenBrowser:         item.AppPerm.ExtraPerm.OpenBrowser,
			},
		},
		FileId:       item.FileId,
		OsWindows:    item.OsWindows,
		OsMac:        item.OsMac,
		OsLinux:      item.OsLinux,
		UserApp:      item.UserApp,
		ProjectApp:   item.ProjectApp,
		CreateTime:   item.CreateTime,
		UpdateTime:   item.UpdateTime,
		InstallCount: item.InstallCount,
		AgreeCount:   item.AgreeCount,
		CommentCount: item.CommentCount,
	}
}

type _AppDao struct {
	mc *mongo.Collection
}

func newAppDao(db *mongo.Database) (*_AppDao, error) {
	mc := db.Collection(db_ns.DB_NS_APP_STORE + "app")
	_, err := mc.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{{"updateTime", 1}},
	})
	if err != nil {
		return nil, err
	}
	return &_AppDao{mc: mc}, nil
}

func (db *_AppDao) Insert(ctx context.Context, dbItem *AppInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_AppDao) Count(ctx context.Context, listParam *appstore_api.ListAppParam) (uint32, error) {
	query := db.genQueryFromListParam(listParam)
	count, err := db.mc.CountDocuments(ctx, query)
	return uint32(count), err
}

func (db *_AppDao) genQueryFromListParam(listParam *appstore_api.ListAppParam) bson.M {
	query := bson.M{}
	if listParam.FilterByMajorCateId {
		query["majorCateId"] = listParam.MajorCateId
	}
	if listParam.FilterByMinorCateId {
		query["minorCateId"] = listParam.MinorCateId
	}
	if listParam.FilterBySubMinorCateId {
		query["subMinorCateId"] = listParam.SubMinorCateId
	}
	if listParam.FilterByAppScope {
		if listParam.AppScope == appstore_api.APP_SCOPE_APP_SCOPE_USER {
			query["userApp"] = true
		} else if listParam.AppScope == appstore_api.APP_SCOPE_APP_SCOPE_PROJECT {
			query["projectApp"] = true
		}
	}
	if listParam.FilterByOsScope {
		if listParam.OsScope == appstore_api.OS_SCOPE_OS_SCOPE_WINDOWS {
			query["osWindows"] = true
		} else if listParam.OsScope == appstore_api.OS_SCOPE_OS_SCOPE_MAC {
			query["osMac"] = true
		} else if listParam.OsScope == appstore_api.OS_SCOPE_OS_SCOPE_LINUX {
			query["osLinux"] = true
		}
	}
	if listParam.FilterByKeyword {
		query["baseInfo.appName"] = primitive.Regex{
			Pattern: regexp.QuoteMeta(listParam.Keyword),
			Options: "i",
		}
	}
	return query
}

func (db *_AppDao) List(ctx context.Context, listParam *appstore_api.ListAppParam, offset, limit int64, sortKey appstore_api.SORT_KEY) ([]*AppInfoDbItem, error) {
	sortBy := bson.D{{"updateTime", -1}}
	if sortKey == appstore_api.SORT_KEY_SORT_KEY_INSTALL_COUNT {
		sortBy = bson.D{{"installCount", -1}, {"updateTime", -1}}
	} else if sortKey == appstore_api.SORT_KEY_SORT_KEY_AGREE_COUNT {
		sortBy = bson.D{{"agreeCount", -1}, {"updateTime", -1}}
	}
	query := db.genQueryFromListParam(listParam)
	cursor, err := db.mc.Find(ctx, query, options.Find().SetSkip(offset).SetLimit(limit).SetSort(sortBy))
	if err != nil {
		return nil, err
	}
	retList := []*AppInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_AppDao) Get(ctx context.Context, appId string) (*AppInfoDbItem, error) {
	retItem := &AppInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": appId}).Decode(retItem)
	return retItem, err
}

func (db *_AppDao) Exist(ctx context.Context, appId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": appId})
	return count > 0, err
}

func (db *_AppDao) UpdateBaseInfo(ctx context.Context, appId string, dbItem *BaseAppInfoDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId},
		bson.M{"$set": bson.M{"baseInfo": dbItem, "updateTime": time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_AppDao) UpdateAppFile(ctx context.Context, appId, fileId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId},
		bson.M{"$set": bson.M{"fileId": fileId, "updateTime": time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_AppDao) UpdateCate(ctx context.Context, appId, majorCateId, minorCateId, subMinorCateId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId},
		bson.M{"$set": bson.M{"majorCateId": majorCateId, "minorCateId": minorCateId,
			"subMinorCateId": subMinorCateId,
			"updateTime":     time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_AppDao) UpdateAppPerm(ctx context.Context, appId string, dbItem *AppPermDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId},
		bson.M{"$set": bson.M{"appPerm": dbItem, "updateTime": time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_AppDao) UpdateAppOs(ctx context.Context, appId string, osWindows, osMac, osLinux bool) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId},
		bson.M{"$set": bson.M{"osWindows": osWindows, "osMac": osMac, "osLinux": osLinux,
			"updateTime": time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_AppDao) UpdateAppScope(ctx context.Context, appId string, userApp, projectApp bool) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId},
		bson.M{"$set": bson.M{"userApp": userApp, "projectApp": projectApp,
			"updateTime": time.Now().UnixNano() / 1e6}})
	return err
}

func (db *_AppDao) Remove(ctx context.Context, appId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": appId})
	return err
}

func (db *_AppDao) InitAllCount(ctx context.Context) error {
	_, err := db.mc.UpdateMany(ctx, bson.M{"installCount": bson.M{"$exists": false}}, bson.M{"$set": bson.M{
		"installCount": 0,
		"agreeCount":   0,
		"commentCount": 0,
	}})
	return err
}

func (db *_AppDao) IncInstallCount(ctx context.Context, appId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId}, bson.M{"$inc": bson.M{"installCount": 1}})
	return err
}

func (db *_AppDao) IncAgreeCount(ctx context.Context, appId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId}, bson.M{"$inc": bson.M{"agreeCount": 1}})
	return err
}

func (db *_AppDao) DecAgreeCount(ctx context.Context, appId string) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId, "agreeCount": bson.M{"$gt": 0}}, bson.M{"$inc": bson.M{"agreeCount": -1}})
	return err
}

func (db *_AppDao) UpdateCommentCount(ctx context.Context, appId string, count uint32) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": appId}, bson.M{"$set": bson.M{"commentCount": count}})
	return err
}
