package robot_script_api_serv

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/proto-gen-go/events/events_script"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/script_dao"
)

func (apiImpl *RobotScriptApiImpl) addCreateScriptSuiteEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.CreateScriptSuiteRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	scriptSuiteId string,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.CreateScriptSuiteEvent{
		ScriptSuiteId:   scriptSuiteId,
		ScriptSuiteName: req.ScriptSuiteName,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       req.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           projectItem.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addRemoveScriptSuiteEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.RemoveScriptSuiteEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_PROJECT,
			RefId:           projectItem.ProjectId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateScriptSuiteNameEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateScriptSuiteNameRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.UpdateScriptSuiteNameEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		OldName:         keyItem.ScriptSuiteName,
		NewName:         req.Name,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateEnvPermEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateEnvPermRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	infoItem *script_dao.ScriptSuiteInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.UpdateEnvPermEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		OldPerm: &events_script.EnvPermission{
			AllowAll: infoItem.Permission.EnvPerm.AllowAll,
			EnvList:  infoItem.Permission.EnvPerm.EnvList,
		},
		NewPerm: &events_script.EnvPermission{
			AllowAll: req.EnvPerm.AllowAll,
			EnvList:  req.EnvPerm.EnvList,
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateSysPermEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateSysPermRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	infoItem *script_dao.ScriptSuiteInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.UpdateSysPermEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		OldPerm: &events_script.SysPermission{
			AllowHostname:          infoItem.Permission.SysPerm.AllowHostname,
			AllowNetworkInterfaces: infoItem.Permission.SysPerm.AllowNetworkInterfaces,
			AllowLoadavg:           infoItem.Permission.SysPerm.AllowLoadavg,
			AllowGetUid:            infoItem.Permission.SysPerm.AllowGetUid,
			AllowGetGid:            infoItem.Permission.SysPerm.AllowGetGid,
			AllowOsRelease:         infoItem.Permission.SysPerm.AllowOsRelease,
			AllowSystemMemoryInfo:  infoItem.Permission.SysPerm.AllowSystemMemoryInfo,
		},
		NewPerm: &events_script.SysPermission{
			AllowHostname:          req.SysPerm.AllowHostname,
			AllowNetworkInterfaces: req.SysPerm.AllowNetworkInterfaces,
			AllowLoadavg:           req.SysPerm.AllowLoadavg,
			AllowGetUid:            req.SysPerm.AllowGetUid,
			AllowGetGid:            req.SysPerm.AllowGetGid,
			AllowOsRelease:         req.SysPerm.AllowOsRelease,
			AllowSystemMemoryInfo:  req.SysPerm.AllowSystemMemoryInfo,
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateNetPermEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateNetPermRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	infoItem *script_dao.ScriptSuiteInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.UpdateNetPermEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		OldPerm: &events_script.NetPermission{
			AllowAll:      infoItem.Permission.NetPerm.AllowAll,
			AddrList:      infoItem.Permission.NetPerm.AddrList,
			AllowVcUpdate: infoItem.Permission.NetPerm.AllowVcUpdate,
		},
		NewPerm: &events_script.NetPermission{
			AllowAll:      req.NetPerm.AllowAll,
			AddrList:      req.NetPerm.AddrList,
			AllowVcUpdate: req.NetPerm.AllowVcUpdate,
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateReadPermEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateReadPermRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	infoItem *script_dao.ScriptSuiteInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.UpdateReadPermEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		OldPerm: &events_script.ReadPermission{
			AllowAll: infoItem.Permission.ReadPerm.AllowAll,
			PathList: infoItem.Permission.ReadPerm.PathList,
		},
		NewPerm: &events_script.ReadPermission{
			AllowAll: req.ReadPerm.AllowAll,
			PathList: req.ReadPerm.PathList,
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateWritePermEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateWritePermRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	infoItem *script_dao.ScriptSuiteInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.UpdateWritePermEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		OldPerm: &events_script.WritePermission{
			AllowAll: infoItem.Permission.WritePerm.AllowAll,
			PathList: infoItem.Permission.WritePerm.PathList,
		},
		NewPerm: &events_script.WritePermission{
			AllowAll: req.WritePerm.AllowAll,
			PathList: req.WritePerm.PathList,
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateRunPermEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateRunPermRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	infoItem *script_dao.ScriptSuiteInfoDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.UpdateRunPermEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		OldPerm: &events_script.RunPermission{
			AllowAll: infoItem.Permission.RunPerm.AllowAll,
			FileList: infoItem.Permission.RunPerm.FileList,
		},
		NewPerm: &events_script.RunPermission{
			AllowAll: req.RunPerm.AllowAll,
			FileList: req.RunPerm.FileList,
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateScriptEvent(
	sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.UpdateScriptEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateExecUserEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateExecUserRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.UpdateExecUserEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		OldExecUser:     keyItem.ExecUser,
		NewExecUser:     req.ExecUser,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateEnvParamDefEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateEnvParamDefRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	infoItem *script_dao.ScriptSuiteInfoDbItem,
	nowTime int64,
) {
	oldDefList := []*events_script.EnvParamDef{}
	for _, paramDef := range infoItem.ExecParamDef.EnvParamDefList {
		oldDefList = append(oldDefList, &events_script.EnvParamDef{
			EnvName:      paramDef.EnvName,
			Desc:         paramDef.Desc,
			DefaultValue: paramDef.DefaultValue,
		})
	}
	newDefList := []*events_script.EnvParamDef{}
	for _, paramDef := range req.EnvParamDefList {
		newDefList = append(newDefList, &events_script.EnvParamDef{
			EnvName:      paramDef.EnvName,
			Desc:         paramDef.Desc,
			DefaultValue: paramDef.DefaultValue,
		})
	}
	eventData, err := anypb.New(&events_script.UpdateEnvParamDefEvent{
		ScriptSuiteId:      keyItem.ScriptSuiteId,
		ScriptSuiteName:    keyItem.ScriptSuiteName,
		OldEnvParamDefList: oldDefList,
		NewEnvParamDefList: newDefList,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addUpdateArgParamDefEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.UpdateArgParamDefRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	infoItem *script_dao.ScriptSuiteInfoDbItem,
	nowTime int64,
) {
	oldDefList := []*events_script.ArgParamDef{}
	for _, paramDef := range infoItem.ExecParamDef.ArgParamDefList {
		oldDefList = append(oldDefList, &events_script.ArgParamDef{
			Desc:         paramDef.Desc,
			DefaultValue: paramDef.DefaultValue,
		})
	}
	newDefList := []*events_script.ArgParamDef{}
	for _, paramDef := range req.ArgParamDefList {
		newDefList = append(newDefList, &events_script.ArgParamDef{
			Desc:         paramDef.Desc,
			DefaultValue: paramDef.DefaultValue,
		})
	}
	eventData, err := anypb.New(&events_script.UpdateArgParamDefEvent{
		ScriptSuiteId:      keyItem.ScriptSuiteId,
		ScriptSuiteName:    keyItem.ScriptSuiteName,
		OldArgParamDefList: oldDefList,
		NewArgParamDefList: newDefList,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addRecoverScriptEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.RecoverScriptFromHistoryRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	nowTime int64,
) {
	eventData, err := anypb.New(&events_script.RecoverScriptEvent{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		ScriptTime:      req.CreateTime,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}

func (apiImpl *RobotScriptApiImpl) addExecEvent(
	sessionItem *dao.SessionDbItem,
	req *robot_script_api.ExecScriptSuitRequest,
	projectItem *project_dao.ProjectInfoDbItem,
	keyItem *script_dao.ScriptSuiteKeyDbItem,
	infoItem *script_dao.ScriptSuiteInfoDbItem,
	execId string,
	nowTime int64,
) {
	envParamList := []*events_script.EnvParam{}
	for _, envParam := range req.ExecParam.EnvParamList {
		envParamList = append(envParamList, &events_script.EnvParam{
			EnvName:  envParam.EnvName,
			EnvValue: envParam.EnvValue,
		})
	}
	eventData, err := anypb.New(&events_script.ExecEvent{
		ExecId:          execId,
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		ScriptTime:      infoItem.ScriptTime,
		EnvParamList:    envParamList,
		ArgParamList:    req.ExecParam.ArgParamList,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return
	}
	defer dao.EndSession(dbSess)
	dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := api_common.AddEvent(sessCtx, &events_api.Event{
			EventId:         uuid.NewString(),
			UserId:          sessionItem.UserId,
			UserDisplayName: sessionItem.DisplayName,
			ProjectId:       projectItem.ProjectId,
			ProjectName:     projectItem.BasicInfo.ProjectName,
			EventType:       events_api.EVENT_TYPE_EVENT_TYPE_SCRIPT,
			EventTime:       nowTime,
			RefType:         events_api.EVENT_REF_TYPE_EVENT_REF_TYPE_SCRIPT,
			RefId:           keyItem.ScriptSuiteId,
			EventData:       eventData,
		}, false, "", "")
		if err != nil {
			fmt.Println(err)
		}
		return nil, err
	})
}
