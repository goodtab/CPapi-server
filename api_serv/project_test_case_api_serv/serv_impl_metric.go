package project_test_case_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectTestCaseApiImpl) AddMetric(ctx context.Context, req *project_test_case_api.AddMetricRequest) (*project_test_case_api.AddMetricResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.AddMetricResponse{
			Code:   project_test_case_api.AddMetricResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.AddMetricResponse{
			Code:   project_test_case_api.AddMetricResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.AddMetricResponse{
			Code:   project_test_case_api.AddMetricResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.AddMetricResponse{
			Code:   project_test_case_api.AddMetricResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.AddMetricResponse{
			Code:   project_test_case_api.AddMetricResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.AddMetricResponse{
			Code:   project_test_case_api.AddMetricResponse_CODE_NOT_TEST_CASE,
			ErrMsg: "节点不是测试用例节点",
		}, nil
	}

	metricId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = test_case_dao.MetricDao.Insert(sessCtx, &test_case_dao.MetricDbItem{
			MetricId:  metricId,
			EntryId:   req.EntryId,
			ProjectId: req.ProjectId,
			BasicMetric: test_case_dao.BasicMetricDbItem{
				Desc:  req.BasicMetric.Desc,
				Value: req.BasicMetric.Value,
			},
			CreateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
			UpdateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.AddMetricResponse{
			Code:     project_test_case_api.AddMetricResponse_CODE_OK,
			MetricId: metricId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addAddMetricEvent(sessionItem, req, projectItem, entryItem, metricId, nowTime)
	return ret.(*project_test_case_api.AddMetricResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) UpdateMetric(ctx context.Context, req *project_test_case_api.UpdateMetricRequest) (*project_test_case_api.UpdateMetricResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.UpdateMetricResponse{
			Code:   project_test_case_api.UpdateMetricResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.UpdateMetricResponse{
			Code:   project_test_case_api.UpdateMetricResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.UpdateMetricResponse{
			Code:   project_test_case_api.UpdateMetricResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.UpdateMetricResponse{
			Code:   project_test_case_api.UpdateMetricResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.UpdateMetricResponse{
			Code:   project_test_case_api.UpdateMetricResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.UpdateMetricResponse{
			Code:   project_test_case_api.UpdateMetricResponse_CODE_NOT_TEST_CASE,
			ErrMsg: "节点不是测试用例节点",
		}, nil
	}

	//检查指标是否存在
	metricItem, err := test_case_dao.MetricDao.Get(ctx, req.ProjectId, req.EntryId, req.MetricId)
	if err != nil {
		return &project_test_case_api.UpdateMetricResponse{
			Code:   project_test_case_api.UpdateMetricResponse_CODE_NO_METRIC,
			ErrMsg: "验证指标不存在",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || metricItem.CreateUserId == sessionItem.UserId) {
		return &project_test_case_api.UpdateMetricResponse{
			Code:   project_test_case_api.UpdateMetricResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = test_case_dao.MetricDao.UpdateBasicMetric(sessCtx, req.ProjectId, req.EntryId, req.MetricId,
			&test_case_dao.BasicMetricDbItem{
				Desc:  req.BasicMetric.Desc,
				Value: req.BasicMetric.Value,
			}, nowTime, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.UpdateMetricResponse{
			Code: project_test_case_api.UpdateMetricResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateMetricEvent(sessionItem, req, projectItem, entryItem, metricItem, nowTime)
	return ret.(*project_test_case_api.UpdateMetricResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) RemoveMetric(ctx context.Context, req *project_test_case_api.RemoveMetricRequest) (*project_test_case_api.RemoveMetricResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.RemoveMetricResponse{
			Code:   project_test_case_api.RemoveMetricResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.RemoveMetricResponse{
			Code:   project_test_case_api.RemoveMetricResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.RemoveMetricResponse{
			Code:   project_test_case_api.RemoveMetricResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.RemoveMetricResponse{
			Code:   project_test_case_api.RemoveMetricResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.RemoveMetricResponse{
			Code:   project_test_case_api.RemoveMetricResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	//检查指标是否存在
	metricItem, err := test_case_dao.MetricDao.Get(ctx, req.ProjectId, req.EntryId, req.MetricId)
	if err != nil {
		return &project_test_case_api.RemoveMetricResponse{
			Code:   project_test_case_api.RemoveMetricResponse_CODE_NO_METRIC,
			ErrMsg: "验证指标不存在",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || metricItem.CreateUserId == sessionItem.UserId) {
		return &project_test_case_api.RemoveMetricResponse{
			Code:   project_test_case_api.RemoveMetricResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = test_case_dao.MetricDao.Remove(sessCtx, req.ProjectId, req.EntryId, req.MetricId)
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.RemoveMetricResponse{
			Code: project_test_case_api.RemoveMetricResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveMetricEvent(sessionItem, projectItem, entryItem, metricItem)
	return ret.(*project_test_case_api.RemoveMetricResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) ListMetric(ctx context.Context, req *project_test_case_api.ListMetricRequest) (*project_test_case_api.ListMetricResponse, error) {
	emptyList := []*project_test_case_api.Metric{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.ListMetricResponse{
			Code:       project_test_case_api.ListMetricResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			MetricList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.ListMetricResponse{
			Code:       project_test_case_api.ListMetricResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			MetricList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.ListMetricResponse{
			Code:       project_test_case_api.ListMetricResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			MetricList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.ListMetricResponse{
			Code:       project_test_case_api.ListMetricResponse_CODE_NO_ENTRY,
			ErrMsg:     "节点不存在",
			MetricList: emptyList,
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.ListMetricResponse{
			Code:       project_test_case_api.ListMetricResponse_CODE_NOT_TEST_CASE,
			ErrMsg:     "节点不是测试用例节点",
			MetricList: emptyList,
		}, nil
	}

	//列出指标
	metricItemList, err := test_case_dao.MetricDao.ListByEntry(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, metricItem := range metricItemList {
		memberUserIdList = append(memberUserIdList, metricItem.CreateUserId)
		if metricItem.UpdateUserId != metricItem.CreateUserId {
			memberUserIdList = append(memberUserIdList, metricItem.UpdateUserId)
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
	metricList := []*project_test_case_api.Metric{}
	for _, metricItem := range metricItemList {
		metric := metricItem.ToMetric()
		createMember, ok := memberInfoMap[metricItem.CreateUserId]
		if ok {
			metric.CreateDisplayName = createMember.DisplayName
			metric.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[metricItem.UpdateUserId]
		if ok {
			metric.UpdateDisplayName = updateMember.DisplayName
			metric.UpdateLogoUri = updateMember.LogoUri
		}
		canUpdate := false
		canRemove := false
		if !projectItem.Closed {
			if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || metricItem.CreateUserId == sessionItem.UserId {
				canUpdate = true
				canRemove = true
			}
		}
		metric.UserPerm = &project_test_case_api.UserPerm{
			CanUpdate: canUpdate,
			CanRemove: canRemove,
		}
		metricList = append(metricList, metric)
	}
	return &project_test_case_api.ListMetricResponse{
		Code:       project_test_case_api.ListMetricResponse_CODE_OK,
		MetricList: metricList,
	}, nil
}
