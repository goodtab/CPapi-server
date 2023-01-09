package script_dao

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
	"jihulab.com/linksaas/server/api-server/dao/db_ns"
)

type EnvPermissionDbItem struct {
	AllowAll bool     `bson:"allowAll"`
	EnvList  []string `bson:"envList"`
}

type SysPermissionDbItem struct {
	AllowHostname          bool `bson:"allowHostname"`
	AllowNetworkInterfaces bool `bson:"allowNetworkInterfaces"`
	AllowLoadavg           bool `bson:"allowLoadavg"`
	AllowGetUid            bool `bson:"allowGetUid"`
	AllowGetGid            bool `bson:"allowGetGid"`
	AllowOsRelease         bool `bson:"allowOsRelease"`
	AllowSystemMemoryInfo  bool `bson:"allowSystemMemoryInfo"`
}

type NetPermissionDbItem struct {
	AllowAll      bool     `bson:"allowAll"`
	AddrList      []string `bson:"addrList"`
	AllowVcUpdate bool     `bson:"allowVcUpdate"`
}

type ReadPermissionDbItem struct {
	AllowAll bool     `bson:"allowAll"`
	PathList []string `bson:"pathList"`
}

type WritePermissionDbItem struct {
	AllowAll bool     `bson:"allowAll"`
	PathList []string `bson:"pathList"`
}

type RunPermissionDbItem struct {
	AllowAll bool     `bson:"allowAll"`
	FileList []string `bson:"fileList"`
}

type EnvParamDefDbItem struct {
	EnvName      string `bson:"envName"`
	Desc         string `bson:"desc"`
	DefaultValue string `bson:"defaultValue"`
}

type ArgParamDefDbItem struct {
	Desc         string `bson:"desc"`
	DefaultValue string `bson:"defaultValue"`
}

type ExecParamDefDbItem struct {
	EnvParamDefList []EnvParamDefDbItem `bson:"envParamDefList"`
	ArgParamDefList []ArgParamDefDbItem `bson:"argParamDefList"`
}

func (item *ExecParamDefDbItem) ToExecParamDef() *robot_script_api.ExecParamDef {
	envDefList := []*robot_script_api.EnvParamDef{}
	for _, envDefine := range item.EnvParamDefList {
		envDefList = append(envDefList, &robot_script_api.EnvParamDef{
			EnvName:      envDefine.EnvName,
			Desc:         envDefine.Desc,
			DefaultValue: envDefine.DefaultValue,
		})
	}

	argDefList := []*robot_script_api.ArgParamDef{}
	for _, argDefine := range item.ArgParamDefList {
		argDefList = append(argDefList, &robot_script_api.ArgParamDef{
			Desc:         argDefine.Desc,
			DefaultValue: argDefine.DefaultValue,
		})
	}

	return &robot_script_api.ExecParamDef{
		EnvParamDefList: envDefList,
		ArgParamDefList: argDefList,
	}
}

type PermissionDbItem struct {
	EnvPerm   EnvPermissionDbItem   `bson:"envPerm"`
	SysPerm   SysPermissionDbItem   `bson:"sysPerm"`
	NetPerm   NetPermissionDbItem   `bson:"netPerm"`
	ReadPerm  ReadPermissionDbItem  `bson:"readPerm"`
	WritePerm WritePermissionDbItem `bson:"writePerm"`
	RunPerm   RunPermissionDbItem   `bson:"runPerm"`
}

func (item *PermissionDbItem) ToPermission() *robot_script_api.Permission {
	return &robot_script_api.Permission{
		EnvPerm: &robot_script_api.EnvPermission{
			AllowAll: item.EnvPerm.AllowAll,
			EnvList:  item.EnvPerm.EnvList,
		},
		SysPerm: &robot_script_api.SysPermission{
			AllowHostname:          item.SysPerm.AllowHostname,
			AllowNetworkInterfaces: item.SysPerm.AllowNetworkInterfaces,
			AllowLoadavg:           item.SysPerm.AllowLoadavg,
			AllowGetUid:            item.SysPerm.AllowGetUid,
			AllowGetGid:            item.SysPerm.AllowGetGid,
			AllowOsRelease:         item.SysPerm.AllowOsRelease,
			AllowSystemMemoryInfo:  item.SysPerm.AllowSystemMemoryInfo,
		},
		NetPerm: &robot_script_api.NetPermission{
			AllowAll:      item.NetPerm.AllowAll,
			AddrList:      item.NetPerm.AddrList,
			AllowVcUpdate: item.NetPerm.AllowVcUpdate,
		},
		ReadPerm: &robot_script_api.ReadPermission{
			AllowAll: item.ReadPerm.AllowAll,
			PathList: item.ReadPerm.PathList,
		},
		WritePerm: &robot_script_api.WritePermission{
			AllowAll: item.WritePerm.AllowAll,
			PathList: item.WritePerm.PathList,
		},
		RunPerm: &robot_script_api.RunPermission{
			AllowAll: item.RunPerm.AllowAll,
			FileList: item.RunPerm.FileList,
		},
	}
}

