package robot_earthly_api_serv

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/proto"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_earthly"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_alarm_api"
	"jihulab.com/linksaas/proto-gen-go/robot_earthly_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/alarm_dao"
	"jihulab.com/linksaas/server/api-server/dao/earthly_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/notice_serv"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *RobotEarthlyApiImpl) ExecAction(ctx context.Context, req *robot_earthly_api.ExecActionRequest) (*robot_earthly_api.ExecActionResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.ExecActionResponse{
			Code:   robot_earthly_api.ExecActionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.ExecActionResponse{
			Code:   robot_earthly_api.ExecActionResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.ExecActionResponse{
			Code:   robot_earthly_api.ExecActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查对应仓库是否存在
	repoItem, err := earthly_dao.RepoInfoDao.Get(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return &robot_earthly_api.ExecActionResponse{
			Code:   robot_earthly_api.ExecActionResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}

	actionItem, err := earthly_dao.ActionDao.Get(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return &robot_earthly_api.ExecActionResponse{
			Code:   robot_earthly_api.ExecActionResponse_CODE_NO_ACTION,
			ErrMsg: "执行命令不存在",
		}, nil
	}
	//选择一个robot执行
	robotIdList, err := earthly_dao.RobotLinkDao.DistinctRobotId(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return nil, err
	}
	nowTime := time.Now().UnixNano() / 1e6
	rand.Seed(nowTime)
	rand.Shuffle(len(robotIdList), func(i, j int) {
		robotIdList[i], robotIdList[j] = robotIdList[j], robotIdList[i]
	})
	execRobotId := ""
	for _, robotId := range robotIdList {
		online, err := dao.CacheDao.ExistRobot(ctx, robotId)
		if err != nil {
			return nil, err
		}
		if !online {
			continue
		}
		if req.PushImage {
			robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, robotId)
			if err != nil {
				continue
			}
			if !robotItem.RobotCap.PushImage {
				continue
			}
		}
		execRobotId = robotId
		break
	}
	if execRobotId == "" {
		return &robot_earthly_api.ExecActionResponse{
			Code:   robot_earthly_api.ExecActionResponse_CODE_NO_ROBOT,
			ErrMsg: "没有可用的机器人",
		}, nil
	}
	//发送指令
	execId := uuid.NewString()
	paramList := []*notices_earthly.ExecParam{}
	for _, param := range req.ParamList {
		value := param.Value
		exist := false
		for _, pd := range actionItem.BasicInfo.ParamDefList {
			if param.Name == pd.Name {
				exist = true
				if value == "" {
					value = pd.DefaultValue
				}
				break
			}
		}
		if exist && value != "" {
			paramList = append(paramList, &notices_earthly.ExecParam{
				Name:  param.Name,
				Value: value,
			})
		}
	}
	artifactToken := ""
	for i := 0; i < 3; i++ {
		artifactToken = uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyz"))
		exist, err := dao.CacheDao.ExistArtifactToken(ctx, artifactToken)
		if err != nil {
			return nil, err
		}
		if exist {
			artifactToken = ""
		} else {
			err = dao.CacheDao.SetArtifactToken(ctx, artifactToken, &dao.ArtiFactContext{
				ExecId:       execId,
				FsId:         projectItem.ArtifactFsId,
				MemberUserId: sessionItem.UserId,
			})
			if err != nil {
				return nil, err
			}
			break
		}
	}
	if artifactToken == "" {
		return nil, fmt.Errorf("gen artifact token failed")
	}
	err = notice_serv.PublishToRobot(execRobotId, &notices_earthly.ReqExecNotice{
		ExecId:            execId,
		RepoId:            req.RepoId,
		RepoUrl:           repoItem.BasicInfo.RepoUrl,
		Target:            actionItem.BasicInfo.Target,
		ActionId:          req.ActionId,
		Branch:            req.Branch,
		ParamList:         paramList,
		MemberUserId:      sessionItem.UserId,
		MemberDisplayName: sessionItem.DisplayName,
		ArtifactToken:     artifactToken,
		PushImage:         req.PushImage,
	})
	if err != nil {
		return nil, err
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		dbParamList := []earthly_dao.ParamDbItem{}
		for _, param := range paramList {
			dbParamList = append(dbParamList, earthly_dao.ParamDbItem{
				Name:  param.Name,
				Value: param.Value,
			})
		}
		//创建执行记录
		err = earthly_dao.ExecInfoDao.Insert(sessCtx, &earthly_dao.ExecInfoDbItem{
			ExecId:     execId,
			ProjectId:  req.ProjectId,
			RepoId:     req.RepoId,
			ActionId:   req.ActionId,
			ExecUserId: sessionItem.UserId,
			ExecTime:   nowTime,
			ExecState:  int32(robot_earthly_api.EXEC_STATE_EXEC_STATE_INIT),
			Branch:     req.Branch,
			ParamList:  dbParamList,
			PushImage:  req.PushImage,
		})
		if err != nil {
			return nil, err
		}
		//增加执行数量
		err = earthly_dao.ActionDao.IncExecCount(sessCtx, req.ProjectId, req.RepoId, req.ActionId)
		if err != nil {
			return nil, err
		}
		return &robot_earthly_api.ExecActionResponse{
			Code:   robot_earthly_api.ExecActionResponse_CODE_OK,
			ExecId: execId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addExecEvent(sessionItem, req, projectItem, repoItem, actionItem, execId, nowTime)
	return ret.(*robot_earthly_api.ExecActionResponse), nil
}

func (apiImpl *RobotEarthlyApiImpl) ListExec(ctx context.Context, req *robot_earthly_api.ListExecRequest) (*robot_earthly_api.ListExecResponse, error) {
	emptyList := []*robot_earthly_api.ExecInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.ListExecResponse{
			Code:     robot_earthly_api.ListExecResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.ListExecResponse{
			Code:     robot_earthly_api.ListExecResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.ListExecResponse{
			Code:     robot_earthly_api.ListExecResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查对应仓库是否存在
	exist, err := earthly_dao.RepoInfoDao.Exist(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.ListExecResponse{
			Code:     robot_earthly_api.ListExecResponse_CODE_NO_REPO,
			ErrMsg:   "仓库不存在",
			InfoList: emptyList,
		}, nil
	}

	//检查对应命令是否存在
	exist, err = earthly_dao.ActionDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.ListExecResponse{
			Code:     robot_earthly_api.ListExecResponse_CODE_NO_ACTION,
			ErrMsg:   "执行命令不存在",
			InfoList: emptyList,
		}, nil
	}

	count, err := earthly_dao.ExecInfoDao.Count(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return nil, err
	}
	execItemList, err := earthly_dao.ExecInfoDao.List(ctx, req.ProjectId, req.RepoId, req.ActionId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充用户信息
	memberUserIdList := []string{}
	for _, execItem := range execItemList {
		memberUserIdList = append(memberUserIdList, execItem.ExecUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//获取artifact信息
	execIdList := []string{}
	for _, execItem := range execItemList {
		execIdList = append(execIdList, execItem.ExecId)
	}
	artifactItemList, err := earthly_dao.ArtifactDao.ListByExecId(ctx, execIdList)
	if err != nil {
		return nil, err
	}
	artifactItemMap := map[string][]*earthly_dao.ArtifactInfoDbItem{}
	for _, artifactItem := range artifactItemList {
		tmpList := artifactItemMap[artifactItem.ExecId]
		if tmpList == nil {
			tmpList = []*earthly_dao.ArtifactInfoDbItem{}
		}
		tmpList = append(tmpList, artifactItem)
		artifactItemMap[artifactItem.ExecId] = tmpList
	}

	infoList := []*robot_earthly_api.ExecInfo{}
	for _, execItem := range execItemList {
		artifactList := []*robot_earthly_api.ArtifactInfo{}
		artifactItemList = artifactItemMap[execItem.ExecId]

		for _, artifactItem := range artifactItemList {
			artifactList = append(artifactList, artifactItem.ToArtifactInfo())
		}

		info := execItem.ToExecInfo(artifactList)
		member, ok := memberInfoMap[execItem.ExecUserId]
		if ok {
			info.ExecDisplayName = member.DisplayName
		}
		infoList = append(infoList, info)
	}
	return &robot_earthly_api.ListExecResponse{
		Code:       robot_earthly_api.ListExecResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *RobotEarthlyApiImpl) GetExec(ctx context.Context, req *robot_earthly_api.GetExecRequest) (*robot_earthly_api.GetExecResponse, error) {
	emptyInfo := &robot_earthly_api.ExecInfo{
		ParamList: []*robot_earthly_api.Param{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.GetExecResponse{
			Code:   robot_earthly_api.GetExecResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.GetExecResponse{
			Code:   robot_earthly_api.GetExecResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.GetExecResponse{
			Code:   robot_earthly_api.GetExecResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查对应仓库是否存在
	exist, err := earthly_dao.RepoInfoDao.Exist(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.GetExecResponse{
			Code:   robot_earthly_api.GetExecResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
			Info:   emptyInfo,
		}, nil
	}

	//检查对应命令是否存在
	exist, err = earthly_dao.ActionDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.GetExecResponse{
			Code:   robot_earthly_api.GetExecResponse_CODE_NO_ACTION,
			ErrMsg: "执行命令不存在",
			Info:   emptyInfo,
		}, nil
	}

	execItem, err := earthly_dao.ExecInfoDao.Get(ctx, req.ProjectId, req.RepoId, req.ActionId, req.ExecId)
	if err != nil {
		return &robot_earthly_api.GetExecResponse{
			Code:   robot_earthly_api.GetExecResponse_CODE_NO_EXEC,
			ErrMsg: "执行记录不存在",
			Info:   emptyInfo,
		}, nil
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{execItem.ExecUserId})
	if err != nil {
		return nil, err
	}

	artifactItemList, err := earthly_dao.ArtifactDao.ListByExecId(ctx, []string{req.ExecId})
	if err != nil {
		return nil, err
	}
	artifactList := []*robot_earthly_api.ArtifactInfo{}
	for _, artifactItem := range artifactItemList {
		artifactList = append(artifactList, artifactItem.ToArtifactInfo())
	}
	info := execItem.ToExecInfo(artifactList)
	if len(memberInfoList) == 1 {
		info.ExecDisplayName = memberInfoList[0].DisplayName
	}
	return &robot_earthly_api.GetExecResponse{
		Code: robot_earthly_api.GetExecResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *RobotEarthlyApiImpl) WatchExec(ctx context.Context, req *robot_earthly_api.WatchExecRequest) (*robot_earthly_api.WatchExecResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.WatchExecResponse{
			Code:   robot_earthly_api.WatchExecResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.WatchExecResponse{
			Code:   robot_earthly_api.WatchExecResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.WatchExecResponse{
			Code:   robot_earthly_api.WatchExecResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查对应仓库是否存在
	exist, err := earthly_dao.RepoInfoDao.Exist(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.WatchExecResponse{
			Code:   robot_earthly_api.WatchExecResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}

	//检查对应命令是否存在
	exist, err = earthly_dao.ActionDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.WatchExecResponse{
			Code:   robot_earthly_api.WatchExecResponse_CODE_NO_ACTION,
			ErrMsg: "执行命令不存在",
		}, nil
	}
	//检查对应执行记录是否存在
	exist, err = earthly_dao.ExecInfoDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.WatchExecResponse{
			Code:   robot_earthly_api.WatchExecResponse_CODE_NO_EXEC,
			ErrMsg: "执行记录不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		exist, err := earthly_dao.WatchDao.Exist(sessCtx, req.ExecId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			err = earthly_dao.WatchDao.Insert(sessCtx, &earthly_dao.WatchDbItem{
				ExecId:       req.ExecId,
				MemberUserId: sessionItem.UserId,
			})
			if err != nil {
				return nil, err
			}
		}
		return &robot_earthly_api.WatchExecResponse{
			Code: robot_earthly_api.WatchExecResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*robot_earthly_api.WatchExecResponse), nil
}

func (apiImpl *RobotEarthlyApiImpl) ListExecData(ctx context.Context, req *robot_earthly_api.ListExecDataRequest) (*robot_earthly_api.ListExecDataResponse, error) {
	emptyList := []*robot_earthly_api.ExecData{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.ListExecDataResponse{
			Code:     robot_earthly_api.ListExecDataResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			DataList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.ListExecDataResponse{
			Code:     robot_earthly_api.ListExecDataResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			DataList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.ListExecDataResponse{
			Code:     robot_earthly_api.ListExecDataResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			DataList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查对应仓库是否存在
	exist, err := earthly_dao.RepoInfoDao.Exist(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.ListExecDataResponse{
			Code:     robot_earthly_api.ListExecDataResponse_CODE_NO_REPO,
			ErrMsg:   "仓库不存在",
			DataList: emptyList,
		}, nil
	}

	//检查对应命令是否存在
	exist, err = earthly_dao.ActionDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.ListExecDataResponse{
			Code:     robot_earthly_api.ListExecDataResponse_CODE_NO_ACTION,
			ErrMsg:   "执行命令不存在",
			DataList: emptyList,
		}, nil
	}
	//检查对应执行记录是否存在
	exist, err = earthly_dao.ExecInfoDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.ListExecDataResponse{
			Code:     robot_earthly_api.ListExecDataResponse_CODE_NO_EXEC,
			ErrMsg:   "执行记录不存在",
			DataList: emptyList,
		}, nil
	}

	execDataItemList, err := earthly_dao.ExecDataDao.List(ctx, req.ExecId, req.FromDataIndex, req.ToDataIndex)
	if err != nil {
		return nil, err
	}
	dataList := []*robot_earthly_api.ExecData{}
	for _, execDataItem := range execDataItemList {
		dataList = append(dataList, execDataItem.ToExecData())
	}
	return &robot_earthly_api.ListExecDataResponse{
		Code:     robot_earthly_api.ListExecDataResponse_CODE_OK,
		DataList: dataList,
	}, nil
}

func (apiImpl *RobotEarthlyApiImpl) SendExecData(ctx context.Context, req *robot_earthly_api.SendExecDataRequest) (*robot_earthly_api.SendExecDataResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_earthly_api.SendExecDataResponse{
			Code:   robot_earthly_api.SendExecDataResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检查随机字符串是否重复
	robotCacheItem, ok := dao.CacheDao.GetRobot(ctx, req.RobotId)
	if !ok {
		robotCacheItem = &dao.RobotDbItem{
			RobotId:       req.RobotId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range robotCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &robot_earthly_api.SendExecDataResponse{
			Code:   robot_earthly_api.SendExecDataResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.SendExecDataResponse{
			Code:   robot_earthly_api.SendExecDataResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_earthly_api.SendExecDataResponse{
			Code:   robot_earthly_api.SendExecDataResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_earthly_api.SendExecDataResponse{
			Code:   robot_earthly_api.SendExecDataResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}
	//更新状态
	if len(robotCacheItem.RandomStrList) > 20 {
		robotCacheItem.RandomStrList = robotCacheItem.RandomStrList[len(robotCacheItem.RandomStrList)-20:]
	}
	robotCacheItem.RandomStrList = append(robotCacheItem.RandomStrList, req.RandomStr)
	err = dao.CacheDao.SetRobot(ctx, robotCacheItem)
	if err != nil {
		return nil, err
	}
	//检查仓库是否存在
	exist, err = earthly_dao.RepoInfoDao.Exist(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.SendExecDataResponse{
			Code:   robot_earthly_api.SendExecDataResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}
	//检查命令是否存在
	exist, err = earthly_dao.ActionDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.SendExecDataResponse{
			Code:   robot_earthly_api.SendExecDataResponse_CODE_NO_ACTION,
			ErrMsg: "命令不存在",
		}, nil
	}
	//检查执行是否存在
	exist, err = earthly_dao.ExecInfoDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.SendExecDataResponse{
			Code:   robot_earthly_api.SendExecDataResponse_CODE_NO_EXEC,
			ErrMsg: "执行记录不存在",
		}, nil
	}
	//写入数据库
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = earthly_dao.ExecDataDao.Insert(sessCtx, &earthly_dao.ExecDataDbItem{
			ExecId:     req.ExecId,
			TimeOffset: req.Data.TimeOffset,
			DataIndex:  req.Data.DataIndex,
			Data:       req.Data.Data,
		})
		if err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	//发送notice
	memberUserIdList, err := earthly_dao.WatchDao.DistinctMemberUserId(ctx, req.ExecId)
	if err == nil {
		for _, memberUserId := range memberUserIdList {
			notice_serv.PublishToUser(memberUserId, &notices_earthly.ExecDataNotice{
				ExecId:    req.ExecId,
				DataIndex: req.Data.DataIndex,
				Data:      req.Data.Data,
			})
		}
	}
	return &robot_earthly_api.SendExecDataResponse{
		Code: robot_earthly_api.SendExecDataResponse_CODE_OK,
	}, nil
}

func (apiImpl *RobotEarthlyApiImpl) SendExecStat(ctx context.Context, req *robot_earthly_api.SendExecStatRequest) (*robot_earthly_api.SendExecStatResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_earthly_api.SendExecStatResponse{
			Code:   robot_earthly_api.SendExecStatResponse_CODE_TOO_OLD_TIME,
			ErrMsg: "时间戳相差一分钟以上",
		}, nil
	}
	//检查随机字符串是否重复
	robotCacheItem, ok := dao.CacheDao.GetRobot(ctx, req.RobotId)
	if !ok {
		robotCacheItem = &dao.RobotDbItem{
			RobotId:       req.RobotId,
			RandomStrList: []string{},
		}
	}
	matchRandomStr := false
	for _, randomStr := range robotCacheItem.RandomStrList {
		if randomStr == req.RandomStr {
			matchRandomStr = true
			break
		}
	}
	if matchRandomStr {
		return &robot_earthly_api.SendExecStatResponse{
			Code:   robot_earthly_api.SendExecStatResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.SendExecStatResponse{
			Code:   robot_earthly_api.SendExecStatResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_earthly_api.SendExecStatResponse{
			Code:   robot_earthly_api.SendExecStatResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_earthly_api.SendExecStatResponse{
			Code:   robot_earthly_api.SendExecStatResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}
	//更新状态
	if len(robotCacheItem.RandomStrList) > 20 {
		robotCacheItem.RandomStrList = robotCacheItem.RandomStrList[len(robotCacheItem.RandomStrList)-20:]
	}
	robotCacheItem.RandomStrList = append(robotCacheItem.RandomStrList, req.RandomStr)
	err = dao.CacheDao.SetRobot(ctx, robotCacheItem)
	if err != nil {
		return nil, err
	}

	//检查仓库是否存在
	exist, err = earthly_dao.RepoInfoDao.Exist(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.SendExecStatResponse{
			Code:   robot_earthly_api.SendExecStatResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}
	//检查命令是否存在
	exist, err = earthly_dao.ActionDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.SendExecStatResponse{
			Code:   robot_earthly_api.SendExecStatResponse_CODE_NO_ACTION,
			ErrMsg: "命令不存在",
		}, nil
	}
	//检查执行是否存在
	exist, err = earthly_dao.ExecInfoDao.Exist(ctx, req.ProjectId, req.RepoId, req.ActionId, req.ExecId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_earthly_api.SendExecStatResponse{
			Code:   robot_earthly_api.SendExecStatResponse_CODE_NO_EXEC,
			ErrMsg: "执行记录不存在",
		}, nil
	}
	//更新状态
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = earthly_dao.ExecInfoDao.UpdateState(sessCtx, req.ProjectId, req.RepoId, req.ActionId, req.ExecId, int32(req.ExecState))
		return nil, err
	})
	if err != nil {
		return nil, err
	}
	//发送notice
	memberUserIdList, err := earthly_dao.WatchDao.DistinctMemberUserId(ctx, req.ExecId)
	if err == nil {
		for _, memberUserId := range memberUserIdList {
			notice_serv.PublishToUser(memberUserId, &notices_earthly.ExecStateNotice{
				ExecId:    req.ExecId,
				ExecState: int32(req.ExecState),
			})

		}
	}
	if req.ExecState == robot_earthly_api.EXEC_STATE_EXEC_STATE_FAIL || req.ExecState == robot_earthly_api.EXEC_STATE_EXEC_STATE_SUCCESS {
		earthly_dao.WatchDao.RemoveByExec(ctx, req.ExecId) //skip error check
	}

	if req.ExecState == robot_earthly_api.EXEC_STATE_EXEC_STATE_FAIL {
		go apiImpl.addAlarm(req.ProjectId, req.RepoId, req.ActionId, req.ExecId)
	}

	return &robot_earthly_api.SendExecStatResponse{
		Code: robot_earthly_api.SendExecStatResponse_CODE_OK,
	}, nil
}

func (apiImpl *RobotEarthlyApiImpl) addAlarm(projectId, repoId, actionId, execId string) error {
	cfgItem, err := alarm_dao.ConfigDao.Get(context.Background(), projectId)
	if err != nil {
		return nil //配置不存在
	}

	if !cfgItem.EnableEarthlyErrorCheck {
		return nil
	}

	defer api_common.SendNoticeToProjectScope(context.Background(), projectId, &notices_project.UpdateAlarmStatNotice{
		ProjectId: projectId,
	})

	nowTime := time.Now().UnixNano() / 1e6

	alarm := &project_alarm_api.Alarm{
		AlarmId:   execId,
		ProjectId: projectId,
		TimeStamp: nowTime,
		AlarmType: project_alarm_api.ALARM_TYPE_ALARM_TYPE_EARTHLY_ERROR_HIT,
		Title:     "",
		Content: &project_alarm_api.Alarm_EarthlyErrorHitInfo{
			EarthlyErrorHitInfo: &project_alarm_api.EarthlyErrorHitInfo{
				RepoId:   repoId,
				ActionId: actionId,
				ExecId:   execId,
			},
		},
	}

	content, err := proto.Marshal(alarm)
	if err != nil {
		return nil
	}
	return alarm_dao.AlarmDao.Insert(context.Background(), &alarm_dao.AlarmDbItem{
		AlarmId:    execId,
		ProjectId:  projectId,
		TimeStamp:  nowTime,
		AlarmType:  uint32(project_alarm_api.ALARM_TYPE_ALARM_TYPE_EARTHLY_ERROR_HIT),
		AlarmLevel: alarm_dao.ALARM_LEVEL_HIT,
		Content:    content,
	})
}
