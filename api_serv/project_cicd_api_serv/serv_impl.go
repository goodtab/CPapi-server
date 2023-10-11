package project_cicd_api_serv

import (
	"context"
	"time"

	"github.com/dchest/uniuri"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/cicd_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectCiCdApiImpl struct {
	project_cicd_api.UnimplementedProjectCiCdApiServer
}

func (apiImpl *ProjectCiCdApiImpl) ListAgent(ctx context.Context, req *project_cicd_api.ListAgentRequest) (*project_cicd_api.ListAgentResponse, error) {
	emptyList := []*project_cicd_api.ExecAgent{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.ListAgentResponse{
			Code:      project_cicd_api.ListAgentResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			AgentList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.ListAgentResponse{
			Code:      project_cicd_api.ListAgentResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			AgentList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.ListAgentResponse{
			Code:      project_cicd_api.ListAgentResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			AgentList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	agentItemList, err := cicd_dao.AgentDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	agentList := []*project_cicd_api.ExecAgent{}
	for _, agentItem := range agentItemList {
		agent := agentItem.ToExecAgent()
		exist, err := dao.CacheDao.ExistCiCdAgent(ctx, agentItem.AgentId)
		if err != nil {
			return nil, err
		}
		agent.Online = exist
		agentList = append(agentList, agent)
	}

	return &project_cicd_api.ListAgentResponse{
		Code:      project_cicd_api.ListAgentResponse_CODE_OK,
		AgentList: agentList,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) ListExecResult(ctx context.Context, req *project_cicd_api.ListExecResultRequest) (*project_cicd_api.ListExecResultResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *ProjectCiCdApiImpl) CalcReqSign(ctx context.Context, req *project_cicd_api.CalcReqSignRequest) (*project_cicd_api.CalcReqSignResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.CalcReqSignResponse{
			Code:   project_cicd_api.CalcReqSignResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.CalcReqSignResponse{
			Code:   project_cicd_api.CalcReqSignResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.CalcReqSignResponse{
			Code:   project_cicd_api.CalcReqSignResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	tokenItem, err := cicd_dao.TokenDao.Get(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}

	radomStr := uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	nowTime := time.Now().UnixNano() / 1e6
	sign := utils.GenCiCdAgentSign(radomStr, tokenItem.Token, nowTime)

	return &project_cicd_api.CalcReqSignResponse{
		Code:      project_cicd_api.CalcReqSignResponse_CODE_OK,
		RandomStr: radomStr,
		TimeStamp: nowTime,
		Sign:      sign,
	}, nil
}