type ScriptSuiteInfoDbItem struct {
	ScriptSuiteId string             `bson:"_id"`
	ProjectId     string             `bson:"projectId"`
	Permission    PermissionDbItem   `bson:"permission"`
	ExecParamDef  ExecParamDefDbItem `bson:"execParamDef"`
	ScriptTime    int64              `bson:"scriptTime"`
}

type _ScriptSuiteInfoDao struct {
	mc *mongo.Collection
}

func newScriptSuiteInfoDao(db *mongo.Database) (*_ScriptSuiteInfoDao, error) {
	mc := db.Collection(db_ns.DB_NS_SCRIPT + "suite_info")
	return &_ScriptSuiteInfoDao{mc: mc}, nil
}

func (db *_ScriptSuiteInfoDao) Insert(ctx context.Context, dbItem *ScriptSuiteInfoDbItem) error {
	_, err := db.mc.InsertOne(ctx, dbItem)
	return err
}

func (db *_ScriptSuiteInfoDao) Exist(ctx context.Context, projectId, scriptSuiteId string) (bool, error) {
	count, err := db.mc.CountDocuments(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId})
	return count > 0, err
}

func (db *_ScriptSuiteInfoDao) Get(ctx context.Context, projectId, scriptSuiteId string) (*ScriptSuiteInfoDbItem, error) {
	retItem := &ScriptSuiteInfoDbItem{}
	err := db.mc.FindOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}).Decode(retItem)
	return retItem, err
}

func (db *_ScriptSuiteInfoDao) ListById(ctx context.Context, projectId string, scriptSuiteIdList []string) ([]*ScriptSuiteInfoDbItem, error) {
	cursor, err := db.mc.Find(ctx, bson.M{"_id": bson.M{"$in": scriptSuiteIdList}, "projectId": projectId})
	if err != nil {
		return nil, err
	}
	retList := []*ScriptSuiteInfoDbItem{}
	err = cursor.All(ctx, &retList)
	return retList, err
}

func (db *_ScriptSuiteInfoDao) Remove(ctx context.Context, projectId, scriptSuiteId string) error {
	_, err := db.mc.DeleteOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId})
	return err
}

func (db *_ScriptSuiteInfoDao) UpdateEnvPerm(ctx context.Context, projectId, scriptSuiteId string, dbItem *EnvPermissionDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$set": bson.M{"permission.envPerm": dbItem}})
	return err
}

func (db *_ScriptSuiteInfoDao) UpdateSysPerm(ctx context.Context, projectId, scriptSuiteId string, dbItem *SysPermissionDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$set": bson.M{"permission.sysPerm": dbItem}})
	return err
}

func (db *_ScriptSuiteInfoDao) UpdateNetPerm(ctx context.Context, projectId, scriptSuiteId string, dbItem *NetPermissionDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$set": bson.M{"permission.netPerm": dbItem}})
	return err
}

func (db *_ScriptSuiteInfoDao) UpdateReadPerm(ctx context.Context, projectId, scriptSuiteId string, dbItem *ReadPermissionDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$set": bson.M{"permission.readPerm": dbItem}})
	return err
}

func (db *_ScriptSuiteInfoDao) UpdateWritePerm(ctx context.Context, projectId, scriptSuiteId string, dbItem *WritePermissionDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$set": bson.M{"permission.writePerm": dbItem}})
	return err
}

func (db *_ScriptSuiteInfoDao) UpdateRunPerm(ctx context.Context, projectId, scriptSuiteId string, dbItem *RunPermissionDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$set": bson.M{"permission.runPerm": dbItem}})
	return err
}

func (db *_ScriptSuiteInfoDao) UpdateEnvParamDef(ctx context.Context, projectId, scriptSuiteId string, dbItemList []*EnvParamDefDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$set": bson.M{"execParamDef.envParamDefList": dbItemList}})
	return err
}

func (db *_ScriptSuiteInfoDao) UpdateArgParamDef(ctx context.Context, projectId, scriptSuiteId string, dbItemList []*ArgParamDefDbItem) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$set": bson.M{"execParamDef.argParamDefList": dbItemList}})
	return err
}

func (db *_ScriptSuiteInfoDao) UpdateScriptTime(ctx context.Context, projectId, scriptSuiteId string, scriptTime int64) error {
	_, err := db.mc.UpdateOne(ctx, bson.M{"_id": scriptSuiteId, "projectId": projectId}, bson.M{"$set": bson.M{"scriptTime": scriptTime}})
	return err
}
