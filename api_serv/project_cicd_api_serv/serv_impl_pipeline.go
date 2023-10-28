package project_cicd_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/proto-gen-go/project_comment_api"
	"jihulab.com/linksaas/proto-gen-go/project_watch_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/cicd_dao"
	"jihulab.com/linksaas/server/api-server/dao/comment_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/dao/watch_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectCiCdApiImpl) CreatePipeLine(ctx context.Context, req *project_cicd_api.CreatePipeLineRequest) (*project_cicd_api.CreatePipeLineResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.CreatePipeLineResponse{
			Code:   project_cicd_api.CreatePipeLineResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.CreatePipeLineResponse{
			Code:   project_cicd_api.CreatePipeLineResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.CreatePipeLineResponse{
			Code:   project_cicd_api.CreatePipeLineResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_cicd_api.CreatePipeLineResponse{
			Code:   project_cicd_api.CreatePipeLineResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if req.GitsourceJob.CredentialId != "" {
		exist, err := cicd_dao.CredDao.Exist(ctx, req.ProjectId, req.GitsourceJob.CredentialId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_cicd_api.CreatePipeLineResponse{
				Code:   project_cicd_api.CreatePipeLineResponse_CODE_NO_CREDENTIAL,
				ErrMsg: "访问凭证不存在",
			}, nil
		}
	}

	pipeLineId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = cicd_dao.PipeLineIndexDao.Insert(sessCtx, &cicd_dao.PipeLineIndexDbItem{
			PipeLineId:   pipeLineId,
			ProjectId:    req.ProjectId,
			PipeLineName: req.PipeLineName,
			PlatForm:     uint32(req.PlatForm),
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
			PipeLinePerm: cicd_dao.PipeLinePermDbItem{
				UpdateForAll:          false,
				ExtraUpdateUserIdList: []string{},
				ExecForAll:            false,
				ExtraExecUserIdList:   []string{},
			},
		})
		if err != nil {
			return nil, err
		}

		err = cicd_dao.PipeLineDataDao.Insert(sessCtx, &cicd_dao.PipeLineDbItem{
			PipeLineId: pipeLineId,
			GitsourceJob: cicd_dao.GitsourceJobDbItem{
				JobId:        req.GitsourceJob.JobId,
				CredentialId: req.GitsourceJob.CredentialId,
				GitUrl:       req.GitsourceJob.GitUrl,
				Position: cicd_dao.PositionDbItem{
					X: req.GitsourceJob.Position.X,
					Y: req.GitsourceJob.Position.Y,
				},
				Timeout: req.GitsourceJob.Timeout,
			},
			ExecJobList:  apiImpl.convertExecJobList(req.ExecJobList),
			UpdateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
			ExecCount:    0,
		})
		if err != nil {
			return nil, err
		}
		return &project_cicd_api.CreatePipeLineResponse{
			Code:       project_cicd_api.CreatePipeLineResponse_CODE_OK,
			PipeLineId: pipeLineId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreatePipeLineEvent(sessionItem, req, projectItem, pipeLineId, nowTime)
	return ret.(*project_cicd_api.CreatePipeLineResponse), nil
}

func (apiImpl *ProjectCiCdApiImpl) convertExecJobList(execJobList []*project_cicd_api.ExecJob) []cicd_dao.ExecJobDbItem {
	execJobItemList := []cicd_dao.ExecJobDbItem{}
	for _, execJob := range execJobList {
		envList := []cicd_dao.ExecEnvDbItem{}
		for _, env := range execJob.EnvList {
			envList = append(envList, cicd_dao.ExecEnvDbItem{
				EnvId: env.EnvId,
				Name:  env.Name,
				Value: env.Value,
			})
		}
		var dockerJob *cicd_dao.DockerJobDbItem
		var shellJob *cicd_dao.ShellJobDbItem
		var serviceJob *cicd_dao.ServiceJobDbItem
		if execJob.JobType == project_cicd_api.JOB_TYPE_JOB_TYPE_DOCKER {
			tmpJob := execJob.Job.(*project_cicd_api.ExecJob_DockerJob)
			dockerJob = &cicd_dao.DockerJobDbItem{
				ImageUrl:          tmpJob.DockerJob.ImageUrl,
				ScriptContent:     tmpJob.DockerJob.ScriptContent,
				SrcDataVol:        tmpJob.DockerJob.SrcDataVol,
				SharedDataVol:     tmpJob.DockerJob.SharedDataVol,
				PersistentDataVol: tmpJob.DockerJob.PersistentDataVol,
			}
		} else if execJob.JobType == project_cicd_api.JOB_TYPE_JOB_TYPE_SHELL {
			tmpJob := execJob.Job.(*project_cicd_api.ExecJob_ShellJob)
			shellJob = &cicd_dao.ShellJobDbItem{
				ShellType:     uint32(tmpJob.ShellJob.ShellType),
				ScriptContent: tmpJob.ShellJob.ScriptContent,
			}
		} else if execJob.JobType == project_cicd_api.JOB_TYPE_JOB_TYPE_SERVICE {
			tmpJob := execJob.Job.(*project_cicd_api.ExecJob_ServiceJob)
			serviceJob = &cicd_dao.ServiceJobDbItem{
				DockerComposeFileId:   tmpJob.ServiceJob.DockerComposeFileId,
				DockerComposeFileName: tmpJob.ServiceJob.DockerComposeFileName,
			}
		}
		execJobItemList = append(execJobItemList, cicd_dao.ExecJobDbItem{
			JobId:          execJob.JobId,
			JobName:        execJob.JobName,
			JobType:        uint32(execJob.JobType),
			DependJobList:  execJob.DependJobList,
			RunOnParamList: execJob.RunOnParamList,
			EnvList:        envList,
			DockerJob:      dockerJob,
			ShellJob:       shellJob,
			ServiceJob:     serviceJob,
			Position: cicd_dao.PositionDbItem{
				X: execJob.Position.X,
				Y: execJob.Position.Y,
			},
			Timeout: execJob.Timeout,
		})
	}
	return execJobItemList
}

func (apiImpl *ProjectCiCdApiImpl) UpdatePipeLineJob(ctx context.Context, req *project_cicd_api.UpdatePipeLineJobRequest) (*project_cicd_api.UpdatePipeLineJobResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.UpdatePipeLineJobResponse{
			Code:   project_cicd_api.UpdatePipeLineJobResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.UpdatePipeLineJobResponse{
			Code:   project_cicd_api.UpdatePipeLineJobResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.UpdatePipeLineJobResponse{
			Code:   project_cicd_api.UpdatePipeLineJobResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	hasPerm := false
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		hasPerm = true
	}

	pipeLineIndexItem, err := cicd_dao.PipeLineIndexDao.Get(ctx, req.ProjectId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.UpdatePipeLineJobResponse{
			Code:   project_cicd_api.UpdatePipeLineJobResponse_CODE_NO_PIPELINE,
			ErrMsg: "流水线不存在",
		}, nil
	}
	if !hasPerm {
		if pipeLineIndexItem.PipeLinePerm.UpdateForAll {
			hasPerm = true
		}
	}
	if !hasPerm {
		for _, userId := range pipeLineIndexItem.PipeLinePerm.ExtraUpdateUserIdList {
			if userId == sessionItem.UserId {
				hasPerm = true
				break
			}
		}
	}
	if !hasPerm {
		return &project_cicd_api.UpdatePipeLineJobResponse{
			Code:   project_cicd_api.UpdatePipeLineJobResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if req.GitsourceJob.CredentialId != "" {
		exist, err := cicd_dao.CredDao.Exist(ctx, req.ProjectId, req.GitsourceJob.CredentialId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_cicd_api.UpdatePipeLineJobResponse{
				Code:   project_cicd_api.UpdatePipeLineJobResponse_CODE_NO_CREDENTIAL,
				ErrMsg: "访问凭证不存在",
			}, nil
		}
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = cicd_dao.PipeLineIndexDao.UpdateTime(sessCtx, req.ProjectId, req.PipeLineId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		err = cicd_dao.PipeLineDataDao.RemoveNoExec(sessCtx, &cicd_dao.PipeLineIdWithTime{
			PipeLineId: req.PipeLineId,
			UpdateTime: pipeLineIndexItem.UpdateTime,
		})
		if err != nil {
			return nil, err
		}
		err = cicd_dao.PipeLineDataDao.Insert(sessCtx, &cicd_dao.PipeLineDbItem{
			PipeLineId: req.PipeLineId,
			GitsourceJob: cicd_dao.GitsourceJobDbItem{
				JobId:        req.GitsourceJob.JobId,
				CredentialId: req.GitsourceJob.CredentialId,
				GitUrl:       req.GitsourceJob.GitUrl,
				Position: cicd_dao.PositionDbItem{
					X: req.GitsourceJob.Position.X,
					Y: req.GitsourceJob.Position.Y,
				},
				Timeout: req.GitsourceJob.Timeout,
			},
			ExecJobList:  apiImpl.convertExecJobList(req.ExecJobList),
			UpdateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
			ExecCount:    0,
		})
		if err != nil {
			return nil, err
		}
		return &project_cicd_api.UpdatePipeLineJobResponse{
			Code: project_cicd_api.UpdatePipeLineJobResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_cicd_api.UpdatePipeLineJobResponse), nil
}

func (apiImpl *ProjectCiCdApiImpl) UpdatePipeLineName(ctx context.Context, req *project_cicd_api.UpdatePipeLineNameRequest) (*project_cicd_api.UpdatePipeLineNameResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.UpdatePipeLineNameResponse{
			Code:   project_cicd_api.UpdatePipeLineNameResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.UpdatePipeLineNameResponse{
			Code:   project_cicd_api.UpdatePipeLineNameResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.UpdatePipeLineNameResponse{
			Code:   project_cicd_api.UpdatePipeLineNameResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	hasPerm := false
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		hasPerm = true
	}

	pipeLineIndexItem, err := cicd_dao.PipeLineIndexDao.Get(ctx, req.ProjectId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.UpdatePipeLineNameResponse{
			Code:   project_cicd_api.UpdatePipeLineNameResponse_CODE_NO_PIPELINE,
			ErrMsg: "流水线不存在",
		}, nil
	}
	if !hasPerm {
		if pipeLineIndexItem.PipeLinePerm.UpdateForAll {
			hasPerm = true
		}
	}
	if !hasPerm {
		for _, userId := range pipeLineIndexItem.PipeLinePerm.ExtraUpdateUserIdList {
			if userId == sessionItem.UserId {
				hasPerm = true
				break
			}
		}
	}
	if !hasPerm {
		return &project_cicd_api.UpdatePipeLineNameResponse{
			Code:   project_cicd_api.UpdatePipeLineNameResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = cicd_dao.PipeLineIndexDao.UpdateName(sessCtx, req.ProjectId, req.PipeLineId, req.PipeLineName, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_cicd_api.UpdatePipeLineNameResponse{
			Code: project_cicd_api.UpdatePipeLineNameResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_cicd_api.UpdatePipeLineNameResponse), nil
}

func (apiImpl *ProjectCiCdApiImpl) UpdatePipeLinePlatForm(ctx context.Context, req *project_cicd_api.UpdatePipeLinePlatFormRequest) (*project_cicd_api.UpdatePipeLinePlatFormResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.UpdatePipeLinePlatFormResponse{
			Code:   project_cicd_api.UpdatePipeLinePlatFormResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.UpdatePipeLinePlatFormResponse{
			Code:   project_cicd_api.UpdatePipeLinePlatFormResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.UpdatePipeLinePlatFormResponse{
			Code:   project_cicd_api.UpdatePipeLinePlatFormResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	hasPerm := false
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		hasPerm = true
	}

	pipeLineIndexItem, err := cicd_dao.PipeLineIndexDao.Get(ctx, req.ProjectId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.UpdatePipeLinePlatFormResponse{
			Code:   project_cicd_api.UpdatePipeLinePlatFormResponse_CODE_NO_PIPELINE,
			ErrMsg: "流水线不存在",
		}, nil
	}
	if !hasPerm {
		if pipeLineIndexItem.PipeLinePerm.UpdateForAll {
			hasPerm = true
		}
	}
	if !hasPerm {
		for _, userId := range pipeLineIndexItem.PipeLinePerm.ExtraUpdateUserIdList {
			if userId == sessionItem.UserId {
				hasPerm = true
				break
			}
		}
	}
	if !hasPerm {
		return &project_cicd_api.UpdatePipeLinePlatFormResponse{
			Code:   project_cicd_api.UpdatePipeLinePlatFormResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = cicd_dao.PipeLineIndexDao.UpdatePlatForm(sessCtx, req.ProjectId, req.PipeLineId, uint32(req.PlatFormType), sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_cicd_api.UpdatePipeLinePlatFormResponse{
			Code: project_cicd_api.UpdatePipeLinePlatFormResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_cicd_api.UpdatePipeLinePlatFormResponse), nil
}

func (apiImpl *ProjectCiCdApiImpl) UpdatePipeLinePerm(ctx context.Context, req *project_cicd_api.UpdatePipeLinePermRequest) (*project_cicd_api.UpdatePipeLinePermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.UpdatePipeLinePermResponse{
			Code:   project_cicd_api.UpdatePipeLinePermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.UpdatePipeLinePermResponse{
			Code:   project_cicd_api.UpdatePipeLinePermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.UpdatePipeLinePermResponse{
			Code:   project_cicd_api.UpdatePipeLinePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	hasPerm := false
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		hasPerm = true
	}

	pipeLineIndexItem, err := cicd_dao.PipeLineIndexDao.Get(ctx, req.ProjectId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.UpdatePipeLinePermResponse{
			Code:   project_cicd_api.UpdatePipeLinePermResponse_CODE_NO_PIPELINE,
			ErrMsg: "流水线不存在",
		}, nil
	}
	if !hasPerm {
		if pipeLineIndexItem.PipeLinePerm.UpdateForAll {
			hasPerm = true
		}
	}
	if !hasPerm {
		for _, userId := range pipeLineIndexItem.PipeLinePerm.ExtraUpdateUserIdList {
			if userId == sessionItem.UserId {
				hasPerm = true
				break
			}
		}
	}
	if !hasPerm {
		return &project_cicd_api.UpdatePipeLinePermResponse{
			Code:   project_cicd_api.UpdatePipeLinePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查成员是否存在
	memberUserIdList, err := project_dao.MemberInfoDao.ListMemberId(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	memberUserIdMap := map[string]bool{}
	for _, memberUserId := range memberUserIdList {
		memberUserIdMap[memberUserId] = true
	}
	for _, userId := range req.PipeLinePerm.ExtraUpdateUserIdList {
		_, ok := memberUserIdMap[userId]
		if !ok {
			return &project_cicd_api.UpdatePipeLinePermResponse{
				Code:   project_cicd_api.UpdatePipeLinePermResponse_CODE_NO_MEMBER,
				ErrMsg: "项目成员不存在",
			}, nil
		}
	}
	for _, userId := range req.PipeLinePerm.ExtraExecUserIdList {
		_, ok := memberUserIdMap[userId]
		if !ok {
			return &project_cicd_api.UpdatePipeLinePermResponse{
				Code:   project_cicd_api.UpdatePipeLinePermResponse_CODE_NO_MEMBER,
				ErrMsg: "项目成员不存在",
			}, nil
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = cicd_dao.PipeLineIndexDao.UpdatePerm(sessCtx, req.ProjectId, req.PipeLineId, &cicd_dao.PipeLinePermDbItem{
			UpdateForAll:          req.PipeLinePerm.UpdateForAll,
			ExtraUpdateUserIdList: req.PipeLinePerm.ExtraUpdateUserIdList,
			ExecForAll:            req.PipeLinePerm.ExecForAll,
			ExtraExecUserIdList:   req.PipeLinePerm.ExtraExecUserIdList,
		}, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_cicd_api.UpdatePipeLinePermResponse{
			Code: project_cicd_api.UpdatePipeLinePermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_cicd_api.UpdatePipeLinePermResponse), nil
}

func (apiImpl *ProjectCiCdApiImpl) ListPipeLine(ctx context.Context, req *project_cicd_api.ListPipeLineRequest) (*project_cicd_api.ListPipeLineResponse, error) {
	emptyList := []*project_cicd_api.PipeLine{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.ListPipeLineResponse{
			Code:         project_cicd_api.ListPipeLineResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			PipeLineList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.ListPipeLineResponse{
			Code:         project_cicd_api.ListPipeLineResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			PipeLineList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.ListPipeLineResponse{
			Code:         project_cicd_api.ListPipeLineResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			PipeLineList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	//获取关注信息
	watchPipeLineIdList := []string{}
	if req.FilterByWatch {
		watchPipeLineIdList, err = watch_dao.MyWatchDao.DistinctTargetId(ctx, req.ProjectId, sessionItem.UserId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_CI_CD))
		if err != nil {
			return nil, err
		}
	}
	count := uint32(len(watchPipeLineIdList))
	if !req.FilterByWatch {
		count, err = cicd_dao.PipeLineIndexDao.Count(ctx, req.ProjectId)
		if err != nil {
			return nil, err
		}
	}
	pipeLineIndexItemList, err := cicd_dao.PipeLineIndexDao.List(ctx, req.ProjectId, req.FilterByWatch, watchPipeLineIdList, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	idWithTimeList := []*cicd_dao.PipeLineIdWithTime{}
	for _, pipeLineIndexItem := range pipeLineIndexItemList {
		idWithTimeList = append(idWithTimeList, &cicd_dao.PipeLineIdWithTime{
			PipeLineId: pipeLineIndexItem.PipeLineId,
			UpdateTime: pipeLineIndexItem.UpdateTime,
		})
	}
	pipeLineDataItemList, err := cicd_dao.PipeLineDataDao.ListById(ctx, idWithTimeList)
	if err != nil {
		return nil, err
	}
	pipeLineDataItemMap := map[string]*cicd_dao.PipeLineDbItem{}
	for _, pipeLineDataItem := range pipeLineDataItemList {
		pipeLineDataItemMap[pipeLineDataItem.PipeLineId] = pipeLineDataItem
	}
	pipeLineList := []*project_cicd_api.PipeLine{}
	for _, pipeLineIndexItem := range pipeLineIndexItemList {
		pipeLineDataItem, ok := pipeLineDataItemMap[pipeLineIndexItem.PipeLineId]
		if !ok {
			continue
		}
		pipeLineList = append(pipeLineList, pipeLineDataItem.ToPipeLine(pipeLineIndexItem))
	}

	//获取关注信息
	pipeLineIdList := []string{}
	for _, pipeLineIndexItem := range pipeLineIndexItemList {
		pipeLineIdList = append(pipeLineIdList, pipeLineIndexItem.PipeLineId)
	}
	watchItemMap, watchUserIdList, err := watch_dao.MyWatchDao.CalcWatchUserMap(ctx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_CI_CD), pipeLineIdList)
	if err != nil {
		return nil, err
	}

	//获取成员信息
	userIdList := []string{}
	for _, pipeLine := range pipeLineList {
		userIdList = append(userIdList, pipeLine.CreateUserId)
		userIdList = append(userIdList, pipeLine.UpdateUserId)
	}
	userIdList = append(userIdList, watchUserIdList...)
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	for _, pipeLine := range pipeLineList {
		createUser, ok := userItemMap[pipeLine.CreateUserId]
		if ok {
			pipeLine.CreateDisplayName = createUser.BasicInfo.DisplayName
			pipeLine.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[pipeLine.UpdateUserId]
		if ok {
			pipeLine.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			pipeLine.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		watchUserIdList, ok := watchItemMap[pipeLine.PipeLineId]
		if ok {
			for _, watchUserId := range watchUserIdList {
				if watchUserId == sessionItem.UserId {
					pipeLine.MyWatch = true
				}
				userItem, ok := userItemMap[watchUserId]
				if ok {
					pipeLine.WatchUserList = append(pipeLine.WatchUserList, &project_cicd_api.WatchUser{
						MemberUserId: userItem.UserId,
						DisplayName:  userItem.BasicInfo.DisplayName,
						LogoUri:      userItem.BasicInfo.LogoUri,
					})
				}
			}
		}
	}
	return &project_cicd_api.ListPipeLineResponse{
		Code:         project_cicd_api.ListPipeLineResponse_CODE_OK,
		TotalCount:   count,
		PipeLineList: pipeLineList,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) GetPipeLine(ctx context.Context, req *project_cicd_api.GetPipeLineRequest) (*project_cicd_api.GetPipeLineResponse, error) {
	emptyPipeLine := &project_cicd_api.PipeLine{
		GitsourceJob: &project_cicd_api.GitsourceJob{},
		ExecJobList:  []*project_cicd_api.ExecJob{},
		PipeLinePerm: &project_cicd_api.PipeLinePerm{
			ExtraUpdateUserIdList: []string{},
			ExtraExecUserIdList:   []string{},
		},
		WatchUserList: []*project_cicd_api.WatchUser{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.GetPipeLineResponse{
			Code:     project_cicd_api.GetPipeLineResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			PipeLine: emptyPipeLine,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.GetPipeLineResponse{
			Code:     project_cicd_api.GetPipeLineResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			PipeLine: emptyPipeLine,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.GetPipeLineResponse{
			Code:     project_cicd_api.GetPipeLineResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			PipeLine: emptyPipeLine,
		}, nil
	} else if err != nil {
		return nil, err
	}

	pipeLineIndexItem, err := cicd_dao.PipeLineIndexDao.Get(ctx, req.ProjectId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.GetPipeLineResponse{
			Code:     project_cicd_api.GetPipeLineResponse_CODE_NO_PIPELINE,
			ErrMsg:   "流水线不存在",
			PipeLine: emptyPipeLine,
		}, nil
	}
	updateTime := pipeLineIndexItem.UpdateTime
	if req.WithUpdateTime {
		updateTime = req.UpdateTime
	}
	pipeLineDataItem, err := cicd_dao.PipeLineDataDao.Get(ctx, &cicd_dao.PipeLineIdWithTime{
		PipeLineId: req.PipeLineId,
		UpdateTime: updateTime,
	})
	if err != nil {
		return &project_cicd_api.GetPipeLineResponse{
			Code:     project_cicd_api.GetPipeLineResponse_CODE_NO_PIPELINE,
			ErrMsg:   "流水线不存在",
			PipeLine: emptyPipeLine,
		}, nil
	}

	//获取关注信息
	watchItemMap, watchUserIdList, err := watch_dao.MyWatchDao.CalcWatchUserMap(ctx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_CI_CD), []string{req.PipeLineId})
	if err != nil {
		return nil, err
	}

	pipeLine := pipeLineDataItem.ToPipeLine(pipeLineIndexItem)
	//获取用户信息
	userIdList := []string{pipeLine.CreateUserId, pipeLine.UpdateUserId}
	userIdList = append(userIdList, watchUserIdList...)
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	createUser, ok := userItemMap[pipeLine.CreateUserId]
	if ok {
		pipeLine.CreateDisplayName = createUser.BasicInfo.DisplayName
		pipeLine.CreateLogoUri = createUser.BasicInfo.LogoUri
	}
	updateUser, ok := userItemMap[pipeLine.UpdateUserId]
	if ok {
		pipeLine.UpdateDisplayName = updateUser.BasicInfo.DisplayName
		pipeLine.UpdateLogoUri = updateUser.BasicInfo.LogoUri
	}
	watchUserIdList, ok = watchItemMap[pipeLine.PipeLineId]
	if ok {
		for _, watchUserId := range watchUserIdList {
			if watchUserId == sessionItem.UserId {
				pipeLine.MyWatch = true
			}
			userItem, ok := userItemMap[watchUserId]
			if ok {
				pipeLine.WatchUserList = append(pipeLine.WatchUserList, &project_cicd_api.WatchUser{
					MemberUserId: userItem.UserId,
					DisplayName:  userItem.BasicInfo.DisplayName,
					LogoUri:      userItem.BasicInfo.LogoUri,
				})
			}
		}
	}

	return &project_cicd_api.GetPipeLineResponse{
		Code:     project_cicd_api.GetPipeLineResponse_CODE_OK,
		PipeLine: pipeLine,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) RemovePipeLine(ctx context.Context, req *project_cicd_api.RemovePipeLineRequest) (*project_cicd_api.RemovePipeLineResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.RemovePipeLineResponse{
			Code:   project_cicd_api.RemovePipeLineResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.RemovePipeLineResponse{
			Code:   project_cicd_api.RemovePipeLineResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.RemovePipeLineResponse{
			Code:   project_cicd_api.RemovePipeLineResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_cicd_api.RemovePipeLineResponse{
			Code:   project_cicd_api.RemovePipeLineResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	pipeLineItem, err := cicd_dao.PipeLineIndexDao.Get(ctx, req.ProjectId, req.PipeLineId)
	if err != nil {
		return &project_cicd_api.RemovePipeLineResponse{
			Code:   project_cicd_api.RemovePipeLineResponse_CODE_NO_PIPELINE,
			ErrMsg: "流水线不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除执行结果
		err = cicd_dao.ExecResultDao.RemoveByPipeLine(sessCtx, req.ProjectId, req.PipeLineId)
		if err != nil {
			return nil, err
		}
		err = cicd_dao.PipeLineIndexDao.Remove(sessCtx, req.ProjectId, req.PipeLineId)
		if err != nil {
			return nil, err
		}
		err = cicd_dao.PipeLineDataDao.RemoveByPipeLine(sessCtx, req.PipeLineId)
		if err != nil {
			return nil, err
		}
		//删除关注
		err = watch_dao.MyWatchDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_CI_CD), req.PipeLineId)
		if err != nil {
			return nil, err
		}
		//删除未读评论通知
		err = comment_dao.UnReadDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_CI_CD), req.PipeLineId)
		if err != nil {
			return nil, err
		}
		return &project_cicd_api.RemovePipeLineResponse{
			Code: project_cicd_api.RemovePipeLineResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemovePipeLineEvent(sessionItem, projectItem, pipeLineItem, time.Now().UnixNano()/1e6)
	return ret.(*project_cicd_api.RemovePipeLineResponse), nil
}
