package robot_script_api_serv

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/proto"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_script"
	"jihulab.com/linksaas/proto-gen-go/project_alarm_api"
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/alarm_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/dao/script_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/notice_serv"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *RobotScriptApiImpl) ExecScriptSuit(ctx context.Context, req *robot_script_api.ExecScriptSuitRequest) (*robot_script_api.ExecScriptSuitResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.ExecScriptSuitResponse{
			Code:   robot_script_api.ExecScriptSuitResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.ExecScriptSuitResponse{
			Code:   robot_script_api.ExecScriptSuitResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.ExecScriptSuitResponse{
			Code:   robot_script_api.ExecScriptSuitResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查脚本套件是否存在
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.ExecScriptSuitResponse{
			Code:   robot_script_api.ExecScriptSuitResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	//检查执行参数
	for _, envParam := range req.ExecParam.EnvParamList {
		match := false
		for _, envParamDef := range infoItem.ExecParamDef.EnvParamDefList {
			if envParam.EnvName == envParamDef.EnvName {
				match = true
				break
			}
		}
		if !match {
			return &robot_script_api.ExecScriptSuitResponse{
				Code:   robot_script_api.ExecScriptSuitResponse_CODE_WRONG_ARG_PARAM,
				ErrMsg: fmt.Sprintf("环境变量%s不在定义中", envParam.EnvName),
			}, nil
		}
	}
	if len(req.ExecParam.ArgParamList) != len(infoItem.ExecParamDef.ArgParamDefList) {
		return &robot_script_api.ExecScriptSuitResponse{
			Code:   robot_script_api.ExecScriptSuitResponse_CODE_WRONG_ARG_PARAM,
			ErrMsg: "参数长度和定义不匹配",
		}, nil
	}
	//检查robot状态
	robotInfo, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_script_api.ExecScriptSuitResponse{
			Code:   robot_script_api.ExecScriptSuitResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	if !robotInfo.RobotCap.DenoScript {
		return &robot_script_api.ExecScriptSuitResponse{
			Code:   robot_script_api.ExecScriptSuitResponse_CODE_ROBOT_NOT_SUPPORT_SCRIPT,
			ErrMsg: "机器人版本过低，不支持脚本执行",
		}, nil
	}

	//发送执行
	execId := uuid.NewString()
	envParamList := []*notices_script.EnvParam{}
	for _, envParam := range req.ExecParam.EnvParamList {
		envParamList = append(envParamList, &notices_script.EnvParam{
			EnvName:  envParam.EnvName,
			EnvValue: envParam.EnvValue,
		})
	}
	err = notice_serv.PublishToRobot(req.RobotId, &notices_script.ReqExecNotice{
		ExecId:        execId,
		ScriptSuiteId: req.ScriptSuiteId,
		ExecParam: &notices_script.ExecParam{
			EnvParamList: envParamList,
			ArgParamList: req.ExecParam.ArgParamList,
		},
		MemberUserId:      sessionItem.UserId,
		MemberDisplayName: sessionItem.DisplayName,
	})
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
		//创建执行记录
		envParamList := []script_dao.EnvParamDbItem{}
		for _, envParam := range req.ExecParam.EnvParamList {
			envParamList = append(envParamList, script_dao.EnvParamDbItem{
				EnvName:  envParam.EnvName,
				EnvValue: envParam.EnvValue,
			})
		}
		err = script_dao.ExecInfoDao.Insert(sessCtx, &script_dao.ExecInfoDbItem{
			ExecId:        execId,
			ProjectId:     req.ProjectId,
			ScriptSuiteId: req.ScriptSuiteId,
			ScriptTime:    infoItem.ScriptTime,
			ExecUserId:    sessionItem.UserId,
			ExecTime:      nowTime,
			ExecState:     int32(robot_script_api.EXEC_STATE_EXEC_STATE_INIT),
			ExecParam: script_dao.ExecParamDbItem{
				EnvParamList: envParamList,
				ArgParamList: req.ExecParam.ArgParamList,
			},
		})
		if err != nil {
			return nil, err
		}
		//增加执行数量
		err = script_dao.ScriptSuiteKeyDao.IncExecCount(sessCtx, req.ProjectId, req.ScriptSuiteId)
		if err != nil {
			return nil, err
		}
		return &robot_script_api.ExecScriptSuitResponse{
			Code:   robot_script_api.ExecScriptSuitResponse_CODE_OK,
			ExecId: execId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addExecEvent(sessionItem, req, projectItem, keyItem, infoItem, execId, nowTime)
	return ret.(*robot_script_api.ExecScriptSuitResponse), nil
}

func (apiImpl *RobotScriptApiImpl) ListExec(ctx context.Context, req *robot_script_api.ListExecRequest) (*robot_script_api.ListExecResponse, error) {
	emptyList := []*robot_script_api.ExecInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.ListExecResponse{
			Code:         robot_script_api.ListExecResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			ExecInfoList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.ListExecResponse{
			Code:         robot_script_api.ListExecResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			ExecInfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.ListExecResponse{
			Code:         robot_script_api.ListExecResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			ExecInfoList: emptyList,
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
		return &robot_script_api.ListExecResponse{
			Code:         robot_script_api.ListExecResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:       "脚本套件不存在",
			ExecInfoList: emptyList,
		}, nil
	}

	count, err := script_dao.ExecInfoDao.Count(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	execItemList, err := script_dao.ExecInfoDao.List(ctx, req.ProjectId, req.ScriptSuiteId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, execItem := range execItemList {
		memberUserIdList = append(memberUserIdList, execItem.ExecUserId)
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
	infoList := []*robot_script_api.ExecInfo{}
	for _, execItem := range execItemList {
		info := execItem.ToExecInfo()
		memberInfo, ok := memberInfoMap[execItem.ExecUserId]
		if ok {
			info.ExecDisplayName = memberInfo.DisplayName
		}
		infoList = append(infoList, info)
	}
	return &robot_script_api.ListExecResponse{
		Code:         robot_script_api.ListExecResponse_CODE_OK,
		TotalCount:   count,
		ExecInfoList: infoList,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) GetExec(ctx context.Context, req *robot_script_api.GetExecRequest) (*robot_script_api.GetExecResponse, error) {
	emptyInfo := &robot_script_api.ExecInfo{
		ExecParam: &robot_script_api.ExecParam{
			EnvParamList: []*robot_script_api.EnvParam{},
			ArgParamList: []string{},
		},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.GetExecResponse{
			Code:     robot_script_api.GetExecResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			ExecInfo: emptyInfo,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.GetExecResponse{
			Code:     robot_script_api.GetExecResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			ExecInfo: emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.GetExecResponse{
			Code:     robot_script_api.GetExecResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			ExecInfo: emptyInfo,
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
		return &robot_script_api.GetExecResponse{
			Code:     robot_script_api.GetExecResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:   "脚本套件不存在",
			ExecInfo: emptyInfo,
		}, nil
	}

	execItem, err := script_dao.ExecInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId, req.ExecId)
	if err != nil {
		return &robot_script_api.GetExecResponse{
			Code:     robot_script_api.GetExecResponse_CODE_NO_EXEC,
			ErrMsg:   "执行记录不存在",
			ExecInfo: emptyInfo,
		}, nil
	}
	userItem, err := user_dao.UserInfoDao.Get(ctx, execItem.ExecUserId)
	if err != nil {
		return nil, err
	}
	info := execItem.ToExecInfo()
	info.ExecDisplayName = userItem.BasicInfo.DisplayName
	return &robot_script_api.GetExecResponse{
		Code:     robot_script_api.GetExecResponse_CODE_OK,
		ExecInfo: info,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) WatchExec(ctx context.Context, req *robot_script_api.WatchExecRequest) (*robot_script_api.WatchExecResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.WatchExecResponse{
			Code:   robot_script_api.WatchExecResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.WatchExecResponse{
			Code:   robot_script_api.WatchExecResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.WatchExecResponse{
			Code:   robot_script_api.WatchExecResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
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
		return &robot_script_api.WatchExecResponse{
			Code:   robot_script_api.WatchExecResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	//检查执行记录是否存在
	exist, err = script_dao.ExecInfoDao.Exist(ctx, req.ProjectId, req.ScriptSuiteId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.WatchExecResponse{
			Code:   robot_script_api.WatchExecResponse_CODE_NO_EXEC,
			ErrMsg: "执行记录不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		exist, err = script_dao.WatchDao.Exist(sessCtx, req.ExecId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			err = script_dao.WatchDao.Insert(sessCtx, &script_dao.WatchDbItem{
				ExecId:       req.ExecId,
				MemberUserId: sessionItem.UserId,
			})
			if err != nil {
				return nil, err
			}
		}
		return &robot_script_api.WatchExecResponse{
			Code: robot_script_api.WatchExecResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*robot_script_api.WatchExecResponse), nil
}

func (apiImpl *RobotScriptApiImpl) ListExecData(ctx context.Context, req *robot_script_api.ListExecDataRequest) (*robot_script_api.ListExecDataResponse, error) {
	emptyList := []*robot_script_api.ExecData{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.ListExecDataResponse{
			Code:     robot_script_api.ListExecDataResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			DataList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.ListExecDataResponse{
			Code:     robot_script_api.ListExecDataResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			DataList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.ListExecDataResponse{
			Code:     robot_script_api.ListExecDataResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			DataList: emptyList,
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
		return &robot_script_api.ListExecDataResponse{
			Code:     robot_script_api.ListExecDataResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:   "脚本套件不存在",
			DataList: emptyList,
		}, nil
	}
	//检查执行记录是否存在
	exist, err = script_dao.ExecInfoDao.Exist(ctx, req.ProjectId, req.ScriptSuiteId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.ListExecDataResponse{
			Code:     robot_script_api.ListExecDataResponse_CODE_NO_EXEC,
			ErrMsg:   "执行记录不存在",
			DataList: emptyList,
		}, nil
	}
	execDataItemList, err := script_dao.ExecDataDao.List(ctx, req.ExecId, req.FromDataIndex, req.ToDataIndex)
	if err != nil {
		return nil, err
	}
	dataList := []*robot_script_api.ExecData{}
	for _, execDataItem := range execDataItemList {
		dataList = append(dataList, execDataItem.ToExecData())
	}
	return &robot_script_api.ListExecDataResponse{
		Code:     robot_script_api.ListExecDataResponse_CODE_OK,
		DataList: dataList,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) GetLastExecParam(ctx context.Context, req *robot_script_api.GetLastExecParamRequest) (*robot_script_api.GetLastExecParamResponse, error) {
	emptyParam := &robot_script_api.ExecParam{
		EnvParamList: []*robot_script_api.EnvParam{},
		ArgParamList: []string{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_script_api.GetLastExecParamResponse{
			Code:      robot_script_api.GetLastExecParamResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			ExecParam: emptyParam,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_script_api.GetLastExecParamResponse{
			Code:      robot_script_api.GetLastExecParamResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			ExecParam: emptyParam,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_script_api.GetLastExecParamResponse{
			Code:      robot_script_api.GetLastExecParamResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			ExecParam: emptyParam,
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
		return &robot_script_api.GetLastExecParamResponse{
			Code:      robot_script_api.GetLastExecParamResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:    "脚本套件不存在",
			ExecParam: emptyParam,
		}, nil
	}

	execItemList, err := script_dao.ExecInfoDao.List(ctx, req.ProjectId, req.ScriptSuiteId, 0, 1)
	if err != nil {
		return nil, err
	}
	if len(execItemList) == 0 {
		return &robot_script_api.GetLastExecParamResponse{
			Code:      robot_script_api.GetLastExecParamResponse_CODE_NO_EXEC,
			ErrMsg:    "无执行记录",
			ExecParam: emptyParam,
		}, nil
	}
	info := execItemList[0].ToExecInfo()

	return &robot_script_api.GetLastExecParamResponse{
		Code:      robot_script_api.GetLastExecParamResponse_CODE_OK,
		ExecParam: info.ExecParam,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) GetScriptSuiteByExec(ctx context.Context, req *robot_script_api.GetScriptSuiteByExecRequest) (*robot_script_api.GetScriptSuiteByExecResponse, error) {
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

	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_script_api.GetScriptSuiteByExecResponse{
			Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_TOO_OLD_TIME,
			ErrMsg:          "时间戳相差一分钟以上",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	//检查随机字符串是否重复
	robotCacheItem, ok := dao.CacheDao.GetRobot(ctx, req.RobotId)
	if !ok {
		robotCacheItem = &dao.RobotDbItem{
			RobotId:       req.RobotId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range robotCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &robot_script_api.GetScriptSuiteByExecResponse{
			Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg:          "随机字符串出现重复",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.GetScriptSuiteByExecResponse{
			Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_NO_PROJECT,
			ErrMsg:          "项目不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_script_api.GetScriptSuiteByExecResponse{
			Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_NO_ROBOT,
			ErrMsg:          "机器人不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_script_api.GetScriptSuiteByExecResponse{
			Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_WRONG_SIGN,
			ErrMsg:          "签名错误",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	//更新状态
	if len(robotCacheItem.RandomStrList) > 20 {
		robotCacheItem.RandomStrList = robotCacheItem.RandomStrList[len(robotCacheItem.RandomStrList)-20:]
	}
	robotCacheItem.RandomStrList = append(robotCacheItem.RandomStrList, req.RandomStr)
	err = dao.CacheDao.SetRobot(ctx, robotCacheItem)
	if err != nil {
		return nil, err
	}

	execItem, err := script_dao.ExecInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId, req.ExecId)
	if err != nil {
		return &robot_script_api.GetScriptSuiteByExecResponse{
			Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_NO_EXEC,
			ErrMsg:          "执行记录不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	keyItem, err := script_dao.ScriptSuiteKeyDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.GetScriptSuiteByExecResponse{
			Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:          "脚本套件不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	infoItem, err := script_dao.ScriptSuiteInfoDao.Get(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return &robot_script_api.GetScriptSuiteByExecResponse{
			Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg:          "脚本套件不存在",
			ScriptSuiteInfo: emptyInfo,
		}, nil
	}
	infoItem.ScriptTime = execItem.ScriptTime
	contentItem, err := script_dao.ScriptContentDao.Get(ctx, req.ScriptSuiteId, infoItem.ScriptTime)
	if err != nil {
		return &robot_script_api.GetScriptSuiteByExecResponse{
			Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_NO_SCRIPT,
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
	return &robot_script_api.GetScriptSuiteByExecResponse{
		Code:            robot_script_api.GetScriptSuiteByExecResponse_CODE_OK,
		ScriptSuiteInfo: retInfo,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) SendExecData(ctx context.Context, req *robot_script_api.SendExecDataRequest) (*robot_script_api.SendExecDataResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_script_api.SendExecDataResponse{
			Code:   robot_script_api.SendExecDataResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检查随机字符串是否重复
	robotCacheItem, ok := dao.CacheDao.GetRobot(ctx, req.RobotId)
	if !ok {
		robotCacheItem = &dao.RobotDbItem{
			RobotId:       req.RobotId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range robotCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &robot_script_api.SendExecDataResponse{
			Code:   robot_script_api.SendExecDataResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.SendExecDataResponse{
			Code:   robot_script_api.SendExecDataResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_script_api.SendExecDataResponse{
			Code:   robot_script_api.SendExecDataResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_script_api.SendExecDataResponse{
			Code:   robot_script_api.SendExecDataResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}
	//更新状态
	if len(robotCacheItem.RandomStrList) > 20 {
		robotCacheItem.RandomStrList = robotCacheItem.RandomStrList[len(robotCacheItem.RandomStrList)-20:]
	}
	robotCacheItem.RandomStrList = append(robotCacheItem.RandomStrList, req.RandomStr)
	err = dao.CacheDao.SetRobot(ctx, robotCacheItem)
	if err != nil {
		return nil, err
	}

	//检查脚本套件是否存在
	exist, err = script_dao.ScriptSuiteKeyDao.Exist(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.SendExecDataResponse{
			Code:   robot_script_api.SendExecDataResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	//检查执行是否存在
	exist, err = script_dao.ExecInfoDao.Exist(ctx, req.ProjectId, req.ScriptSuiteId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.SendExecDataResponse{
			Code:   robot_script_api.SendExecDataResponse_CODE_NO_EXEC,
			ErrMsg: "执行记录不存在",
		}, nil
	}

	//写入数据库
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ExecDataDao.Insert(sessCtx, &script_dao.ExecDataDbItem{
			ExecId:     req.ExecId,
			TimeOffset: req.Data.TimeOffset,
			DataIndex:  req.Data.DataIndex,
			Data:       req.Data.Data,
		})
		if err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	//发送notice
	memberUserIdList, err := script_dao.WatchDao.DistinctMemberUserId(ctx, req.ExecId)
	if err == nil {
		for _, memberUserId := range memberUserIdList {
			notice_serv.PublishToUser(memberUserId, &notices_script.ExecDataNotice{
				ExecId:    req.ExecId,
				DataIndex: req.Data.DataIndex,
				Data:      req.Data.Data,
			})
		}
	}
	return &robot_script_api.SendExecDataResponse{
		Code: robot_script_api.SendExecDataResponse_CODE_OK,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) SendExecStat(ctx context.Context, req *robot_script_api.SendExecStatRequest) (*robot_script_api.SendExecStatResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_script_api.SendExecStatResponse{
			Code:   robot_script_api.SendExecStatResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检查随机字符串是否重复
	robotCacheItem, ok := dao.CacheDao.GetRobot(ctx, req.RobotId)
	if !ok {
		robotCacheItem = &dao.RobotDbItem{
			RobotId:       req.RobotId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range robotCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &robot_script_api.SendExecStatResponse{
			Code:   robot_script_api.SendExecStatResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.SendExecStatResponse{
			Code:   robot_script_api.SendExecStatResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_script_api.SendExecStatResponse{
			Code:   robot_script_api.SendExecStatResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_script_api.SendExecStatResponse{
			Code:   robot_script_api.SendExecStatResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}
	//更新状态
	if len(robotCacheItem.RandomStrList) > 20 {
		robotCacheItem.RandomStrList = robotCacheItem.RandomStrList[len(robotCacheItem.RandomStrList)-20:]
	}
	robotCacheItem.RandomStrList = append(robotCacheItem.RandomStrList, req.RandomStr)
	err = dao.CacheDao.SetRobot(ctx, robotCacheItem)
	if err != nil {
		return nil, err
	}
	//检查脚本套件是否存在
	exist, err = script_dao.ScriptSuiteKeyDao.Exist(ctx, req.ProjectId, req.ScriptSuiteId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.SendExecStatResponse{
			Code:   robot_script_api.SendExecStatResponse_CODE_NO_SCRIPT_SUITE,
			ErrMsg: "脚本套件不存在",
		}, nil
	}
	//检查执行是否存在
	exist, err = script_dao.ExecInfoDao.Exist(ctx, req.ProjectId, req.ScriptSuiteId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_script_api.SendExecStatResponse{
			Code:   robot_script_api.SendExecStatResponse_CODE_NO_EXEC,
			ErrMsg: "执行记录不存在",
		}, nil
	}

	//更新状态
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = script_dao.ExecInfoDao.UpdateState(sessCtx, req.ProjectId, req.ScriptSuiteId, req.ExecId, int32(req.ExecState))
		return nil, err
	})
	if err != nil {
		return nil, err
	}
	//发送notice
	memberUserIdList, err := script_dao.WatchDao.DistinctMemberUserId(ctx, req.ExecId)
	if err == nil {
		for _, memberUserId := range memberUserIdList {
			notice_serv.PublishToUser(memberUserId, &notices_script.ExecStateNotice{
				ExecId:    req.ExecId,
				ExecState: int32(req.ExecState),
			})
		}
	}
	if req.ExecState == robot_script_api.EXEC_STATE_EXEC_STATE_FAIL || req.ExecState == robot_script_api.EXEC_STATE_EXEC_STATE_SUCCESS {
		script_dao.WatchDao.RemoveByExec(ctx, req.ExecId) //skip error check
	}

	if req.ExecState == robot_script_api.EXEC_STATE_EXEC_STATE_FAIL {
		go apiImpl.addAlarm(req.ProjectId, req.ScriptSuiteId, req.ExecId)
	}
	return &robot_script_api.SendExecStatResponse{
		Code: robot_script_api.SendExecStatResponse_CODE_OK,
	}, nil
}

func (apiImpl *RobotScriptApiImpl) addAlarm(projectId, scriptSuiteId, execId string) error {
	cfgItem, err := alarm_dao.ConfigDao.Get(context.Background(), projectId)
	if err != nil {
		return nil //配置不存在
	}

	if !cfgItem.EnableScriptErrorCheck {
		return nil
	}

	defer api_common.SendNoticeToProjectScope(context.Background(), projectId, &notices_project.UpdateAlarmStatNotice{
		ProjectId: projectId,
	})

	nowTime := time.Now().UnixNano() / 1e6

	alarm := &project_alarm_api.Alarm{
		AlarmId:   execId,
		ProjectId: projectId,
		TimeStamp: nowTime,
		AlarmType: project_alarm_api.ALARM_TYPE_ALARM_TYPE_SCRIPT_ERROR_HIT,
		Title:     "",
		Content: &project_alarm_api.Alarm_ScriptErrorHitInfo{
			ScriptErrorHitInfo: &project_alarm_api.ScriptErrorHitInfo{
				ScriptSuiteId: scriptSuiteId,
				ExecId:        execId,
			},
		},
	}

	content, err := proto.Marshal(alarm)
	if err != nil {
		return nil
	}
	return alarm_dao.AlarmDao.Insert(context.Background(), &alarm_dao.AlarmDbItem{
		AlarmId:    execId,
		ProjectId:  projectId,
		TimeStamp:  nowTime,
		AlarmType:  uint32(project_alarm_api.ALARM_TYPE_ALARM_TYPE_SCRIPT_ERROR_HIT),
		AlarmLevel: alarm_dao.ALARM_LEVEL_HIT,
		Content:    content,
	})
}
