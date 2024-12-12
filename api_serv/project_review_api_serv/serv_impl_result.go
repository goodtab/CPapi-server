//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_review_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/api_common"
	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_review_dao"
	"atomgit.com/openlinksaas-org/api-server/utils"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/notices/notices_project"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_review_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *ProjectReviewApiImpl) AddResult(ctx context.Context, req *project_review_api.AddResultRequest) (*project_review_api.AddResultResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_review_api.AddResultResponse{
			Code:   project_review_api.AddResultResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_review_api.AddResultResponse{
			Code:   project_review_api.AddResultResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_review_api.AddResultResponse{
			Code:   project_review_api.AddResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_review_api.AddResultResponse{
			Code:   project_review_api.AddResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_review_api.AddResultResponse{
			Code:   project_review_api.AddResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := project_review_dao.ReviewDao.Exist(ctx, req.ProjectId, req.ReviewId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_review_api.AddResultResponse{
			Code:   project_review_api.AddResultResponse_CODE_NO_REVIEW,
			ErrMsg: "复盘记录",
		}, nil
	}

	resultId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_review_dao.ResultDao.Insert(sessCtx, &project_review_dao.ReviewResultItemDbItem{
			ResultId:  resultId,
			ProjectId: req.ProjectId,
			ReviewId:  req.ReviewId,
			Content:   req.Content,
			TimeStamp: nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_review_api.AddResultResponse{
			Code:     project_review_api.AddResultResponse_CODE_OK,
			ResultId: resultId,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_project.UpdateReviewNotice{
		ProjectId: req.ProjectId,
		ReviewId:  req.ReviewId,
	})
	return ret.(*project_review_api.AddResultResponse), nil
}

func (apiImpl *ProjectReviewApiImpl) RemoveResult(ctx context.Context, req *project_review_api.RemoveResultRequest) (*project_review_api.RemoveResultResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_review_api.RemoveResultResponse{
			Code:   project_review_api.RemoveResultResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_review_api.RemoveResultResponse{
			Code:   project_review_api.RemoveResultResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_review_api.RemoveResultResponse{
			Code:   project_review_api.RemoveResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_review_api.RemoveResultResponse{
			Code:   project_review_api.RemoveResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_review_api.RemoveResultResponse{
			Code:   project_review_api.RemoveResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := project_review_dao.ReviewDao.Exist(ctx, req.ProjectId, req.ReviewId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_review_api.RemoveResultResponse{
			Code:   project_review_api.RemoveResultResponse_CODE_NO_REVIEW,
			ErrMsg: "复盘记录不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_review_dao.ResultDao.Remove(sessCtx, req.ProjectId, req.ReviewId, req.ResultId)
		if err != nil {
			return nil, err
		}
		return &project_review_api.RemoveResultResponse{
			Code: project_review_api.RemoveResultResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_project.UpdateReviewNotice{
		ProjectId: req.ProjectId,
		ReviewId:  req.ReviewId,
	})
	return ret.(*project_review_api.RemoveResultResponse), nil
}

func (apiImpl *ProjectReviewApiImpl) UpdateResult(ctx context.Context, req *project_review_api.UpdateResultRequest) (*project_review_api.UpdateResultResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_review_api.UpdateResultResponse{
			Code:   project_review_api.UpdateResultResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_review_api.UpdateResultResponse{
			Code:   project_review_api.UpdateResultResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_review_api.UpdateResultResponse{
			Code:   project_review_api.UpdateResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_review_api.UpdateResultResponse{
			Code:   project_review_api.UpdateResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_review_api.UpdateResultResponse{
			Code:   project_review_api.UpdateResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := project_review_dao.ReviewDao.Exist(ctx, req.ProjectId, req.ReviewId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_review_api.UpdateResultResponse{
			Code:   project_review_api.UpdateResultResponse_CODE_NO_REVIEW,
			ErrMsg: "复盘记录不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_review_dao.ResultDao.Update(sessCtx, req.ProjectId, req.ReviewId, req.ResultId, req.Content)
		if err != nil {
			return nil, err
		}
		return &project_review_api.UpdateResultResponse{
			Code: project_review_api.UpdateResultResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_project.UpdateReviewNotice{
		ProjectId: req.ProjectId,
		ReviewId:  req.ReviewId,
	})
	return ret.(*project_review_api.UpdateResultResponse), nil
}
