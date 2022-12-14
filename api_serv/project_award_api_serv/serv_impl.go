package project_award_api_serv

import (
	"context"
	"time"

	"jihulab.com/linksaas/proto-gen-go/project_award_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/award_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectAwardApiImpl struct {
	project_award_api.UnimplementedProjectAwardApiServer
}

func (apiImpl *ProjectAwardApiImpl) ListState(ctx context.Context, req *project_award_api.ListStateRequest) (*project_award_api.ListStateResponse, error) {
	emptyList := []*project_award_api.AwardState{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_award_api.ListStateResponse{
			Code:      project_award_api.ListStateResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			StateList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_award_api.ListStateResponse{
			Code:      project_award_api.ListStateResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			StateList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_award_api.ListStateResponse{
			Code:      project_award_api.ListStateResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			StateList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//列出状态
	nowTime := time.Now().UnixNano() / 1e6
	lastWeek := utils.GetLastWeek(nowTime)
	curWeek := utils.GetCurWeek(nowTime)
	lastWeekMap := map[string]uint32{}
	curWeekMap := map[string]uint32{}
	weekStateItemList, err := award_dao.WeekStateDao.ListByWeek(ctx, req.ProjectId, []uint32{lastWeek, curWeek})
	if err != nil {
		return nil, err
	}
	for _, weekStateItem := range weekStateItemList {
		if weekStateItem.Week == lastWeek {
			lastWeekMap[weekStateItem.MemberUserId] = weekStateItem.Point
		} else if weekStateItem.Week == curWeek {
			curWeekMap[weekStateItem.MemberUserId] = weekStateItem.Point
		}
	}

	lastMonth := utils.GetLastMonth(nowTime)
	curMonth := utils.GetCurMonth(nowTime)
	lastMonthMap := map[string]uint32{}
	curMonthMap := map[string]uint32{}
	monthStateItemList, err := award_dao.MonthStateDao.ListByMonth(ctx, req.ProjectId, []uint32{lastMonth, curMonth})
	if err != nil {
		return nil, err
	}
	for _, monthStateItem := range monthStateItemList {
		if monthStateItem.Month == lastMonth {
			lastMonthMap[monthStateItem.MemberUserId] = monthStateItem.Point
		} else if monthStateItem.Month == curMonth {
			curMonthMap[monthStateItem.MemberUserId] = monthStateItem.Point
		}
	}
	//列出项目成员
	memberInfoList, err := api_common.ListMemberInfo(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	stateList := []*project_award_api.AwardState{}
	for _, memberInfo := range memberInfoList {
		stateList = append(stateList, &project_award_api.AwardState{
			MemberUserId:      memberInfo.MemberUserId,
			ProjectId:         req.ProjectId,
			MemberDisplayName: memberInfo.DisplayName,
			MemberLogoUri:     memberInfo.LogoUri,
			CurWeekPoint:      curWeekMap[memberInfo.MemberUserId],
			LastWeakPoint:     lastWeekMap[memberInfo.MemberUserId],
			CurMonthPoint:     curMonthMap[memberInfo.MemberUserId],
			LastMonthPoint:    lastMonthMap[memberInfo.MemberUserId],
		})
	}
	return &project_award_api.ListStateResponse{
		Code:      project_award_api.ListStateResponse_CODE_OK,
		StateList: stateList,
	}, nil
}

func (apiImpl *ProjectAwardApiImpl) ListRecord(ctx context.Context, req *project_award_api.ListRecordRequest) (*project_award_api.ListRecordResponse, error) {
	emptyList := []*project_award_api.AwardRecord{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_award_api.ListRecordResponse{
			Code:       project_award_api.ListRecordResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			RecordList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_award_api.ListRecordResponse{
			Code:       project_award_api.ListRecordResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			RecordList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_award_api.ListRecordResponse{
			Code:       project_award_api.ListRecordResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			RecordList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.MemberUserId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_award_api.ListRecordResponse{
			Code:       project_award_api.ListRecordResponse_CODE_NO_MEMBER,
			ErrMsg:     "目标成员不存在",
			RecordList: emptyList,
		}, nil
	}

	count, err := award_dao.AwardRecordDao.CountByMember(ctx, req.ProjectId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	recordItemList, err := award_dao.AwardRecordDao.ListByMember(ctx, req.ProjectId, req.MemberUserId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补全对应的标题
	issueIdList := []string{}
	for _, recordItem := range recordItemList {
		if recordItem.RelateType == uint32(project_award_api.AWARD_RELATE_TYPE_AWARD_RELATE_BUG) {
			issueIdList = append(issueIdList, recordItem.RelateId)
		} else if recordItem.RelateType == uint32(project_award_api.AWARD_RELATE_TYPE_AWARD_RELATE_TASK) {
			issueIdList = append(issueIdList, recordItem.RelateId)
		}
	}
	issueItemList, err := issue_dao.IssueDao.ListById(ctx, req.ProjectId, issueIdList)
	if err != nil {
		return nil, err
	}
	issueTitleMap := map[string]string{}
	for _, issueItem := range issueItemList {
		issueTitleMap[issueItem.IssueId] = issueItem.BasicInfo.Title
	}

	recordList := []*project_award_api.AwardRecord{}
	for _, recordItem := range recordItemList {
		record := recordItem.ToAwardRecord()
		if recordItem.RelateType == uint32(project_award_api.AWARD_RELATE_TYPE_AWARD_RELATE_BUG) {
			record.Title = issueTitleMap[record.RelateId]
		} else if recordItem.RelateType == uint32(project_award_api.AWARD_RELATE_TYPE_AWARD_RELATE_TASK) {
			record.Title = issueTitleMap[record.RelateId]
		}
		recordList = append(recordList, record)
	}

	return &project_award_api.ListRecordResponse{
		Code:       project_award_api.ListRecordResponse_CODE_OK,
		TotalCount: count,
		RecordList: recordList,
	}, nil
}
