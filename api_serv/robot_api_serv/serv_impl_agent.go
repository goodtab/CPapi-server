package robot_api_serv

import (
	"context"
	"errors"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/robot_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/notice_serv"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *RobotApiImpl) GetCurTime(ctx context.Context, req *robot_api.GetCurTimeRequest) (*robot_api.GetCurTimeResponse, error) {
	return &robot_api.GetCurTimeResponse{
		TimeStamp: time.Now().UnixNano() / 1e6,
	}, nil
}

func (apiImpl *RobotApiImpl) SetAgentInfo(ctx context.Context, req *robot_api.SetAgentInfoRequest) (*robot_api.SetAgentInfoResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_api.SetAgentInfoResponse{
			Code:   robot_api.SetAgentInfoResponse_CODE_TOO_OLD_TIME,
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
		return &robot_api.SetAgentInfoResponse{
			Code:   robot_api.SetAgentInfoResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_api.SetAgentInfoResponse{
			Code:   robot_api.SetAgentInfoResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.SetAgentInfoResponse{
			Code:   robot_api.SetAgentInfoResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_api.SetAgentInfoResponse{
			Code:   robot_api.SetAgentInfoResponse_CODE_WRONG_SIGN,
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

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = robot_dao.RobotInfoDao.UpdateVersionAndCap(sessCtx, req.ProjectId, req.RobotId, req.RobotVersion, &robot_dao.RobotCapDbItem{
			Earthly:    req.RobotCap.Earthly,
			Artifact:   req.RobotCap.Artifact,
			DenoScript: req.RobotCap.DenoScript,
			PushImage:  req.RobotCap.PushImage,
		})
		if err != nil {
			return nil, err
		}
		return &robot_api.SetAgentInfoResponse{
			Code: robot_api.SetAgentInfoResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*robot_api.SetAgentInfoResponse), nil
}

func (apiImpl *RobotApiImpl) GetConfig(ctx context.Context, req *robot_api.GetConfigRequest) (*robot_api.GetConfigResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_api.GetConfigResponse{
			Code:   robot_api.GetConfigResponse_CODE_TOO_OLD_TIME,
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
		return &robot_api.GetConfigResponse{
			Code:   robot_api.GetConfigResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_api.GetConfigResponse{
			Code:   robot_api.GetConfigResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.GetConfigResponse{
			Code:   robot_api.GetConfigResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_api.GetConfigResponse{
			Code:   robot_api.GetConfigResponse_CODE_WRONG_SIGN,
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
	noticeKey, ok := notice_serv.GetRobotKey(req.RobotId)
	if !ok {
		return nil, errors.New("get sub key failed")
	}

	return &robot_api.GetConfigResponse{
		Code:      robot_api.GetConfigResponse_CODE_OK,
		NoticeUrl: apiImpl.bokerAddr + "robot/" + req.RobotId + "/",
		NoticeKey: noticeKey,
	}, nil
}

func (apiImpl *RobotApiImpl) KeepAlive(ctx context.Context, req *robot_api.KeepAliveRequest) (*robot_api.KeepAliveResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_api.KeepAliveResponse{
			Code:   robot_api.KeepAliveResponse_CODE_TOO_OLD_TIME,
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
		return &robot_api.KeepAliveResponse{
			Code:   robot_api.KeepAliveResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_api.KeepAliveResponse{
			Code:   robot_api.KeepAliveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.KeepAliveResponse{
			Code:   robot_api.KeepAliveResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_api.KeepAliveResponse{
			Code:   robot_api.KeepAliveResponse_CODE_WRONG_SIGN,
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
	return &robot_api.KeepAliveResponse{
		Code: robot_api.KeepAliveResponse_CODE_OK,
	}, nil
}
