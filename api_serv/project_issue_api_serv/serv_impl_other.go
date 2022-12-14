package project_issue_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_issue"
	"jihulab.com/linksaas/proto-gen-go/project_issue_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectIssueApiImpl) ListAttrValue(ctx context.Context, req *project_issue_api.ListAttrValueRequest) (*project_issue_api.ListAttrValueResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_issue_api.ListAttrValueResponse{
			Code:   project_issue_api.ListAttrValueResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_issue_api.ListAttrValueResponse{
			Code:   project_issue_api.ListAttrValueResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_issue_api.ListAttrValueResponse{
			Code:   project_issue_api.ListAttrValueResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	valueList, err := issue_dao.IssueDao.Distinct(ctx, req.ProjectId, req.AttrKey)
	if err != nil {
		return nil, err
	}
	return &project_issue_api.ListAttrValueResponse{
		Code:      project_issue_api.ListAttrValueResponse_CODE_OK,
		ValueList: valueList,
	}, nil
}

func (apiImpl *ProjectIssueApiImpl) LinkSprit(ctx context.Context, req *project_issue_api.LinkSpritRequest) (*project_issue_api.LinkSpritResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_issue_api.LinkSpritResponse{
			Code:   project_issue_api.LinkSpritResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_issue_api.LinkSpritResponse{
			Code:   project_issue_api.LinkSpritResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_issue_api.LinkSpritResponse{
			Code:   project_issue_api.LinkSpritResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//只有管理员可以进行迭代关联
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_issue_api.LinkSpritResponse{
			Code:   project_issue_api.LinkSpritResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	issueItem, err := issue_dao.IssueDao.Get(ctx, req.ProjectId, req.IssueId)
	if err != nil {
		return &project_issue_api.LinkSpritResponse{
			Code:   project_issue_api.LinkSpritResponse_CODE_NO_ISSUE,
			ErrMsg: "工单不存在",
		}, nil
	}
	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_issue_api.LinkSpritResponse{
			Code:   project_issue_api.LinkSpritResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.IssueDao.SetSprit(sessCtx, req.ProjectId, req.IssueId, req.SpritId, spritItem.CreateTime, nowTime)
		if err != nil {
			return nil, err
		}
		if issueItem.IssueType == int32(project_issue_api.ISSUE_TYPE_ISSUE_TYPE_TASK) {
			err = issue_dao.SpritStateDao.MarkTaskCountDirty(sessCtx, req.SpritId)
			if err != nil {
				return nil, err
			}
		} else if issueItem.IssueType == int32(project_issue_api.ISSUE_TYPE_ISSUE_TYPE_BUG) {
			err = issue_dao.SpritStateDao.MarkBugCountDirty(sessCtx, req.SpritId)
			if err != nil {
				return nil, err
			}
		}
		return &project_issue_api.LinkSpritResponse{
			Code: project_issue_api.LinkSpritResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addLinkSpritEvent(sessionItem, req, projectItem, issueItem, spritItem)

	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_issue.UpdateIssueNotice{
		ProjectId: req.ProjectId,
		IssueId:   req.IssueId,
	})
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_issue.SetSpritNotice{
		ProjectId:  req.ProjectId,
		IssueId:    req.IssueId,
		OldSpritId: issueItem.SpritId,
		NewSpritId: req.SpritId,
	})
	return ret.(*project_issue_api.LinkSpritResponse), nil
}

func (apiImpl *ProjectIssueApiImpl) CancelLinkSprit(ctx context.Context, req *project_issue_api.CancelLinkSpritRequest) (*project_issue_api.CancelLinkSpritResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_issue_api.CancelLinkSpritResponse{
			Code:   project_issue_api.CancelLinkSpritResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_issue_api.CancelLinkSpritResponse{
			Code:   project_issue_api.CancelLinkSpritResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_issue_api.CancelLinkSpritResponse{
			Code:   project_issue_api.CancelLinkSpritResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//只有管理员可以进行取消迭代关联
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_issue_api.CancelLinkSpritResponse{
			Code:   project_issue_api.CancelLinkSpritResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	issueItem, err := issue_dao.IssueDao.Get(ctx, req.ProjectId, req.IssueId)
	if err != nil {
		return &project_issue_api.CancelLinkSpritResponse{
			Code:   project_issue_api.CancelLinkSpritResponse_CODE_NO_ISSUE,
			ErrMsg: "工单不存在",
		}, nil
	}
	if issueItem.SpritId == "" {
		return &project_issue_api.CancelLinkSpritResponse{
			Code: project_issue_api.CancelLinkSpritResponse_CODE_OK,
		}, nil
	}
	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, issueItem.SpritId)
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
		err = issue_dao.IssueDao.SetSprit(sessCtx, req.ProjectId, req.IssueId, "", 0, nowTime)
		if err != nil {
			return nil, err
		}
		if issueItem.IssueType == int32(project_issue_api.ISSUE_TYPE_ISSUE_TYPE_TASK) {
			err = issue_dao.SpritStateDao.MarkTaskCountDirty(sessCtx, spritItem.SpritId)
			if err != nil {
				return nil, err
			}
		} else if issueItem.IssueType == int32(project_issue_api.ISSUE_TYPE_ISSUE_TYPE_BUG) {
			err = issue_dao.SpritStateDao.MarkBugCountDirty(sessCtx, spritItem.SpritId)
			if err != nil {
				return nil, err
			}
		}
		return &project_issue_api.CancelLinkSpritResponse{
			Code: project_issue_api.CancelLinkSpritResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCancelLinkSpritEvent(sessionItem, projectItem, issueItem, spritItem)

	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_issue.UpdateIssueNotice{
		ProjectId: req.ProjectId,
		IssueId:   req.IssueId,
	})
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_issue.SetSpritNotice{
		ProjectId:  req.ProjectId,
		IssueId:    req.IssueId,
		OldSpritId: issueItem.SpritId,
		NewSpritId: "",
	})
	return ret.(*project_issue_api.CancelLinkSpritResponse), nil
}
