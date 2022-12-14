package robot_metric_api_serv

import (
	"context"
	"encoding/json"
	"math"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_robot"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/proto-gen-go/robot_metric_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/notice_serv"
	"jihulab.com/linksaas/server/api-server/utils"
)

//上传监控目标
func (apiImpl *RobotMetricApiImpl) UploadMetric(ctx context.Context, req *robot_metric_api.UploadMetricRequest) (*robot_metric_api.UploadMetricResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_metric_api.UploadMetricResponse{
			Code:   robot_metric_api.UploadMetricResponse_CODE_TOO_OLD_TIME,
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
		return &robot_metric_api.UploadMetricResponse{
			Code:   robot_metric_api.UploadMetricResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_metric_api.UploadMetricResponse{
			Code:   robot_metric_api.UploadMetricResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_metric_api.UploadMetricResponse{
			Code:   robot_metric_api.UploadMetricResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_metric_api.UploadMetricResponse{
			Code:   robot_metric_api.UploadMetricResponse_CODE_WRONG_SIGN,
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

	//写入数据库
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除所有metric
		err = robot_dao.MetricDao.RemoveByRobot(sessCtx, req.RobotId)
		if err != nil {
			return nil, err
		}
		//插入metric
		for index, metric := range req.MetricList {
			labelItemList := []robot_dao.MetricLabelDbItem{}
			for _, labelItem := range metric.LabelList {
				labelItemList = append(labelItemList, robot_dao.MetricLabelDbItem{
					Label:    labelItem.Label,
					Name:     labelItem.Name,
					UnitType: int32(labelItem.UnitType),
				})
			}
			err = robot_dao.MetricDao.Insert(sessCtx, &robot_dao.MetricDbItem{
				MetricId:  metric.MetricId,
				RobotId:   req.RobotId,
				Name:      metric.Name,
				LabelList: labelItemList,
				SortIndex: index,
			})
			if err != nil {
				return nil, err
			}
		}
		err = robot_dao.RobotInfoDao.UpdateMetricCount(sessCtx, req.ProjectId, req.RobotId, uint32(len(req.MetricList)))
		if err != nil {
			return nil, err
		}
		return &robot_metric_api.UploadMetricResponse{
			Code: robot_metric_api.UploadMetricResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*robot_metric_api.UploadMetricResponse), nil
}

//发送监控目标数据
func (apiImpl *RobotMetricApiImpl) SendMetricData(ctx context.Context, req *robot_metric_api.SendMetricDataRequest) (*robot_metric_api.SendMetricDataResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_metric_api.SendMetricDataResponse{
			Code:   robot_metric_api.SendMetricDataResponse_CODE_TOO_OLD_TIME,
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
		return &robot_metric_api.SendMetricDataResponse{
			Code:   robot_metric_api.SendMetricDataResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_metric_api.SendMetricDataResponse{
			Code:   robot_metric_api.SendMetricDataResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_metric_api.SendMetricDataResponse{
			Code:   robot_metric_api.SendMetricDataResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_metric_api.SendMetricDataResponse{
			Code:   robot_metric_api.SendMetricDataResponse_CODE_WRONG_SIGN,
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
	//TODO 检查是否是项目成员

	//写入redis
	err = dao.CacheDao.SetMetricData(ctx, req.RobotId, req.MemberUserId, req.ReqId, req.MetricData)
	if err != nil {
		return nil, err
	}
	//转发给用户
	err = notice_serv.PublishToUser(req.MemberUserId, &notices_robot.RespMetricDataNotice{
		ReqId: req.ReqId,
	})
	if err != nil {
		return nil, err
	}
	return &robot_metric_api.SendMetricDataResponse{
		Code: robot_metric_api.SendMetricDataResponse_CODE_OK,
	}, nil
}

//发送告警
func (apiImpl *RobotMetricApiImpl) SendAlarm(ctx context.Context, req *robot_metric_api.SendAlarmRequest) (*robot_metric_api.SendAlarmResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	if math.Abs(float64(nowTime)-float64(req.TimeStamp)) > (60.0 * 1000.0) { //时间相差一分钟以上
		return &robot_metric_api.SendAlarmResponse{
			Code:   robot_metric_api.SendAlarmResponse_CODE_TOO_OLD_TIME,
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
		return &robot_metric_api.SendAlarmResponse{
			Code:   robot_metric_api.SendAlarmResponse_CODE_SAME_RAMDOM_STR,
			ErrMsg: "随机字符串出现重复",
		}, nil
	}
	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_metric_api.SendAlarmResponse{
			Code:   robot_metric_api.SendAlarmResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_metric_api.SendAlarmResponse{
			Code:   robot_metric_api.SendAlarmResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	//验证签名
	sign := utils.GenRobotSign(req.RandomStr, robotItem.Token, req.TimeStamp)
	if sign != req.Sign {
		return &robot_metric_api.SendAlarmResponse{
			Code:   robot_metric_api.SendAlarmResponse_CODE_WRONG_SIGN,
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

	memberUserIdList, err := robot_dao.AccessPermDao.DistinctMemberId(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return nil, err
	}
	if len(memberUserIdList) == 0 {
		//无需发送告警
		return &robot_metric_api.SendAlarmResponse{
			Code: robot_metric_api.SendAlarmResponse_CODE_OK,
		}, nil
	}

	memberItemList, err := project_dao.MemberInfoDao.ListMemberById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}

	msgContent := map[string]interface{}{
		"type": "doc",
		"content": []interface{}{
			map[string]interface{}{
				"type": "paragraph",
				"content": []interface{}{
					map[string]interface{}{
						"type": "text",
						"text": req.AlarmContent,
					},
				},
			},
		},
	}

	content, err := json.Marshal(msgContent)
	if err != nil {
		return nil, err
	}

	msgId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//写入msg
		err = dao.MsgDataDao.Insert(sessCtx, &dao.MsgDataDBItem{
			MsgId:          msgId,
			Content:        string(content),
			CreateUserId:   req.RobotId,
			CreateUserType: int32(project_channel_api.SENDER_TYPE_SENDER_TYPE_ROBOT),
			CreateTime:     nowTime,
		})
		if err != nil {
			return nil, err
		}
		//写入对应的提到我的频道
		for _, memberItem := range memberItemList {
			err = channel_dao.MsgDao.Insert(sessCtx, &channel_dao.MsgDbItem{
				MsgId:     msgId,
				ChannelId: memberItem.ReminderChannelId,
				ProjectId: req.ProjectId,
				BasicMsg: channel_dao.BasicMsgDbItem{
					RefMsgId: "",
					RemindInfo: channel_dao.MsgReminderInfoDbItem{
						ReminderAll:       false,
						ExtraReminderList: []string{},
					},
					LinkType:   int32(project_channel_api.MSG_LINK_TYPE_MSG_LINK_ROBOT_METRIC),
					LinkDestId: req.RobotId,
				},
				SenderUserId:  req.RobotId,
				SenderType:    int32(project_channel_api.SENDER_TYPE_SENDER_TYPE_ROBOT),
				SendTime:      nowTime,
				HasUpdateTime: false,
				UpdateTime:    0,
			})
			if err != nil {
				return nil, err
			}
		}
		return &robot_metric_api.SendAlarmResponse{
			Code: robot_metric_api.SendAlarmResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	for _, memberItem := range memberItemList {
		api_common.SendNoticeToUser(ctx, memberItem.MemberUserId, &notices_project.NewMsgNotice{
			ProjectId: req.ProjectId,
			ChannelId: memberItem.ReminderChannelId,
		})
	}
	return ret.(*robot_metric_api.SendAlarmResponse), nil
}
