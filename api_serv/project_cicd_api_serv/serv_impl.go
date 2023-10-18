package project_cicd_api_serv

import (
	"context"
	"time"

	"github.com/dchest/uniuri"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/cicd_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectCiCdApiImpl struct {
	project_cicd_api.UnimplementedProjectCiCdApiServer
	remoteAddr string
}

func NewProjectCiCdApiImpl(remoteAddr string) *ProjectCiCdApiImpl {
	return &ProjectCiCdApiImpl{remoteAddr: remoteAddr}
}

func (apiImpl *ProjectCiCdApiImpl) ListRunner(ctx context.Context, req *project_cicd_api.ListRunnerRequest) (*project_cicd_api.ListRunnerResponse, error) {
	emptyList := []*project_cicd_api.ExecRunner{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.ListRunnerResponse{
			Code:       project_cicd_api.ListRunnerResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			RunnerList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.ListRunnerResponse{
			Code:       project_cicd_api.ListRunnerResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			RunnerList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.ListRunnerResponse{
			Code:       project_cicd_api.ListRunnerResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			RunnerList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	agentItemList, err := cicd_dao.RunnerDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	agentList := []*project_cicd_api.ExecRunner{}
	for _, agentItem := range agentItemList {
		agent := agentItem.ToExecRunner()
		exist, err := dao.CacheDao.ExistCiCdRunner(ctx, agentItem.RunnerId)
		if err != nil {
			return nil, err
		}
		agent.Online = exist
		agentList = append(agentList, agent)
	}

	return &project_cicd_api.ListRunnerResponse{
		Code:       project_cicd_api.ListRunnerResponse_CODE_OK,
		RunnerList: agentList,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) ListExecResult(ctx context.Context, req *project_cicd_api.ListExecResultRequest) (*project_cicd_api.ListExecResultResponse, error) {
	emptyList := []*project_cicd_api.ExecResult{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.ListExecResultResponse{
			Code:       project_cicd_api.ListExecResultResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			ResultList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.ListExecResultResponse{
			Code:       project_cicd_api.ListExecResultResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			ResultList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.ListExecResultResponse{
			Code:       project_cicd_api.ListExecResultResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			ResultList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count := uint32(0)
	var resultItemList []*cicd_dao.ExecResultDbItem
	if req.FilterByPipeLineId {
		count, err = cicd_dao.ExecResultDao.CountByPipeLine(ctx, req.ProjectId, req.PipeLineId)
		if err != nil {
			return nil, err
		}
		resultItemList, err = cicd_dao.ExecResultDao.ListByPipeLine(ctx, req.ProjectId, req.PipeLineId, int64(req.Offset), int64(req.Limit))
		if err != nil {
			return nil, err
		}
	} else {
		count, err = cicd_dao.ExecResultDao.CountByProject(ctx, req.ProjectId)
		if err != nil {
			return nil, err
		}
		resultItemList, err = cicd_dao.ExecResultDao.ListByProject(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
		if err != nil {
			return nil, err
		}
	}

	runnerIdList := []string{}
	pipeLineIdList := []string{}
	execUserIdList := []string{}
	for _, resultItem := range resultItemList {
		runnerIdList = append(runnerIdList, resultItem.RunnerId)
		pipeLineIdList = append(pipeLineIdList, resultItem.PipeLineId)
		execUserIdList = append(execUserIdList, resultItem.ExecUserId)
	}
	//补充runner信息
	runnerItemList, err := cicd_dao.RunnerDao.ListById(ctx, req.ProjectId, runnerIdList)
	if err != nil {
		return nil, err
	}
	runnerItemMap := map[string]*cicd_dao.ExecRunnerDbItem{}
	for _, runnerItem := range runnerItemList {
		runnerItemMap[runnerItem.RunnerId] = runnerItem
	}
	//补充pipeLine信息
	pipeLineItemList, err := cicd_dao.PipeLineIndexDao.ListById(ctx, req.ProjectId, pipeLineIdList)
	if err != nil {
		return nil, err
	}
	pipeLineItemMap := map[string]*cicd_dao.PipeLineIndexDbItem{}
	for _, pipeLineItem := range pipeLineItemList {
		pipeLineItemMap[pipeLineItem.PipeLineId] = pipeLineItem
	}
	//补充用户信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, execUserIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//生成结果
	resultList := []*project_cicd_api.ExecResult{}
	for _, resultItem := range resultItemList {
		result := resultItem.ToExecResult()
		runnerItem, ok := runnerItemMap[resultItem.RunnerId]
		if ok {
			result.RunnerServAddr = runnerItem.ServAddr
			result.RunnerPlatForm = project_cicd_api.PLATFORM_TYPE(runnerItem.PlatFormType)
			result.RunnerHostname = runnerItem.Hostname
		}
		pipeLineItem, ok := pipeLineItemMap[resultItem.PipeLineId]
		if ok {
			result.PipeLineName = pipeLineItem.PipeLineName
		}
		userItem, ok := userItemMap[resultItem.ExecUserId]
		if ok {
			result.ExecDisplayName = userItem.BasicInfo.DisplayName
			result.ExecLogoUri = userItem.BasicInfo.LogoUri
		}
		resultList = append(resultList, result)
	}

	return &project_cicd_api.ListExecResultResponse{
		Code:       project_cicd_api.ListExecResultResponse_CODE_OK,
		TotalCount: count,
		ResultList: resultList,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) GetExecResult(ctx context.Context, req *project_cicd_api.GetExecResultRequest) (*project_cicd_api.GetExecResultResponse, error) {
	emptyResult := &project_cicd_api.ExecResult{
		ParamList: []*project_cicd_api.ExecParam{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.GetExecResultResponse{
			Code:   project_cicd_api.GetExecResultResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Result: emptyResult,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.GetExecResultResponse{
			Code:   project_cicd_api.GetExecResultResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Result: emptyResult,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.GetExecResultResponse{
			Code:   project_cicd_api.GetExecResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Result: emptyResult,
		}, nil
	} else if err != nil {
		return nil, err
	}

	execResultItem, err := cicd_dao.ExecResultDao.Get(ctx, req.ExecId, req.ProjectId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.GetExecResultResponse{
			Code:   project_cicd_api.GetExecResultResponse_CODE_NO_EXEC,
			ErrMsg: "运行结果不存在",
			Result: emptyResult,
		}, nil
	}
	pipeLineItem, err := cicd_dao.PipeLineIndexDao.Get(ctx, req.ProjectId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.GetExecResultResponse{
			Code:   project_cicd_api.GetExecResultResponse_CODE_NO_PIPELINE,
			ErrMsg: "流水线不存在",
			Result: emptyResult,
		}, nil
	}
	runnerItem, err := cicd_dao.RunnerDao.Get(ctx, req.ProjectId, execResultItem.RunnerId)
	if err != nil {
		return nil, err
	}
	userItem, err := user_dao.UserInfoDao.Get(ctx, execResultItem.ExecUserId)
	if err != nil {
		return nil, err
	}
	result := execResultItem.ToExecResult()
	result.RunnerServAddr = runnerItem.ServAddr
	result.RunnerPlatForm = project_cicd_api.PLATFORM_TYPE(runnerItem.PlatFormType)
	result.RunnerHostname = runnerItem.Hostname
	result.PipeLineName = pipeLineItem.PipeLineName
	result.ExecDisplayName = userItem.BasicInfo.DisplayName
	result.ExecLogoUri = userItem.BasicInfo.LogoUri

	return &project_cicd_api.GetExecResultResponse{
		Code:   project_cicd_api.GetExecResultResponse_CODE_OK,
		Result: result,
	}, nil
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
	sign := utils.GenCiCdRunnerSign(req.ReqAction, radomStr, tokenItem.Token, nowTime)

	return &project_cicd_api.CalcReqSignResponse{
		Code:      project_cicd_api.CalcReqSignResponse_CODE_OK,
		RandomStr: radomStr,
		TimeStamp: nowTime,
		Sign:      sign,
	}, nil
}
