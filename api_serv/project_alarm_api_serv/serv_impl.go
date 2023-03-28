package project_alarm_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_alarm_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/alarm_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectAlarmApiImpl struct {
	project_alarm_api.UnimplementedProjectAlarmApiServer
}

func (apiImpl *ProjectAlarmApiImpl) SetConfig(ctx context.Context, req *project_alarm_api.SetConfigRequest) (*project_alarm_api.SetConfigResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_alarm_api.SetConfigResponse{
			Code:   project_alarm_api.SetConfigResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_alarm_api.SetConfigResponse{
			Code:   project_alarm_api.SetConfigResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_alarm_api.SetConfigResponse{
			Code:   project_alarm_api.SetConfigResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_alarm_api.SetConfigResponse{
			Code:   project_alarm_api.SetConfigResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_alarm_api.SetConfigResponse{
			Code:   project_alarm_api.SetConfigResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查config的配置
	if req.Config.EnableIssueDependCheck {
		if req.Config.IssueDependHitValue == 0 || req.Config.IssueDependAlertValue == 0 || req.Config.IssueDependHitValue >= req.Config.IssueDependAlertValue {
			return &project_alarm_api.SetConfigResponse{
				Code:   project_alarm_api.SetConfigResponse_CODE_WRONG_CONFIG,
				ErrMsg: "工单依赖检查参数不合理",
			}, nil
		}
	}
	if req.Config.EnableIssueDelayCheck {
		if req.Config.IssueDelayHitValue >= req.Config.IssueDelayAlertValue {
			return &project_alarm_api.SetConfigResponse{
				Code:   project_alarm_api.SetConfigResponse_CODE_WRONG_CONFIG,
				ErrMsg: "工单过期检查参数不合理",
			}, nil
		}
	}
	if req.Config.EnableIssueReOpenCheck {
		if req.Config.IssueReOpenHitValue == 0 || req.Config.IssueReOpenAlertValue == 0 || req.Config.IssueReOpenHitValue >= req.Config.IssueReOpenAlertValue {
			return &project_alarm_api.SetConfigResponse{
				Code:   project_alarm_api.SetConfigResponse_CODE_WRONG_CONFIG,
				ErrMsg: "工单重新打开检查参数不合理",
			}, nil
		}
	}
	//TODO 获取老的配置参数

	// nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = alarm_dao.ConfigDao.Set(sessCtx, &alarm_dao.ConfigDbItem{
			ProjectId:               req.ProjectId,
			EnableIssueDependCheck:  req.Config.EnableIssueDependCheck,
			IssueDependHitValue:     req.Config.IssueDependHitValue,
			IssueDependAlertValue:   req.Config.IssueDependAlertValue,
			EnableIssueDelayCheck:   req.Config.EnableIssueDelayCheck,
			IssueDelayHitValue:      req.Config.IssueDelayHitValue,
			IssueDelayAlertValue:    req.Config.IssueDelayAlertValue,
			EnableIssueReOpenCheck:  req.Config.EnableIssueReOpenCheck,
			IssueReOpenHitValue:     req.Config.IssueReOpenHitValue,
			IssueReOpenAlertValue:   req.Config.IssueReOpenAlertValue,
			EnableScriptErrorCheck:  req.Config.EnableScriptErrorCheck,
			EnableEarthlyErrorCheck: req.Config.EnableEarthlyErrorCheck,
		})
		if err != nil {
			return nil, err
		}
		return &project_alarm_api.SetConfigResponse{
			Code: project_alarm_api.SetConfigResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//TODO 记录事件
	go func() {
		//TODO 调整task任务
	}()
	return ret.(*project_alarm_api.SetConfigResponse), nil
}

func (apiImpl *ProjectAlarmApiImpl) GetConfig(ctx context.Context, req *project_alarm_api.GetConfigRequest) (*project_alarm_api.GetConfigResponse, error) {
	emptyConfig := &project_alarm_api.Config{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_alarm_api.GetConfigResponse{
			Code:   project_alarm_api.GetConfigResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Config: emptyConfig,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_alarm_api.GetConfigResponse{
			Code:   project_alarm_api.GetConfigResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Config: emptyConfig,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_alarm_api.GetConfigResponse{
			Code:   project_alarm_api.GetConfigResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Config: emptyConfig,
		}, nil
	} else if err != nil {
		return nil, err
	}

	cfgItem, err := alarm_dao.ConfigDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_alarm_api.GetConfigResponse{
			Code:   project_alarm_api.GetConfigResponse_CODE_OK,
			Config: emptyConfig,
		}, nil
	}
	return &project_alarm_api.GetConfigResponse{
		Code:   project_alarm_api.GetConfigResponse_CODE_OK,
		Config: cfgItem.ToConfig(),
	}, nil
}

func (apiImpl *ProjectAlarmApiImpl) GetAlarmState(ctx context.Context, req *project_alarm_api.GetAlarmStateRequest) (*project_alarm_api.GetAlarmStateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_alarm_api.GetAlarmStateResponse{
			Code:   project_alarm_api.GetAlarmStateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_alarm_api.GetAlarmStateResponse{
			Code:   project_alarm_api.GetAlarmStateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_alarm_api.GetAlarmStateResponse{
			Code:   project_alarm_api.GetAlarmStateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	hitCount, err := alarm_dao.AlarmDao.Count(ctx, req.ProjectId, true, alarm_dao.ALARM_LEVEL_HIT)
	if err != nil {
		return nil, err
	}
	alertCount, err := alarm_dao.AlarmDao.Count(ctx, req.ProjectId, true, alarm_dao.ALARM_LEVEL_ALERT)
	if err != nil {
		return nil, err
	}
	return &project_alarm_api.GetAlarmStateResponse{
		Code:       project_alarm_api.GetAlarmStateResponse_CODE_OK,
		HitCount:   hitCount,
		AlertCount: alertCount,
	}, nil
}

func (apiImpl *ProjectAlarmApiImpl) ListAlarm(ctx context.Context, req *project_alarm_api.ListAlarmRequest) (*project_alarm_api.ListAlarmResponse, error) {
	emptyList := []*project_alarm_api.Alarm{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_alarm_api.ListAlarmResponse{
			Code:      project_alarm_api.ListAlarmResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			AlarmList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_alarm_api.ListAlarmResponse{
			Code:      project_alarm_api.ListAlarmResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			AlarmList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_alarm_api.ListAlarmResponse{
			Code:      project_alarm_api.ListAlarmResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			AlarmList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := alarm_dao.AlarmDao.Count(ctx, req.ProjectId, false, 0)
	if err != nil {
		return nil, err
	}
	alarmItemList, err := alarm_dao.AlarmDao.List(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	alarmList := []*project_alarm_api.Alarm{}
	for _, alarmItem := range alarmItemList {
		alarm, err := alarmItem.ToAlarm()
		if err != nil {
			continue
		}
		alarmList = append(alarmList, alarm)
	}
	return &project_alarm_api.ListAlarmResponse{
		Code:       project_alarm_api.ListAlarmResponse_CODE_OK,
		TotalCount: count,
		AlarmList:  alarmList,
	}, nil
}

func (apiImpl *ProjectAlarmApiImpl) RemoveAlarm(ctx context.Context, req *project_alarm_api.RemoveAlarmRequest) (*project_alarm_api.RemoveAlarmResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_alarm_api.RemoveAlarmResponse{
			Code:   project_alarm_api.RemoveAlarmResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_alarm_api.RemoveAlarmResponse{
			Code:   project_alarm_api.RemoveAlarmResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_alarm_api.RemoveAlarmResponse{
			Code:   project_alarm_api.RemoveAlarmResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_alarm_api.RemoveAlarmResponse{
			Code:   project_alarm_api.RemoveAlarmResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_alarm_api.RemoveAlarmResponse{
			Code:   project_alarm_api.RemoveAlarmResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := alarm_dao.AlarmDao.Exist(ctx, req.ProjectId, req.AlarmId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_alarm_api.RemoveAlarmResponse{
			Code:   project_alarm_api.RemoveAlarmResponse_CODE_NO_ALARM,
			ErrMsg: "预警不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = alarm_dao.AlarmDao.Remove(sessCtx, req.ProjectId, req.AlarmId)
		if err != nil {
			return nil, err
		}
		return &project_alarm_api.RemoveAlarmResponse{
			Code: project_alarm_api.RemoveAlarmResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_alarm_api.RemoveAlarmResponse), nil
}
