package robot_script_api_serv

import (
	"context"
	"fmt"
	"net"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/script_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *RobotScriptApiImpl) CreateScriptSuite(ctx context.Context, req *robot_script_api.CreateScriptSuiteRequest) (*robot_script_api.CreateScriptSuiteResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.CreateScriptSuiteResponse{
			Code:   robot_script_api.CreateScriptSuiteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.CreateScriptSuiteResponse{
			Code:   robot_script_api.CreateScriptSuiteResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.CreateScriptSuiteResponse{
			Code:   robot_script_api.CreateScriptSuiteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.CreateScriptSuiteResponse{
			Code:   robot_script_api.CreateScriptSuiteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.CreateScriptSuiteResponse{
			Code:   robot_script_api.CreateScriptSuiteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//do some check
	for _, addr := range req.Permission.NetPerm.AddrList {
		_, err = net.ResolveTCPAddr("tcp", addr)
		if err != nil {
			return &robot_script_api.CreateScriptSuiteResponse{
				Code:   robot_script_api.CreateScriptSuiteResponse_CODE_WRONG_NET_ADDR,
				ErrMsg: fmt.Sprintf("%s 不是合法的地址", addr),
			}, nil
		}
	}
	for _, p := range req.Permission.ReadPerm.PathList {
		if !path.IsAbs(p) {
			return &robot_script_api.CreateScriptSuiteResponse{
				Code:   robot_script_api.CreateScriptSuiteResponse_CODE_NOT_ABS_PATH,
				ErrMsg: fmt.Sprintf("%s 不是绝对路径", p),
			}, nil
		}
	}
	for _, p := range req.Permission.WritePerm.PathList {
		if !path.IsAbs(p) {
			return &robot_script_api.CreateScriptSuiteResponse{
				Code:   robot_script_api.CreateScriptSuiteResponse_CODE_NOT_ABS_PATH,
				ErrMsg: fmt.Sprintf("%s 不是绝对路径", p),
			}, nil
		}
	}
	if strings.Trim(req.ScriptContent, " \r\t\n") == "" {
		return &robot_script_api.CreateScriptSuiteResponse{
			Code:   robot_script_api.CreateScriptSuiteResponse_CODE_EMPTY_SCRIPT,
			ErrMsg: "脚本内容为空",
		}, nil
	}

	for _, paramDef := range req.ExecParamDef.EnvParamDefList {
		if strings.Trim(paramDef.EnvName, " \r\n\t") == "" || strings.Trim(paramDef.DefaultValue, " \r\n\t") == "" {
			return &robot_script_api.CreateScriptSuiteResponse{
				Code:   robot_script_api.CreateScriptSuiteResponse_CODE_WRONG_ENV_DEFINE,
				ErrMsg: "环境名称和默认值不能为空",
			}, nil
		}
	}
	for _, paramDef := range req.ExecParamDef.ArgParamDefList {
		if strings.Trim(paramDef.DefaultValue, " \r\n\t") == "" {
			return &robot_script_api.CreateScriptSuiteResponse{
				Code:   robot_script_api.CreateScriptSuiteResponse_CODE_WRONG_ARG_DEFINE,
				ErrMsg: "参数默认值不能为空",
			}, nil
		}
	}

	scriptSuiteId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteKeyDao.Insert(sessCtx, &script_dao.ScriptSuiteKeyDbItem{
			ScriptSuiteId:   scriptSuiteId,
			ProjectId:       req.ProjectId,
			ScriptSuiteName: req.ScriptSuiteName,
			ExecUser:        req.ExecUser,
			CreateUserId:    sessionItem.UserId,
			CreateTime:      nowTime,
			UpdateUserId:    sessionItem.UserId,
			UpdateTime:      nowTime,
			ExecCount:       0,
		})
		if err != nil {
			return nil, err
		}
		envParamDefList := []script_dao.EnvParamDefDbItem{}
		for _, param := range req.ExecParamDef.EnvParamDefList {
			envParamDefList = append(envParamDefList, script_dao.EnvParamDefDbItem{
				EnvName:      param.EnvName,
				Desc:         param.Desc,
				DefaultValue: param.DefaultValue,
			})
		}
		argParamDefList := []script_dao.ArgParamDefDbItem{}
		for _, param := range req.ExecParamDef.ArgParamDefList {
			argParamDefList = append(argParamDefList, script_dao.ArgParamDefDbItem{
				Desc:         param.Desc,
				DefaultValue: param.DefaultValue,
			})
		}
		err = script_dao.ScriptSuiteInfoDao.Insert(sessCtx, &script_dao.ScriptSuiteInfoDbItem{
			ScriptSuiteId: scriptSuiteId,
			ProjectId:     req.ProjectId,
			Permission: script_dao.PermissionDbItem{
				EnvPerm: script_dao.EnvPermissionDbItem{
					AllowAll: req.Permission.EnvPerm.AllowAll,
					EnvList:  req.Permission.EnvPerm.EnvList,
				},
				SysPerm: script_dao.SysPermissionDbItem{
					AllowHostname:          req.Permission.SysPerm.AllowHostname,
					AllowNetworkInterfaces: req.Permission.SysPerm.AllowNetworkInterfaces,
					AllowLoadavg:           req.Permission.SysPerm.AllowLoadavg,
					AllowGetUid:            req.Permission.SysPerm.AllowGetUid,
					AllowGetGid:            req.Permission.SysPerm.AllowGetGid,
					AllowOsRelease:         req.Permission.SysPerm.AllowOsRelease,
					AllowSystemMemoryInfo:  req.Permission.SysPerm.AllowSystemMemoryInfo,
				},
				NetPerm: script_dao.NetPermissionDbItem{
					AllowAll:      req.Permission.NetPerm.AllowAll,
					AddrList:      req.Permission.NetPerm.AddrList,
					AllowVcUpdate: req.Permission.NetPerm.AllowVcUpdate,
				},
				ReadPerm: script_dao.ReadPermissionDbItem{
					AllowAll: req.Permission.ReadPerm.AllowAll,
					PathList: req.Permission.ReadPerm.PathList,
				},
				WritePerm: script_dao.WritePermissionDbItem{
					AllowAll: req.Permission.WritePerm.AllowAll,
					PathList: req.Permission.WritePerm.PathList,
				},
				RunPerm: script_dao.RunPermissionDbItem{
					AllowAll: req.Permission.RunPerm.AllowAll,
					FileList: req.Permission.RunPerm.FileList,
				},
			},
			ExecParamDef: script_dao.ExecParamDefDbItem{
				EnvParamDefList: envParamDefList,
				ArgParamDefList: argParamDefList,
			},
			ScriptTime: nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptContentDao.Insert(sessCtx, &script_dao.ScriptContentDbItem{
			ScriptSuiteId: scriptSuiteId,
			CreateTime:    nowTime,
			CreateUserId:  sessionItem.UserId,
			Content:       req.ScriptContent,
		})
		if err != nil {
			return nil, err
		}
		return &robot_script_api.CreateScriptSuiteResponse{
			Code:          robot_script_api.CreateScriptSuiteResponse_CODE_OK,
			ScriptSuiteId: scriptSuiteId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateScriptSuiteEvent(sessionItem, req, projectItem, scriptSuiteId, nowTime)
	return ret.(*robot_script_api.CreateScriptSuiteResponse), nil
}

func (apiImpl *RobotScriptApiImpl) ListScriptSuiteKey(ctx context.Context, req *robot_script_api.ListScriptSuiteKeyRequest) (*robot_script_api.ListScriptSuiteKeyResponse, error) {
	emptyList := []*robot_script_api.ScriptSuiteKey{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.ListScriptSuiteKeyResponse{
			Code:               robot_script_api.ListScriptSuiteKeyResponse_CODE_WRONG_SESSION,
			ErrMsg:             "会话不存在",
			ScriptSuiteKeyList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.ListScriptSuiteKeyResponse{
			Code:               robot_script_api.ListScriptSuiteKeyResponse_CODE_NO_PROJECT,
			ErrMsg:             "项目不存在",
			ScriptSuiteKeyList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.ListScriptSuiteKeyResponse{
			Code:               robot_script_api.ListScriptSuiteKeyResponse_CODE_NO_PERMISSION,
			ErrMsg:             "没有权限",
			ScriptSuiteKeyList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := script_dao.ScriptSuiteKeyDao.Count(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	keyItemList, err := script_dao.ScriptSuiteKeyDao.List(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, keyItem := range keyItemList {
		memberUserIdList = append(memberUserIdList, keyItem.CreateUserId)
		if keyItem.UpdateUserId != keyItem.CreateUserId {
			memberUserIdList = append(memberUserIdList, keyItem.UpdateUserId)
		}
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//生成结果
	keyList := []*robot_script_api.ScriptSuiteKey{}
	for _, keyItem := range keyItemList {
		key := keyItem.ToScriptSuiteKey()
		createMember, ok := memberInfoMap[keyItem.CreateUserId]
		if ok {
			key.CreateDisplayName = createMember.DisplayName
			key.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[keyItem.UpdateUserId]
		if ok {
			key.UpdateDisplayName = updateMember.DisplayName
			key.UpdateLogoUri = updateMember.LogoUri
		}
		keyList = append(keyList, key)
	}
	return &robot_script_api.ListScriptSuiteKeyResponse{
		Code:               robot_script_api.ListScriptSuiteKeyResponse_CODE_OK,
		TotalCount:         count,
		ScriptSuiteKeyList: keyList,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) GetScriptSuite(ctx context.Context, req *robot_script_api.GetScriptSuiteRequest) (*robot_script_api.GetScriptSuiteResponse, error) {
	emptyInfo := &robot_script_api.ScriptSuiteInfo{
		Permission: &robot_script_api.Permission{
			EnvPerm: &robot_script_api.EnvPermission{
				EnvList: []string{},
			},
			SysPerm: &robot_script_api.SysPermission{},
			NetPerm: &robot_script_api.NetPermission{
				AddrList: []string{},
			},
			ReadPerm: &robot_script_api.ReadPermission{
				PathList: []string{},
			},
			WritePerm: &robot_script_api.WritePermission{
				PathList: []string{},
			},
			RunPerm: &robot_script_api.RunPermission{
				FileList: []string{},
			},
		},
		ExecParamDef: &robot_script_api.ExecParamDef{
			EnvParamDefList: []*robot_script_api.EnvParamDef{},
			ArgParamDefList: []*robot_script_api.ArgParamDef{},
		},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.GetScriptSuiteResponse{
			Code:            robot_script_api.GetScriptSuiteResponse_CODE_WRONG_SESSION,
			ErrMsg:          "会话不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.GetScriptSuiteResponse{
			Code:            robot_script_api.GetScriptSuiteResponse_CODE_NO_PROJECT,
			ErrMsg:          "项目不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.GetScriptSuiteResponse{
			Code:            robot_script_api.GetScriptSuiteResponse_CODE_NO_PERMISSION,
			ErrMsg:          "没有权限",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.GetScriptSuiteResponse{
			Code:            robot_script_api.GetScriptSuiteResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:          "脚本套件不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.GetScriptSuiteResponse{
			Code:            robot_script_api.GetScriptSuiteResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:          "脚本套件不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	scriptTime := infoItem.ScriptTime
	if req.UseHistoryScript {
		scriptTime = req.ScriptTime
	}
	contentItem, err := script_dao.ScriptContentDao.Get(ctx, req.ScriptSuiteId, scriptTime)
	if err != nil {
		return &robot_script_api.GetScriptSuiteResponse{
			Code:            robot_script_api.GetScriptSuiteResponse_CODE_NO_SCRIPT,
			ErrMsg:          "脚本不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	//获取成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{
		keyItem.CreateUserId,
		keyItem.UpdateUserId,
		contentItem.CreateUserId,
	})
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//组装结果
	retInfo := &robot_script_api.ScriptSuiteInfo{
		ScriptSuiteId:   keyItem.ScriptSuiteId,
		ScriptSuiteName: keyItem.ScriptSuiteName,
		ExecUser:        keyItem.ExecUser,
		Permission:      infoItem.Permission.ToPermission(),
		ExecParamDef:    infoItem.ExecParamDef.ToExecParamDef(),
		ScriptContent:   contentItem.Content,
		ScriptTime:      contentItem.CreateTime,
		ScriptUserId:    contentItem.CreateUserId,
		ExecCount:       keyItem.ExecCount,
		CreateUserId:    keyItem.CreateUserId,
		CreateTime:      keyItem.CreateTime,
		UpdateUserId:    keyItem.UpdateUserId,
		UpdateTime:      keyItem.UpdateTime,
	}
	{
		createMember, ok := memberInfoMap[keyItem.CreateUserId]
		if ok {
			retInfo.CreateDisplayName = createMember.DisplayName
			retInfo.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[keyItem.UpdateUserId]
		if ok {
			retInfo.UpdateDisplayName = updateMember.DisplayName
			retInfo.UpdateLogoUri = updateMember.LogoUri
		}
	}
	{
		memberInfo, ok := memberInfoMap[contentItem.CreateUserId]
		if ok {
			retInfo.ScriptDisplayName = memberInfo.DisplayName
			retInfo.ScriptLogoUri = memberInfo.LogoUri
		}
	}
	return &robot_script_api.GetScriptSuiteResponse{
		Code:            robot_script_api.GetScriptSuiteResponse_CODE_OK,
		ScriptSuiteInfo: retInfo,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) RemoveScriptSuite(ctx context.Context, req *robot_script_api.RemoveScriptSuiteRequest) (*robot_script_api.RemoveScriptSuiteResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.RemoveScriptSuiteResponse{
			Code:   robot_script_api.RemoveScriptSuiteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.RemoveScriptSuiteResponse{
			Code:   robot_script_api.RemoveScriptSuiteResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.RemoveScriptSuiteResponse{
			Code:   robot_script_api.RemoveScriptSuiteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.RemoveScriptSuiteResponse{
			Code:   robot_script_api.RemoveScriptSuiteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.RemoveScriptSuiteResponse{
			Code:   robot_script_api.RemoveScriptSuiteResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.RemoveScriptSuiteResponse{
			Code:   robot_script_api.RemoveScriptSuiteResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteKeyDao.Remove(sessCtx, req.ProjectId, req.ScriptSuiteId)
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteInfoDao.Remove(sessCtx, req.ProjectId, req.ScriptSuiteId)
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptContentDao.RemoveByScriptSuite(sessCtx, req.ScriptSuiteId)
		if err != nil {
			return nil, err
		}
		//删除exec data
		execIdList, err := script_dao.ExecInfoDao.DistinctExecId(sessCtx, req.ProjectId, req.ScriptSuiteId)
		if err != nil {
			return nil, err
		}
		err = script_dao.ExecDataDao.RemoveByExecId(sessCtx, execIdList)
		if err != nil {
			return nil, err
		}
		//删除exec
		err = script_dao.ExecInfoDao.RemoveByScriptSuite(sessCtx, req.ProjectId, req.ScriptSuiteId)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.RemoveScriptSuiteResponse{
			Code: robot_script_api.RemoveScriptSuiteResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveScriptSuiteEvent(sessionItem, projectItem, keyItem, nowTime)
	return ret.(*robot_script_api.RemoveScriptSuiteResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateScriptSuiteName(ctx context.Context, req *robot_script_api.UpdateScriptSuiteNameRequest) (*robot_script_api.UpdateScriptSuiteNameResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateScriptSuiteNameResponse{
			Code:   robot_script_api.UpdateScriptSuiteNameResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateScriptSuiteNameResponse{
			Code:   robot_script_api.UpdateScriptSuiteNameResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateScriptSuiteNameResponse{
			Code:   robot_script_api.UpdateScriptSuiteNameResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateScriptSuiteNameResponse{
			Code:   robot_script_api.UpdateScriptSuiteNameResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateScriptSuiteNameResponse{
			Code:   robot_script_api.UpdateScriptSuiteNameResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateScriptSuiteNameResponse{
			Code:   robot_script_api.UpdateScriptSuiteNameResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteKeyDao.UpdateScriptSuiteName(sessCtx, req.ProjectId, req.ScriptSuiteId, req.Name)
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateScriptSuiteNameResponse{
			Code: robot_script_api.UpdateScriptSuiteNameResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateScriptSuiteNameEvent(sessionItem, req, projectItem, keyItem, nowTime)
	return ret.(*robot_script_api.UpdateScriptSuiteNameResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateEnvPerm(ctx context.Context, req *robot_script_api.UpdateEnvPermRequest) (*robot_script_api.UpdateEnvPermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateEnvPermResponse{
			Code:   robot_script_api.UpdateEnvPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateEnvPermResponse{
			Code:   robot_script_api.UpdateEnvPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateEnvPermResponse{
			Code:   robot_script_api.UpdateEnvPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateEnvPermResponse{
			Code:   robot_script_api.UpdateEnvPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateEnvPermResponse{
			Code:   robot_script_api.UpdateEnvPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateEnvPermResponse{
			Code:   robot_script_api.UpdateEnvPermResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteInfoDao.UpdateEnvPerm(sessCtx, req.ProjectId, req.ScriptSuiteId, &script_dao.EnvPermissionDbItem{
			AllowAll: req.EnvPerm.AllowAll,
			EnvList:  req.EnvPerm.EnvList,
		})
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateEnvPermResponse{
			Code: robot_script_api.UpdateEnvPermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateEnvPermEvent(sessionItem, req, projectItem, keyItem, infoItem, nowTime)
	return ret.(*robot_script_api.UpdateEnvPermResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateSysPerm(ctx context.Context, req *robot_script_api.UpdateSysPermRequest) (*robot_script_api.UpdateSysPermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateSysPermResponse{
			Code:   robot_script_api.UpdateSysPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateSysPermResponse{
			Code:   robot_script_api.UpdateSysPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateSysPermResponse{
			Code:   robot_script_api.UpdateSysPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateSysPermResponse{
			Code:   robot_script_api.UpdateSysPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateSysPermResponse{
			Code:   robot_script_api.UpdateSysPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateSysPermResponse{
			Code:   robot_script_api.UpdateSysPermResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteInfoDao.UpdateSysPerm(sessCtx, req.ProjectId, req.ScriptSuiteId, &script_dao.SysPermissionDbItem{
			AllowHostname:          req.SysPerm.AllowHostname,
			AllowNetworkInterfaces: req.SysPerm.AllowNetworkInterfaces,
			AllowLoadavg:           req.SysPerm.AllowLoadavg,
			AllowGetUid:            req.SysPerm.AllowGetUid,
			AllowGetGid:            req.SysPerm.AllowGetGid,
			AllowOsRelease:         req.SysPerm.AllowOsRelease,
			AllowSystemMemoryInfo:  req.SysPerm.AllowSystemMemoryInfo,
		})
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateSysPermResponse{
			Code: robot_script_api.UpdateSysPermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateSysPermEvent(sessionItem, req, projectItem, keyItem, infoItem, nowTime)
	return ret.(*robot_script_api.UpdateSysPermResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateNetPerm(ctx context.Context, req *robot_script_api.UpdateNetPermRequest) (*robot_script_api.UpdateNetPermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateNetPermResponse{
			Code:   robot_script_api.UpdateNetPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateNetPermResponse{
			Code:   robot_script_api.UpdateNetPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateNetPermResponse{
			Code:   robot_script_api.UpdateNetPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateNetPermResponse{
			Code:   robot_script_api.UpdateNetPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateNetPermResponse{
			Code:   robot_script_api.UpdateNetPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateNetPermResponse{
			Code:   robot_script_api.UpdateNetPermResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	//检查地址是否合法
	for _, addr := range req.NetPerm.AddrList {
		_, err = net.ResolveTCPAddr("tcp", addr)
		if err != nil {
			return &robot_script_api.UpdateNetPermResponse{
				Code:   robot_script_api.UpdateNetPermResponse_CODE_WRONG_NET_ADDR,
				ErrMsg: fmt.Sprintf("%s 不是合法的地址", addr),
			}, nil
		}
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteInfoDao.UpdateNetPerm(sessCtx, req.ProjectId, req.ScriptSuiteId, &script_dao.NetPermissionDbItem{
			AllowAll:      req.NetPerm.AllowAll,
			AddrList:      req.NetPerm.AddrList,
			AllowVcUpdate: req.NetPerm.AllowVcUpdate,
		})
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateNetPermResponse{
			Code: robot_script_api.UpdateNetPermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateNetPermEvent(sessionItem, req, projectItem, keyItem, infoItem, nowTime)
	return ret.(*robot_script_api.UpdateNetPermResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateReadPerm(ctx context.Context, req *robot_script_api.UpdateReadPermRequest) (*robot_script_api.UpdateReadPermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateReadPermResponse{
			Code:   robot_script_api.UpdateReadPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateReadPermResponse{
			Code:   robot_script_api.UpdateReadPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateReadPermResponse{
			Code:   robot_script_api.UpdateReadPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateReadPermResponse{
			Code:   robot_script_api.UpdateReadPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateReadPermResponse{
			Code:   robot_script_api.UpdateReadPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateReadPermResponse{
			Code:   robot_script_api.UpdateReadPermResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	//检查路径是否是绝对路径
	for _, p := range req.ReadPerm.PathList {
		if !path.IsAbs(p) {
			return &robot_script_api.UpdateReadPermResponse{
				Code:   robot_script_api.UpdateReadPermResponse_CODE_NOT_ABS_PATH,
				ErrMsg: fmt.Sprintf("%s 不是绝对路径", p),
			}, nil
		}
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteInfoDao.UpdateReadPerm(sessCtx, req.ProjectId, req.ScriptSuiteId, &script_dao.ReadPermissionDbItem{
			AllowAll: req.ReadPerm.AllowAll,
			PathList: req.ReadPerm.PathList,
		})
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateReadPermResponse{
			Code: robot_script_api.UpdateReadPermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateReadPermEvent(sessionItem, req, projectItem, keyItem, infoItem, nowTime)
	return ret.(*robot_script_api.UpdateReadPermResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateWritePerm(ctx context.Context, req *robot_script_api.UpdateWritePermRequest) (*robot_script_api.UpdateWritePermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateWritePermResponse{
			Code:   robot_script_api.UpdateWritePermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateWritePermResponse{
			Code:   robot_script_api.UpdateWritePermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateWritePermResponse{
			Code:   robot_script_api.UpdateWritePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateWritePermResponse{
			Code:   robot_script_api.UpdateWritePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateWritePermResponse{
			Code:   robot_script_api.UpdateWritePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateWritePermResponse{
			Code:   robot_script_api.UpdateWritePermResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	//检查路径是否是绝对路径
	for _, p := range req.WritePerm.PathList {
		if !path.IsAbs(p) {
			return &robot_script_api.UpdateWritePermResponse{
				Code:   robot_script_api.UpdateWritePermResponse_CODE_NOT_ABS_PATH,
				ErrMsg: fmt.Sprintf("%s 不是绝对路径", p),
			}, nil
		}
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteInfoDao.UpdateWritePerm(sessCtx, req.ProjectId, req.ScriptSuiteId, &script_dao.WritePermissionDbItem{
			AllowAll: req.WritePerm.AllowAll,
			PathList: req.WritePerm.PathList,
		})
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateWritePermResponse{
			Code: robot_script_api.UpdateWritePermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateWritePermEvent(sessionItem, req, projectItem, keyItem, infoItem, nowTime)
	return ret.(*robot_script_api.UpdateWritePermResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateRunPerm(ctx context.Context, req *robot_script_api.UpdateRunPermRequest) (*robot_script_api.UpdateRunPermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateRunPermResponse{
			Code:   robot_script_api.UpdateRunPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateRunPermResponse{
			Code:   robot_script_api.UpdateRunPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateRunPermResponse{
			Code:   robot_script_api.UpdateRunPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateRunPermResponse{
			Code:   robot_script_api.UpdateRunPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateRunPermResponse{
			Code:   robot_script_api.UpdateRunPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateRunPermResponse{
			Code:   robot_script_api.UpdateRunPermResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteInfoDao.UpdateRunPerm(sessCtx, req.ProjectId, req.ScriptSuiteId, &script_dao.RunPermissionDbItem{
			AllowAll: req.RunPerm.AllowAll,
			FileList: req.RunPerm.FileList,
		})
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateRunPermResponse{
			Code: robot_script_api.UpdateRunPermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateRunPermEvent(sessionItem, req, projectItem, keyItem, infoItem, nowTime)
	return ret.(*robot_script_api.UpdateRunPermResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateScript(ctx context.Context, req *robot_script_api.UpdateScriptRequest) (*robot_script_api.UpdateScriptResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateScriptResponse{
			Code:   robot_script_api.UpdateScriptResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateScriptResponse{
			Code:   robot_script_api.UpdateScriptResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateScriptResponse{
			Code:   robot_script_api.UpdateScriptResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateScriptResponse{
			Code:   robot_script_api.UpdateScriptResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateScriptResponse{
			Code:   robot_script_api.UpdateScriptResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateScriptResponse{
			Code:   robot_script_api.UpdateScriptResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	if strings.Trim(req.ScriptContent, " \r\n\t") == "" {
		return &robot_script_api.UpdateScriptResponse{
			Code:   robot_script_api.UpdateScriptResponse_CODE_EMPTY_SCRIPT,
			ErrMsg: "脚本内容为空",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptContentDao.Insert(sessCtx, &script_dao.ScriptContentDbItem{
			ScriptSuiteId: req.ScriptSuiteId,
			CreateTime:    nowTime,
			CreateUserId:  sessionItem.UserId,
			Content:       req.ScriptContent,
		})
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteInfoDao.UpdateScriptTime(sessCtx, req.ProjectId, req.ScriptSuiteId, nowTime)
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateScriptResponse{
			Code: robot_script_api.UpdateScriptResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateScriptEvent(sessionItem, projectItem, keyItem, nowTime)
	return ret.(*robot_script_api.UpdateScriptResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateExecUser(ctx context.Context, req *robot_script_api.UpdateExecUserRequest) (*robot_script_api.UpdateExecUserResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateExecUserResponse{
			Code:   robot_script_api.UpdateExecUserResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateExecUserResponse{
			Code:   robot_script_api.UpdateExecUserResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateExecUserResponse{
			Code:   robot_script_api.UpdateExecUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateExecUserResponse{
			Code:   robot_script_api.UpdateExecUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateExecUserResponse{
			Code:   robot_script_api.UpdateExecUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateExecUserResponse{
			Code:   robot_script_api.UpdateExecUserResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptSuiteKeyDao.UpdateExecUser(sessCtx, req.ProjectId, req.ScriptSuiteId, req.ExecUser)
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateExecUserResponse{
			Code: robot_script_api.UpdateExecUserResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateExecUserEvent(sessionItem, req, projectItem, keyItem, nowTime)
	return ret.(*robot_script_api.UpdateExecUserResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateEnvParamDef(ctx context.Context, req *robot_script_api.UpdateEnvParamDefRequest) (*robot_script_api.UpdateEnvParamDefResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateEnvParamDefResponse{
			Code:   robot_script_api.UpdateEnvParamDefResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateEnvParamDefResponse{
			Code:   robot_script_api.UpdateEnvParamDefResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateEnvParamDefResponse{
			Code:   robot_script_api.UpdateEnvParamDefResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateEnvParamDefResponse{
			Code:   robot_script_api.UpdateEnvParamDefResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateEnvParamDefResponse{
			Code:   robot_script_api.UpdateEnvParamDefResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateEnvParamDefResponse{
			Code:   robot_script_api.UpdateEnvParamDefResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	//检查env参数
	for _, paramDef := range req.EnvParamDefList {
		if strings.Trim(paramDef.EnvName, " \r\n\t") == "" || strings.Trim(paramDef.DefaultValue, " \r\n\t") == "" {
			return &robot_script_api.UpdateEnvParamDefResponse{
				Code:   robot_script_api.UpdateEnvParamDefResponse_CODE_WRONG_ENV_DEFINE,
				ErrMsg: "环境名称和默认值不能为空",
			}, nil
		}
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		dbItemList := []*script_dao.EnvParamDefDbItem{}
		for _, paramDef := range req.EnvParamDefList {
			dbItemList = append(dbItemList, &script_dao.EnvParamDefDbItem{
				EnvName:      paramDef.EnvName,
				Desc:         paramDef.Desc,
				DefaultValue: paramDef.DefaultValue,
			})
		}
		err = script_dao.ScriptSuiteInfoDao.UpdateEnvParamDef(sessCtx, req.ProjectId, req.ScriptSuiteId, dbItemList)
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateEnvParamDefResponse{
			Code: robot_script_api.UpdateEnvParamDefResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateEnvParamDefEvent(sessionItem, req, projectItem, keyItem, infoItem, nowTime)
	return ret.(*robot_script_api.UpdateEnvParamDefResponse), nil
}

func (apiImpl *RobotScriptApiImpl) UpdateArgParamDef(ctx context.Context, req *robot_script_api.UpdateArgParamDefRequest) (*robot_script_api.UpdateArgParamDefResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.UpdateArgParamDefResponse{
			Code:   robot_script_api.UpdateArgParamDefResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.UpdateArgParamDefResponse{
			Code:   robot_script_api.UpdateArgParamDefResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.UpdateArgParamDefResponse{
			Code:   robot_script_api.UpdateArgParamDefResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.UpdateArgParamDefResponse{
			Code:   robot_script_api.UpdateArgParamDefResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.UpdateArgParamDefResponse{
			Code:   robot_script_api.UpdateArgParamDefResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.UpdateArgParamDefResponse{
			Code:   robot_script_api.UpdateArgParamDefResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	//检查arg参数
	for _, paramDef := range req.ArgParamDefList {
		if strings.Trim(paramDef.DefaultValue, " \r\n\t") == "" {
			return &robot_script_api.UpdateArgParamDefResponse{
				Code:   robot_script_api.UpdateArgParamDefResponse_CODE_WRONG_ARG_DEFINE,
				ErrMsg: "参数默认值不能为空",
			}, nil
		}
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		dbItemList := []*script_dao.ArgParamDefDbItem{}
		for _, paramDef := range req.ArgParamDefList {
			dbItemList = append(dbItemList, &script_dao.ArgParamDefDbItem{
				Desc:         paramDef.Desc,
				DefaultValue: paramDef.DefaultValue,
			})
		}
		err = script_dao.ScriptSuiteInfoDao.UpdateArgParamDef(sessCtx, req.ProjectId, req.ScriptSuiteId, dbItemList)
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.UpdateArgParamDefResponse{
			Code: robot_script_api.UpdateArgParamDefResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateArgParamDefEvent(sessionItem, req, projectItem, keyItem, infoItem, nowTime)
	return ret.(*robot_script_api.UpdateArgParamDefResponse), nil
}

func (apiImpl *RobotScriptApiImpl) ListScriptHistoryKey(ctx context.Context, req *robot_script_api.ListScriptHistoryKeyRequest) (*robot_script_api.ListScriptHistoryKeyResponse, error) {
	emptyList := []*robot_script_api.ScriptHistoryKey{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.ListScriptHistoryKeyResponse{
			Code:           robot_script_api.ListScriptHistoryKeyResponse_CODE_WRONG_SESSION,
			ErrMsg:         "会话不存在",
			HistoryKeyList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.ListScriptHistoryKeyResponse{
			Code:           robot_script_api.ListScriptHistoryKeyResponse_CODE_NO_PROJECT,
			ErrMsg:         "项目不存在",
			HistoryKeyList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.ListScriptHistoryKeyResponse{
			Code:           robot_script_api.ListScriptHistoryKeyResponse_CODE_NO_PERMISSION,
			ErrMsg:         "没有权限",
			HistoryKeyList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查脚本套件是否存在
	exist, err := script_dao.ScriptSuiteKeyDao.Exist(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.ListScriptHistoryKeyResponse{
			Code:           robot_script_api.ListScriptHistoryKeyResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:         "脚本套件不存在",
			HistoryKeyList: emptyList,
		}, nil
	}

	count, err := script_dao.ScriptContentDao.CountByScriptSuite(ctx, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	keyItemList, err := script_dao.ScriptContentDao.ListByScriptSuite(ctx, req.ScriptSuiteId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, keyItem := range keyItemList {
		memberUserIdList = append(memberUserIdList, keyItem.CreateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//组装结果
	keyList := []*robot_script_api.ScriptHistoryKey{}
	for _, keyItem := range keyItemList {
		key := &robot_script_api.ScriptHistoryKey{
			ScriptSuiteId: keyItem.ScriptSuiteId,
			CreateUserId:  keyItem.CreateUserId,
			CreateTime:    keyItem.CreateTime,
		}
		memberInfo, ok := memberInfoMap[keyItem.CreateUserId]
		if ok {
			key.CreateDisplayName = memberInfo.DisplayName
			key.CreateLogoUri = memberInfo.LogoUri
		}
		keyList = append(keyList, key)
	}
	return &robot_script_api.ListScriptHistoryKeyResponse{
		Code:           robot_script_api.ListScriptHistoryKeyResponse_CODE_OK,
		TotalCount:     count,
		HistoryKeyList: keyList,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) GetScriptFromHistory(ctx context.Context, req *robot_script_api.GetScriptFromHistoryRequest) (*robot_script_api.GetScriptFromHistoryResponse, error) {
	emptyKey := &robot_script_api.ScriptHistoryKey{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.GetScriptFromHistoryResponse{
			Code:       robot_script_api.GetScriptFromHistoryResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			HistoryKey: emptyKey,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.GetScriptFromHistoryResponse{
			Code:       robot_script_api.GetScriptFromHistoryResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			HistoryKey: emptyKey,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.GetScriptFromHistoryResponse{
			Code:       robot_script_api.GetScriptFromHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			HistoryKey: emptyKey,
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查脚本套件是否存在
	exist, err := script_dao.ScriptSuiteKeyDao.Exist(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.GetScriptFromHistoryResponse{
			Code:       robot_script_api.GetScriptFromHistoryResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:     "脚本套件不存在",
			HistoryKey: emptyKey,
		}, nil
	}
	contentItem, err := script_dao.ScriptContentDao.Get(ctx, req.ScriptSuiteId, req.CreateTime)
	if err != nil {
		return &robot_script_api.GetScriptFromHistoryResponse{
			Code:       robot_script_api.GetScriptFromHistoryResponse_CODE_NO_SCRIPT_HISTORY,
			ErrMsg:     "脚本历史记录不存在",
			HistoryKey: emptyKey,
		}, nil
	}

	userItem, err := user_dao.UserInfoDao.Get(ctx, contentItem.CreateUserId)
	if err != nil {
		return nil, err
	}
	return &robot_script_api.GetScriptFromHistoryResponse{
		Code: robot_script_api.GetScriptFromHistoryResponse_CODE_OK,
		HistoryKey: &robot_script_api.ScriptHistoryKey{
			ScriptSuiteId:     contentItem.ScriptSuiteId,
			CreateUserId:      contentItem.CreateUserId,
			CreateDisplayName: userItem.BasicInfo.DisplayName,
			CreateLogoUri:     userItem.BasicInfo.LogoUri,
			CreateTime:        contentItem.CreateTime,
		},
		ScriptContent: contentItem.Content,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) RecoverScriptFromHistory(ctx context.Context, req *robot_script_api.RecoverScriptFromHistoryRequest) (*robot_script_api.RecoverScriptFromHistoryResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.RecoverScriptFromHistoryResponse{
			Code:   robot_script_api.RecoverScriptFromHistoryResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.RecoverScriptFromHistoryResponse{
			Code:   robot_script_api.RecoverScriptFromHistoryResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.RecoverScriptFromHistoryResponse{
			Code:   robot_script_api.RecoverScriptFromHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_script_api.RecoverScriptFromHistoryResponse{
			Code:   robot_script_api.RecoverScriptFromHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_script_api.RecoverScriptFromHistoryResponse{
			Code:   robot_script_api.RecoverScriptFromHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查脚本组件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.RecoverScriptFromHistoryResponse{
			Code:   robot_script_api.RecoverScriptFromHistoryResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	//检查历史脚本是否存在
	contentItem, err := script_dao.ScriptContentDao.Get(ctx, req.ScriptSuiteId, req.CreateTime)
	if err != nil {
		return &robot_script_api.RecoverScriptFromHistoryResponse{
			Code:   robot_script_api.RecoverScriptFromHistoryResponse_CODE_NO_SCRIPT_HISTORY,
			ErrMsg: "脚本历史记录不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ScriptContentDao.Insert(sessCtx, &script_dao.ScriptContentDbItem{
			ScriptSuiteId: req.ScriptSuiteId,
			CreateTime:    nowTime,
			CreateUserId:  sessionItem.UserId,
			Content:       contentItem.Content,
		})
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteInfoDao.UpdateScriptTime(sessCtx, req.ProjectId, req.ScriptSuiteId, nowTime)
		if err != nil {
			return nil, err
		}
		err = script_dao.ScriptSuiteKeyDao.SetUpdateInfo(sessCtx, req.ProjectId, req.ScriptSuiteId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.RecoverScriptFromHistoryResponse{
			Code: robot_script_api.RecoverScriptFromHistoryResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRecoverScriptEvent(sessionItem, req, projectItem, keyItem, nowTime)
	return ret.(*robot_script_api.RecoverScriptFromHistoryResponse), nil
}
