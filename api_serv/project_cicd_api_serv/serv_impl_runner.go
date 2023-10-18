package project_cicd_api_serv

import (
	"context"
	"io"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/cicd_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/utils"
	"jihulab.com/linksaas/server/extension-proto-gen-go/extension_fs_api"
)

func (apiImpl *ProjectCiCdApiImpl) GetCurTimeByRunner(ctx context.Context, req *project_cicd_api.GetCurTimeByRunnerRequest) (*project_cicd_api.GetCurTimeByRunnerResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6

	//检查随机字符串是否重复
	runnerCacheItem, ok := dao.CacheDao.GetCiCdRunner(ctx, req.RunnerId)
	if !ok {
		runnerCacheItem = &dao.CiCdRunnerDbItem{
			RunnerId:      req.RunnerId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range runnerCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &project_cicd_api.GetCurTimeByRunnerResponse{
			Code:   project_cicd_api.GetCurTimeByRunnerResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//更新状态
	if len(runnerCacheItem.RandomStrList) > 20 {
		runnerCacheItem.RandomStrList = runnerCacheItem.RandomStrList[len(runnerCacheItem.RandomStrList)-20:]
	}
	runnerCacheItem.RandomStrList = append(runnerCacheItem.RandomStrList, req.RandomStr)
	err := dao.CacheDao.SetCiCdRunner(ctx, runnerCacheItem)
	if err != nil {
		return nil, err
	}

	tokenItem, err := cicd_dao.TokenDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_cicd_api.GetCurTimeByRunnerResponse{
			Code:   project_cicd_api.GetCurTimeByRunnerResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}

	sign := utils.GenCiCdRunnerSign(project_cicd_api.REQ_ACTION_REQ_ACTION_RUNNER, req.RandomStr, tokenItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &project_cicd_api.GetCurTimeByRunnerResponse{
			Code:   project_cicd_api.GetCurTimeByRunnerResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}

	return &project_cicd_api.GetCurTimeByRunnerResponse{
		Code:      project_cicd_api.GetCurTimeByRunnerResponse_CODE_OK,
		TimeStamp: nowTime,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) KeepAliveByRunner(ctx context.Context, req *project_cicd_api.KeepAliveByRunnerRequest) (*project_cicd_api.KeepAliveByRunnerResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &project_cicd_api.KeepAliveByRunnerResponse{
			Code:   project_cicd_api.KeepAliveByRunnerResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检查随机字符串是否重复
	runnerCacheItem, ok := dao.CacheDao.GetCiCdRunner(ctx, req.RunnerId)
	if !ok {
		runnerCacheItem = &dao.CiCdRunnerDbItem{
			RunnerId:      req.RunnerId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range runnerCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &project_cicd_api.KeepAliveByRunnerResponse{
			Code:   project_cicd_api.KeepAliveByRunnerResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//更新状态
	if len(runnerCacheItem.RandomStrList) > 20 {
		runnerCacheItem.RandomStrList = runnerCacheItem.RandomStrList[len(runnerCacheItem.RandomStrList)-20:]
	}
	runnerCacheItem.RandomStrList = append(runnerCacheItem.RandomStrList, req.RandomStr)
	err := dao.CacheDao.SetCiCdRunner(ctx, runnerCacheItem)
	if err != nil {
		return nil, err
	}

	tokenItem, err := cicd_dao.TokenDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_cicd_api.KeepAliveByRunnerResponse{
			Code:   project_cicd_api.KeepAliveByRunnerResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}

	sign := utils.GenCiCdRunnerSign(project_cicd_api.REQ_ACTION_REQ_ACTION_RUNNER, req.RandomStr, tokenItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &project_cicd_api.KeepAliveByRunnerResponse{
			Code:   project_cicd_api.KeepAliveByRunnerResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}

	runnerItem, err := cicd_dao.RunnerDao.Get(ctx, req.ProjectId, req.RunnerId)
	if err != nil {
		err = cicd_dao.RunnerDao.Insert(ctx, &cicd_dao.ExecRunnerDbItem{
			RunnerId:     req.RunnerId,
			ProjectId:    req.ProjectId,
			Hostname:     req.Hostname,
			ServAddr:     req.ServAddr,
			PlatFormType: uint32(req.PlatFormType),
			TimeStamp:    nowTime,
		})
		if err != nil {
			return nil, err
		}
	} else {
		if runnerItem.ServAddr != req.ServAddr || runnerItem.Hostname != req.Hostname || runnerItem.PlatFormType == uint32(req.PlatFormType) {
			err = cicd_dao.RunnerDao.Update(ctx, req.ProjectId, req.RunnerId, req.Hostname, req.ServAddr, uint32(req.PlatFormType))
			if err != nil {
				return nil, err
			}
		}
	}
	return &project_cicd_api.KeepAliveByRunnerResponse{
		Code: project_cicd_api.KeepAliveByRunnerResponse_CODE_OK,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) GetCredentialByRunner(ctx context.Context, req *project_cicd_api.GetCredentialByRunnerRequest) (*project_cicd_api.GetCredentialByRunnerResponse, error) {
	emptyCred := &project_cicd_api.Credential{
		CredentialType: project_cicd_api.CREDENTIAL_TYPE_CREDENTIAL_TYPE_PASSWORD,
		Cred: &project_cicd_api.Credential_PasswordCred{
			PasswordCred: &project_cicd_api.PasswordCredential{},
		},
	}

	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &project_cicd_api.GetCredentialByRunnerResponse{
			Code:   project_cicd_api.GetCredentialByRunnerResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
			Cred:   emptyCred,
		}, nil
	}
	//检查随机字符串是否重复
	runnerCacheItem, ok := dao.CacheDao.GetCiCdRunner(ctx, req.RunnerId)
	if !ok {
		runnerCacheItem = &dao.CiCdRunnerDbItem{
			RunnerId:      req.RunnerId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range runnerCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &project_cicd_api.GetCredentialByRunnerResponse{
			Code:   project_cicd_api.GetCredentialByRunnerResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
			Cred:   emptyCred,
		}, nil
	}
	//更新状态
	if len(runnerCacheItem.RandomStrList) > 20 {
		runnerCacheItem.RandomStrList = runnerCacheItem.RandomStrList[len(runnerCacheItem.RandomStrList)-20:]
	}
	runnerCacheItem.RandomStrList = append(runnerCacheItem.RandomStrList, req.RandomStr)
	err := dao.CacheDao.SetCiCdRunner(ctx, runnerCacheItem)
	if err != nil {
		return nil, err
	}

	tokenItem, err := cicd_dao.TokenDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_cicd_api.GetCredentialByRunnerResponse{
			Code:   project_cicd_api.GetCredentialByRunnerResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Cred:   emptyCred,
		}, nil
	}

	sign := utils.GenCiCdRunnerSign(project_cicd_api.REQ_ACTION_REQ_ACTION_RUNNER, req.RandomStr, tokenItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &project_cicd_api.GetCredentialByRunnerResponse{
			Code:   project_cicd_api.GetCredentialByRunnerResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
			Cred:   emptyCred,
		}, nil
	}

	credItem, err := cicd_dao.CredDao.Get(ctx, req.ProjectId, req.CredentialId)
	if err != nil {
		return &project_cicd_api.GetCredentialByRunnerResponse{
			Code:   project_cicd_api.GetCredentialByRunnerResponse_CODE_NO_CREDENTIAL,
			ErrMsg: "登录凭证不存在",
			Cred:   emptyCred,
		}, nil
	}

	return &project_cicd_api.GetCredentialByRunnerResponse{
		Code: project_cicd_api.GetCredentialByRunnerResponse_CODE_OK,
		Cred: credItem.ToCredential(),
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) GetPipeLineByRunner(ctx context.Context, req *project_cicd_api.GetPipeLineByRunnerRequest) (*project_cicd_api.GetPipeLineByRunnerResponse, error) {
	emptyPipeLine := &project_cicd_api.PipeLine{
		GitsourceJob: &project_cicd_api.GitsourceJob{
			Position: &project_cicd_api.Position{},
		},
		ExecJobList: []*project_cicd_api.ExecJob{},
		PipeLinePerm: &project_cicd_api.PipeLinePerm{
			ExtraUpdateUserIdList: []string{},
			ExtraExecUserIdList:   []string{},
		},
	}

	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &project_cicd_api.GetPipeLineByRunnerResponse{
			Code:     project_cicd_api.GetPipeLineByRunnerResponse_CODE_TOO_OLD_TIME,
			ErrMsg:   "时间戳相差一分钟以上",
			PipeLine: emptyPipeLine,
		}, nil
	}
	//检查随机字符串是否重复
	runnerCacheItem, ok := dao.CacheDao.GetCiCdRunner(ctx, req.RunnerId)
	if !ok {
		runnerCacheItem = &dao.CiCdRunnerDbItem{
			RunnerId:      req.RunnerId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range runnerCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &project_cicd_api.GetPipeLineByRunnerResponse{
			Code:     project_cicd_api.GetPipeLineByRunnerResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg:   "随机字符串出现重复",
			PipeLine: emptyPipeLine,
		}, nil
	}
	//更新状态
	if len(runnerCacheItem.RandomStrList) > 20 {
		runnerCacheItem.RandomStrList = runnerCacheItem.RandomStrList[len(runnerCacheItem.RandomStrList)-20:]
	}
	runnerCacheItem.RandomStrList = append(runnerCacheItem.RandomStrList, req.RandomStr)
	err := dao.CacheDao.SetCiCdRunner(ctx, runnerCacheItem)
	if err != nil {
		return nil, err
	}

	tokenItem, err := cicd_dao.TokenDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_cicd_api.GetPipeLineByRunnerResponse{
			Code:     project_cicd_api.GetPipeLineByRunnerResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			PipeLine: emptyPipeLine,
		}, nil
	}

	sign := utils.GenCiCdRunnerSign(project_cicd_api.REQ_ACTION_REQ_ACTION_RUNNER, req.RandomStr, tokenItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &project_cicd_api.GetPipeLineByRunnerResponse{
			Code:     project_cicd_api.GetPipeLineByRunnerResponse_CODE_WRONG_SIGN,
			ErrMsg:   "签名错误",
			PipeLine: emptyPipeLine,
		}, nil
	}

	indexItem, err := cicd_dao.PipeLineIndexDao.Get(ctx, req.PipeLineId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.GetPipeLineByRunnerResponse{
			Code:     project_cicd_api.GetPipeLineByRunnerResponse_CODE_NO_PIPELINE,
			ErrMsg:   "流水线不存在",
			PipeLine: emptyPipeLine,
		}, nil
	}
	dataItem, err := cicd_dao.PipeLineDataDao.Get(ctx, &cicd_dao.PipeLineIdWithTime{
		PipeLineId: req.PipeLineId,
		UpdateTime: req.PipeLineTime,
	})
	if err != nil {
		return &project_cicd_api.GetPipeLineByRunnerResponse{
			Code:     project_cicd_api.GetPipeLineByRunnerResponse_CODE_NO_PIPELINE,
			ErrMsg:   "流水线不存在",
			PipeLine: emptyPipeLine,
		}, nil
	}

	return &project_cicd_api.GetPipeLineByRunnerResponse{
		Code:     project_cicd_api.GetPipeLineByRunnerResponse_CODE_OK,
		PipeLine: dataItem.ToPipeLine(indexItem),
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) StartExecByRunner(ctx context.Context, req *project_cicd_api.StartExecByRunnerRequest) (*project_cicd_api.StartExecByRunnerResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &project_cicd_api.StartExecByRunnerResponse{
			Code:   project_cicd_api.StartExecByRunnerResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检查随机字符串是否重复
	runnerCacheItem, ok := dao.CacheDao.GetCiCdRunner(ctx, req.RunnerId)
	if !ok {
		runnerCacheItem = &dao.CiCdRunnerDbItem{
			RunnerId:      req.RunnerId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range runnerCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &project_cicd_api.StartExecByRunnerResponse{
			Code:   project_cicd_api.StartExecByRunnerResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//更新状态
	if len(runnerCacheItem.RandomStrList) > 20 {
		runnerCacheItem.RandomStrList = runnerCacheItem.RandomStrList[len(runnerCacheItem.RandomStrList)-20:]
	}
	runnerCacheItem.RandomStrList = append(runnerCacheItem.RandomStrList, req.RandomStr)
	err := dao.CacheDao.SetCiCdRunner(ctx, runnerCacheItem)
	if err != nil {
		return nil, err
	}

	tokenItem, err := cicd_dao.TokenDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_cicd_api.StartExecByRunnerResponse{
			Code:   project_cicd_api.StartExecByRunnerResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}

	sign := utils.GenCiCdRunnerSign(project_cicd_api.REQ_ACTION_REQ_ACTION_RUNNER, req.RandomStr, tokenItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &project_cicd_api.StartExecByRunnerResponse{
			Code:   project_cicd_api.StartExecByRunnerResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}

	exist, err := cicd_dao.PipeLineDataDao.Exist(ctx, &cicd_dao.PipeLineIdWithTime{
		PipeLineId: req.PipeLineId,
		UpdateTime: req.PipeLineTime,
	})
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_cicd_api.StartExecByRunnerResponse{
			Code:   project_cicd_api.StartExecByRunnerResponse_CODE_NO_PIPELINE,
			ErrMsg: "流水线不存在",
		}, nil
	}
	exist, err = cicd_dao.ExecResultDao.Exist(ctx, req.ExecId, req.ProjectId, req.PipeLineId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_cicd_api.StartExecByRunnerResponse{
			Code:   project_cicd_api.StartExecByRunnerResponse_CODE_EXEC_EXIST,
			ErrMsg: "运行结果已存在",
		}, nil
	}

	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, req.ExecUserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.StartExecByRunnerResponse{
			Code:   project_cicd_api.StartExecByRunnerResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.StartExecByRunnerResponse{
			Code:   project_cicd_api.StartExecByRunnerResponse_CODE_WRONG_USER,
			ErrMsg: "用户不存在",
		}, nil
	} else if err != nil {
		return nil, err
	}
	hasPerm := false
	if projectItem.OwnerUserId == req.ExecUserId || roleItem.BasicInfo.Admin {
		hasPerm = true
	}
	if !hasPerm {
		indexItem, err := cicd_dao.PipeLineIndexDao.Get(ctx, req.ProjectId, req.PipeLineId)
		if err != nil {
			return &project_cicd_api.StartExecByRunnerResponse{
				Code:   project_cicd_api.StartExecByRunnerResponse_CODE_NO_PIPELINE,
				ErrMsg: "流水线不存在",
			}, nil
		}
		if indexItem.PipeLinePerm.ExecForAll {
			hasPerm = true
		}
		for _, userId := range indexItem.PipeLinePerm.ExtraExecUserIdList {
			if userId == req.ExecUserId {
				hasPerm = true
			}
		}
	}
	if !hasPerm {
		return &project_cicd_api.StartExecByRunnerResponse{
			Code:   project_cicd_api.StartExecByRunnerResponse_CODE_NO_PERMISSION,
			ErrMsg: "用户没有执行权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		paramList := []cicd_dao.ExecParamDbItem{}
		for _, param := range req.ParamList {
			paramList = append(paramList, cicd_dao.ExecParamDbItem{
				Name:  param.Name,
				Value: param.Value,
			})
		}
		err = cicd_dao.ExecResultDao.Insert(sessCtx, &cicd_dao.ExecResultDbItem{
			ExecId:        req.ExecId,
			ProjectId:     req.ProjectId,
			PipeLineId:    req.PipeLineId,
			PipeLineTime:  req.PipeLineTime,
			RunnerId:      req.RunnerId,
			Success:       false,
			ExecStartTime: nowTime,
			ExecStopTime:  0,
			ExecUserId:    req.ExecUserId,
			ParamList:     paramList,
			GitRefType:    uint32(req.GitRefType),
			GitRefName:    req.GitRefName,
		})
		if err != nil {
			return nil, err
		}
		err = cicd_dao.PipeLineDataDao.IncExecCount(sessCtx, &cicd_dao.PipeLineIdWithTime{
			PipeLineId: req.PipeLineId,
			UpdateTime: req.PipeLineTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_cicd_api.StartExecByRunnerResponse{
			Code: project_cicd_api.StartExecByRunnerResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_cicd_api.StartExecByRunnerResponse), nil
}

func (apiImpl *ProjectCiCdApiImpl) StopExecByRunner(ctx context.Context, req *project_cicd_api.StopExecByRunnerRequest) (*project_cicd_api.StopExecByRunnerResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &project_cicd_api.StopExecByRunnerResponse{
			Code:   project_cicd_api.StopExecByRunnerResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检查随机字符串是否重复
	runnerCacheItem, ok := dao.CacheDao.GetCiCdRunner(ctx, req.RunnerId)
	if !ok {
		runnerCacheItem = &dao.CiCdRunnerDbItem{
			RunnerId:      req.RunnerId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range runnerCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &project_cicd_api.StopExecByRunnerResponse{
			Code:   project_cicd_api.StopExecByRunnerResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//更新状态
	if len(runnerCacheItem.RandomStrList) > 20 {
		runnerCacheItem.RandomStrList = runnerCacheItem.RandomStrList[len(runnerCacheItem.RandomStrList)-20:]
	}
	runnerCacheItem.RandomStrList = append(runnerCacheItem.RandomStrList, req.RandomStr)
	err := dao.CacheDao.SetCiCdRunner(ctx, runnerCacheItem)
	if err != nil {
		return nil, err
	}

	tokenItem, err := cicd_dao.TokenDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_cicd_api.StopExecByRunnerResponse{
			Code:   project_cicd_api.StopExecByRunnerResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}

	sign := utils.GenCiCdRunnerSign(project_cicd_api.REQ_ACTION_REQ_ACTION_RUNNER, req.RandomStr, tokenItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &project_cicd_api.StopExecByRunnerResponse{
			Code:   project_cicd_api.StopExecByRunnerResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}

	execItem, err := cicd_dao.ExecResultDao.Get(ctx, req.ExecId, req.ProjectId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.StopExecByRunnerResponse{
			Code:   project_cicd_api.StopExecByRunnerResponse_CODE_NO_EXEC,
			ErrMsg: "没有运行记录",
		}, nil
	}
	if execItem.ExecStopTime != 0 {
		return &project_cicd_api.StopExecByRunnerResponse{
			Code:   project_cicd_api.StopExecByRunnerResponse_CODE_HAS_STOP,
			ErrMsg: "运行已结束",
		}, nil
	}
	err = cicd_dao.ExecResultDao.Update(ctx, req.ExecId, req.ProjectId, req.PipeLineId, req.Success, nowTime)
	if err != nil {
		return nil, err
	}
	return &project_cicd_api.StopExecByRunnerResponse{
		Code: project_cicd_api.StopExecByRunnerResponse_CODE_OK,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) GetJobFileByRunner(req *project_cicd_api.GetJobFileByRunnerRequest, s project_cicd_api.ProjectCiCdApi_GetJobFileByRunnerServer) error {
	emptyData := []byte{}

	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return s.Send(&project_cicd_api.GetJobFileByRunnerResponse{
			Code:   project_cicd_api.GetJobFileByRunnerResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
			Data:   emptyData,
		})
	}
	//检查随机字符串是否重复
	runnerCacheItem, ok := dao.CacheDao.GetCiCdRunner(s.Context(), req.RunnerId)
	if !ok {
		runnerCacheItem = &dao.CiCdRunnerDbItem{
			RunnerId:      req.RunnerId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range runnerCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return s.Send(&project_cicd_api.GetJobFileByRunnerResponse{
			Code:   project_cicd_api.GetJobFileByRunnerResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
			Data:   emptyData,
		})
	}
	//更新状态
	if len(runnerCacheItem.RandomStrList) > 20 {
		runnerCacheItem.RandomStrList = runnerCacheItem.RandomStrList[len(runnerCacheItem.RandomStrList)-20:]
	}
	runnerCacheItem.RandomStrList = append(runnerCacheItem.RandomStrList, req.RandomStr)
	err := dao.CacheDao.SetCiCdRunner(s.Context(), runnerCacheItem)
	if err != nil {
		return err
	}

	tokenItem, err := cicd_dao.TokenDao.Get(s.Context(), req.ProjectId)
	if err != nil {
		return s.Send(&project_cicd_api.GetJobFileByRunnerResponse{
			Code:   project_cicd_api.GetJobFileByRunnerResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Data:   emptyData,
		})
	}

	sign := utils.GenCiCdRunnerSign(project_cicd_api.REQ_ACTION_REQ_ACTION_RUNNER, req.RandomStr, tokenItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return s.Send(&project_cicd_api.GetJobFileByRunnerResponse{
			Code:   project_cicd_api.GetJobFileByRunnerResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
			Data:   emptyData,
		})
	}

	pipeLineItem, err := cicd_dao.PipeLineDataDao.Get(s.Context(), &cicd_dao.PipeLineIdWithTime{
		PipeLineId: req.PipeLineId,
		UpdateTime: req.PipeLineTime,
	})
	if err != nil {
		return s.Send(&project_cicd_api.GetJobFileByRunnerResponse{
			Code:   project_cicd_api.GetJobFileByRunnerResponse_CODE_NO_PIPELINE,
			ErrMsg: "流水线不存在",
			Data:   emptyData,
		})
	}
	fileId := ""
	findJob := false
	for _, jobItem := range pipeLineItem.ExecJobList {
		if jobItem.JobId == req.JobId && jobItem.ServiceJob != nil {
			findJob = true
			fileId = jobItem.ServiceJob.DockerComposeFileId
		}
	}
	if !findJob {
		return s.Send(&project_cicd_api.GetJobFileByRunnerResponse{
			Code:   project_cicd_api.GetJobFileByRunnerResponse_CODE_NO_JOB,
			ErrMsg: "任务不存在",
			Data:   emptyData,
		})
	}
	if fileId == "" {
		return s.Send(&project_cicd_api.GetJobFileByRunnerResponse{
			Code:   project_cicd_api.GetJobFileByRunnerResponse_CODE_NO_JOB_FILE,
			ErrMsg: "任务文件不存在",
			Data:   emptyData,
		})
	}

	projectItem, err := project_dao.ProjectInfoDao.Get(s.Context(), req.ProjectId)
	if err != nil {
		return s.Send(&project_cicd_api.GetJobFileByRunnerResponse{
			Code:   project_cicd_api.GetJobFileByRunnerResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Data:   emptyData,
		})
	}

	conn, err := utils.ConnGrpc(apiImpl.remoteAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := extension_fs_api.NewExtensionFsApiClient(conn)
	rs, err := client.ReadFile(s.Context(), &extension_fs_api.ReadFileRequest{
		FsId:   projectItem.CiCdFsId,
		FileId: fileId,
	})
	if err != nil {
		return err
	}
	for {
		res, err := rs.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		return s.Send(&project_cicd_api.GetJobFileByRunnerResponse{
			Code: project_cicd_api.GetJobFileByRunnerResponse_CODE_OK,
			Data: res.Data,
		})
	}
	return nil
}
