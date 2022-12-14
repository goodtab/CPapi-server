package project_issue_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_award_api"
	"jihulab.com/linksaas/proto-gen-go/project_issue_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/award_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectIssueApiImpl) SetExecAward(ctx context.Context, req *project_issue_api.SetExecAwardRequest) (*project_issue_api.SetExecAwardResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_issue_api.SetExecAwardResponse{
			Code:   project_issue_api.SetExecAwardResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_issue_api.SetExecAwardResponse{
			Code:   project_issue_api.SetExecAwardResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_issue_api.SetExecAwardResponse{
			Code:   project_issue_api.SetExecAwardResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_issue_api.SetExecAwardResponse{
			Code:   project_issue_api.SetExecAwardResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_issue_api.SetExecAwardResponse{
			Code:   project_issue_api.SetExecAwardResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	issueItem, err := issue_dao.IssueDao.Get(ctx, req.ProjectId, req.IssueId)
	if err != nil {
		return &project_issue_api.SetExecAwardResponse{
			Code:   project_issue_api.SetExecAwardResponse_CODE_NO_ISSUE,
			ErrMsg: "工单不存在",
		}, nil
	}
	if issueItem.ExecAwardPoint == req.Point { //不用修改
		return &project_issue_api.SetExecAwardResponse{
			Code: project_issue_api.SetExecAwardResponse_CODE_OK,
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.IssueDao.SetExecAward(sessCtx, req.ProjectId, req.IssueId, req.Point, nowTime)
		if err != nil {
			return nil, err
		}
		newIssueItem, err := issue_dao.IssueDao.Get(sessCtx, req.ProjectId, req.IssueId)
		if err != nil {
			return nil, err
		}
		err = apiImpl.processAward(sessCtx, issueItem, newIssueItem, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_issue_api.SetExecAwardResponse{
			Code: project_issue_api.SetExecAwardResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_issue_api.SetExecAwardResponse), nil
}

func (apiImpl *ProjectIssueApiImpl) SetCheckAward(ctx context.Context, req *project_issue_api.SetCheckAwardRequest) (*project_issue_api.SetCheckAwardResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_issue_api.SetCheckAwardResponse{
			Code:   project_issue_api.SetCheckAwardResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_issue_api.SetCheckAwardResponse{
			Code:   project_issue_api.SetCheckAwardResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_issue_api.SetCheckAwardResponse{
			Code:   project_issue_api.SetCheckAwardResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_issue_api.SetCheckAwardResponse{
			Code:   project_issue_api.SetCheckAwardResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_issue_api.SetCheckAwardResponse{
			Code:   project_issue_api.SetCheckAwardResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	issueItem, err := issue_dao.IssueDao.Get(ctx, req.ProjectId, req.IssueId)
	if err != nil {
		return &project_issue_api.SetCheckAwardResponse{
			Code:   project_issue_api.SetCheckAwardResponse_CODE_NO_ISSUE,
			ErrMsg: "工单不存在",
		}, nil
	}

	if issueItem.CheckAwardPoint == req.Point {
		return &project_issue_api.SetCheckAwardResponse{
			Code: project_issue_api.SetCheckAwardResponse_CODE_OK,
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.IssueDao.SetCheckAward(sessCtx, req.ProjectId, req.IssueId, req.Point, nowTime)
		if err != nil {
			return nil, err
		}
		newIssueItem, err := issue_dao.IssueDao.Get(sessCtx, req.ProjectId, req.IssueId)
		if err != nil {
			return nil, err
		}
		err = apiImpl.processAward(sessCtx, issueItem, newIssueItem, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_issue_api.SetCheckAwardResponse{
			Code: project_issue_api.SetCheckAwardResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*project_issue_api.SetCheckAwardResponse), nil
}

func (apiImpl *ProjectIssueApiImpl) processAward(ctx mongo.SessionContext, oldIssue, newIssue *issue_dao.IssueInfoDbItem, nowTime int64) error {
	if newIssue != nil {
		if oldIssue.State == newIssue.State &&
			oldIssue.ExecUserId == newIssue.ExecUserId && oldIssue.ExecAwardPoint == newIssue.ExecAwardPoint &&
			oldIssue.CheckUserId == newIssue.CheckUserId && oldIssue.CheckAwardPoint == newIssue.CheckAwardPoint {
			return nil
		}
	}
	//撤回之前的奖励
	err := apiImpl.revokeAward(ctx, oldIssue)
	if err != nil {
		return err
	}
	//新增奖励
	if newIssue == nil {
		return nil
	}
	err = apiImpl.grantAward(ctx, newIssue, nowTime)
	return err
}

func (apiImpl *ProjectIssueApiImpl) revokeAward(ctx context.Context, issue *issue_dao.IssueInfoDbItem) error {
	if issue.ExecUserId != "" && issue.ExecAwardPoint > 0 {
		err := apiImpl.revokeMemberAward(ctx, issue, issue.ExecUserId)
		if err != nil {
			return err
		}
	}
	if issue.CheckUserId != "" && issue.CheckAwardPoint > 0 {
		err := apiImpl.revokeMemberAward(ctx, issue, issue.CheckUserId)
		if err != nil {
			return err
		}
	}
	return nil
}

func (apiImpl *ProjectIssueApiImpl) revokeMemberAward(ctx context.Context, issue *issue_dao.IssueInfoDbItem, memberUserId string) error {
	relateType := project_award_api.AWARD_RELATE_TYPE_AWARD_RELATE_TASK
	if issue.IssueType == int32(project_issue_api.ISSUE_TYPE_ISSUE_TYPE_BUG) {
		relateType = project_award_api.AWARD_RELATE_TYPE_AWARD_RELATE_BUG
	}
	exist, err := award_dao.AwardRecordDao.Exist(ctx, issue.ProjectId, memberUserId, uint32(relateType), issue.IssueId)
	if err != nil {
		return err
	}
	if !exist {
		return nil
	}
	recordItem, err := award_dao.AwardRecordDao.Get(ctx, issue.ProjectId, memberUserId, uint32(relateType), issue.IssueId)
	if err != nil {
		return err
	}
	removed, err := award_dao.AwardRecordDao.Remove(ctx, issue.ProjectId, memberUserId, uint32(relateType), issue.IssueId)
	if err != nil {
		return err
	}
	if !removed {
		return nil
	}
	//更新状态
	curMonth := utils.GetCurMonth(recordItem.TimeStamp)
	err = award_dao.MonthStateDao.DecPoint(ctx, issue.ProjectId, memberUserId, curMonth, recordItem.Point)
	if err != nil {
		return err
	}
	curWeek := utils.GetCurWeek(recordItem.TimeStamp)
	err = award_dao.WeekStateDao.DecPoint(ctx, issue.ProjectId, memberUserId, curWeek, recordItem.Point)
	if err != nil {
		return err
	}
	return nil
}

func (apiImpl *ProjectIssueApiImpl) grantAward(ctx context.Context, issue *issue_dao.IssueInfoDbItem, nowTime int64) error {
	if issue.State != int32(project_issue_api.ISSUE_STATE_ISSUE_STATE_CLOSE) {
		return nil
	}
	if issue.ExecUserId != "" && issue.ExecAwardPoint > 0 {
		err := apiImpl.grantMemberAward(ctx, issue, issue.ExecUserId, issue.ExecAwardPoint, nowTime)
		if err != nil {
			return err
		}
	}
	if issue.CheckUserId != "" && issue.CheckAwardPoint > 0 {
		err := apiImpl.grantMemberAward(ctx, issue, issue.CheckUserId, issue.CheckAwardPoint, nowTime)
		if err != nil {
			return err
		}
	}
	return nil
}

func (apiImpl *ProjectIssueApiImpl) grantMemberAward(ctx context.Context, issue *issue_dao.IssueInfoDbItem, memberUserId string, point uint32, nowTime int64) error {
	if point == 0 {
		return nil
	}
	relateType := project_award_api.AWARD_RELATE_TYPE_AWARD_RELATE_TASK
	if issue.IssueType == int32(project_issue_api.ISSUE_TYPE_ISSUE_TYPE_BUG) {
		relateType = project_award_api.AWARD_RELATE_TYPE_AWARD_RELATE_BUG
	}
	err := award_dao.AwardRecordDao.Insert(ctx, &award_dao.AwardRecordDbItem{
		ProjectId:    issue.ProjectId,
		MemberUserId: memberUserId,
		RelateType:   uint32(relateType),
		RelateId:     issue.IssueId,
		Point:        point,
		TimeStamp:    nowTime,
	})
	if err != nil {
		return err
	}

	//更新当月状态
	curMonth := utils.GetCurMonth(nowTime)
	exist, err := award_dao.MonthStateDao.Exist(ctx, issue.ProjectId, memberUserId, curMonth)
	if err != nil {
		return err
	}
	if !exist {
		err = award_dao.MonthStateDao.Insert(ctx, &award_dao.MonthStateDbItem{
			ProjectId:    issue.ProjectId,
			MemberUserId: memberUserId,
			Month:        curMonth,
			Point:        0,
		})
		if err != nil {
			return err
		}
	}
	err = award_dao.MonthStateDao.IncPoint(ctx, issue.ProjectId, memberUserId, curMonth, point)
	if err != nil {
		return err
	}
	//更新当周状态
	curWeek := utils.GetCurWeek(nowTime)
	exist, err = award_dao.WeekStateDao.Exist(ctx, issue.ProjectId, memberUserId, curWeek)
	if err != nil {
		return err
	}
	if !exist {
		err = award_dao.WeekStateDao.Insert(ctx, &award_dao.WeekStateDbItem{
			ProjectId:    issue.ProjectId,
			MemberUserId: memberUserId,
			Week:         curWeek,
			Point:        0,
		})
		if err != nil {
			return err
		}
	}
	err = award_dao.WeekStateDao.IncPoint(ctx, issue.ProjectId, memberUserId, curWeek, point)
	if err != nil {
		return err
	}

	return nil
}
