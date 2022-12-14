package robot_metric_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/notices/notices_robot"
	"jihulab.com/linksaas/proto-gen-go/robot_metric_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/notice_serv"
	"jihulab.com/linksaas/server/api-server/utils"
)

type RobotMetricApiImpl struct {
	robot_metric_api.UnimplementedRobotMetricApiServer
}

//列出监控目标
func (apiImpl *RobotMetricApiImpl) ListMetric(ctx context.Context, req *robot_metric_api.ListMetricRequest) (*robot_metric_api.ListMetricResponse, error) {
	emptyList := []*robot_metric_api.Metric{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_metric_api.ListMetricResponse{
			Code:     robot_metric_api.ListMetricResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_metric_api.ListMetricResponse{
			Code:     robot_metric_api.ListMetricResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_metric_api.ListMetricResponse{
			Code:     robot_metric_api.ListMetricResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := robot_dao.RobotInfoDao.Exist(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_metric_api.ListMetricResponse{
			Code:     robot_metric_api.ListMetricResponse_CODE_NO_ROBOT,
			ErrMsg:   "机器人不存在",
			InfoList: emptyList,
		}, nil
	}
	//非管理员检查访问权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		exist, err = robot_dao.AccessPermDao.Exist(ctx, req.RobotId, req.ProjectId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &robot_metric_api.ListMetricResponse{
				Code:     robot_metric_api.ListMetricResponse_CODE_NO_PERMISSION,
				ErrMsg:   "没有权限",
				InfoList: emptyList,
			}, nil
		}
	}

	metricItemList, err := robot_dao.MetricDao.List(ctx, req.RobotId)
	if err != nil {
		return nil, err
	}
	metricList := []*robot_metric_api.Metric{}
	for _, metricItem := range metricItemList {
		metricList = append(metricList, metricItem.ToMetric())
	}
	return &robot_metric_api.ListMetricResponse{
		Code:     robot_metric_api.ListMetricResponse_CODE_OK,
		InfoList: metricList,
	}, nil
}

//请求监控目标数据
func (apiImpl *RobotMetricApiImpl) ReqMetricData(ctx context.Context, req *robot_metric_api.ReqMetricDataRequest) (*robot_metric_api.ReqMetricDataResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_metric_api.ReqMetricDataResponse{
			Code:   robot_metric_api.ReqMetricDataResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_metric_api.ReqMetricDataResponse{
			Code:   robot_metric_api.ReqMetricDataResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_metric_api.ReqMetricDataResponse{
			Code:   robot_metric_api.ReqMetricDataResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := robot_dao.RobotInfoDao.Exist(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_metric_api.ReqMetricDataResponse{
			Code:   robot_metric_api.ReqMetricDataResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//非管理员检查访问权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		exist, err = robot_dao.AccessPermDao.Exist(ctx, req.RobotId, req.ProjectId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &robot_metric_api.ReqMetricDataResponse{
				Code:   robot_metric_api.ReqMetricDataResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	userItem, err := user_dao.UserInfoDao.Get(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}

	err = notice_serv.PublishToRobot(req.RobotId, &notices_robot.ReqMetricDataNotice{
		MetricId:          req.MetricId,
		ReqId:             req.ReqId,
		Label:             req.Label,
		ReadHistory:       req.ReadHistory,
		FromTime:          req.FromTime,
		ToTime:            req.ToTime,
		ReadCurValue:      req.ReadCurValue,
		MemberUserId:      sessionItem.UserId,
		MemberDisplayName: userItem.BasicInfo.DisplayName,
	})
	if err != nil {
		return nil, err
	}
	return &robot_metric_api.ReqMetricDataResponse{
		Code: robot_metric_api.ReqMetricDataResponse_CODE_OK,
	}, nil
}

func (apiImpl *RobotMetricApiImpl) ReadMetricData(ctx context.Context, req *robot_metric_api.ReadMetricDataRequest) (*robot_metric_api.ReadMetricDataResponse, error) {
	emptyData := &robot_metric_api.MetricData{
		ItemList: []*robot_metric_api.MetricDataItem{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_metric_api.ReadMetricDataResponse{
			Code:       robot_metric_api.ReadMetricDataResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			MetricData: emptyData,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_metric_api.ReadMetricDataResponse{
			Code:       robot_metric_api.ReadMetricDataResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			MetricData: emptyData,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_metric_api.ReadMetricDataResponse{
			Code:       robot_metric_api.ReadMetricDataResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			MetricData: emptyData,
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := robot_dao.RobotInfoDao.Exist(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_metric_api.ReadMetricDataResponse{
			Code:       robot_metric_api.ReadMetricDataResponse_CODE_NO_ROBOT,
			ErrMsg:     "机器人不存在",
			MetricData: emptyData,
		}, nil
	}
	//非管理员检查访问权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		exist, err = robot_dao.AccessPermDao.Exist(ctx, req.RobotId, req.ProjectId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &robot_metric_api.ReadMetricDataResponse{
				Code:       robot_metric_api.ReadMetricDataResponse_CODE_NO_PERMISSION,
				ErrMsg:     "没有权限",
				MetricData: emptyData,
			}, nil
		}
	}
	//从redis读取数据
	metricData, ok := dao.CacheDao.GetMetricData(ctx, req.RobotId, sessionItem.UserId, req.MetricId, req.Label, req.ReqId)
	if !ok {
		return &robot_metric_api.ReadMetricDataResponse{
			Code:       robot_metric_api.ReadMetricDataResponse_CODE_NO_DATA,
			ErrMsg:     "数据不存在",
			MetricData: emptyData,
		}, nil
	}
	return &robot_metric_api.ReadMetricDataResponse{
		Code:       robot_metric_api.ReadMetricDataResponse_CODE_OK,
		MetricData: metricData,
	}, nil
}
