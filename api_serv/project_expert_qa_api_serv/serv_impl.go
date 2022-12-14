package project_expert_qa_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_expert_qa_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/expert_qa_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectExpertQaApiImpl struct {
	project_expert_qa_api.UnimplementedProjectExpertQaApiServer
}

func (apiImpl *ProjectExpertQaApiImpl) GetMyStatus(ctx context.Context, req *project_expert_qa_api.GetMyStatusRequest) (*project_expert_qa_api.GetMyStatusResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.GetMyStatusResponse{
			Code:   project_expert_qa_api.GetMyStatusResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.GetMyStatusResponse{
			Code:   project_expert_qa_api.GetMyStatusResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.GetMyStatusResponse{
			Code:   project_expert_qa_api.GetMyStatusResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	statusItem, err := expert_qa_dao.MemberStatusDao.Get(ctx, req.ProjectId, sessionItem.UserId)
	if err != nil {
		return &project_expert_qa_api.GetMyStatusResponse{
			Code: project_expert_qa_api.GetMyStatusResponse_CODE_OK,
		}, nil
	}
	return &project_expert_qa_api.GetMyStatusResponse{
		Code:            project_expert_qa_api.GetMyStatusResponse_CODE_OK,
		NeedAnswerCount: statusItem.NeedAnswerCount,
	}, nil
}

func (apiImpl *ProjectExpertQaApiImpl) ClearNeedAnswerCount(ctx context.Context, req *project_expert_qa_api.ClearNeedAnswerCountRequest) (*project_expert_qa_api.ClearNeedAnswerCountResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_expert_qa_api.ClearNeedAnswerCountResponse{
			Code:   project_expert_qa_api.ClearNeedAnswerCountResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_expert_qa_api.ClearNeedAnswerCountResponse{
			Code:   project_expert_qa_api.ClearNeedAnswerCountResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_expert_qa_api.ClearNeedAnswerCountResponse{
			Code:   project_expert_qa_api.ClearNeedAnswerCountResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = expert_qa_dao.MemberStatusDao.ClearNeedAnswerCount(sessCtx, req.ProjectId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_expert_qa_api.ClearNeedAnswerCountResponse{
			Code: project_expert_qa_api.ClearNeedAnswerCountResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_expert_qa_api.ClearNeedAnswerCountResponse), nil
}
