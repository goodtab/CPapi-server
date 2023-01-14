package robot_script_api_serv

import (
	"context"
	"fmt"
	"net"
	"path"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/script_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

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
