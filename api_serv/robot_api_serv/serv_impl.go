package robot_api_serv

import (
	"context"
	"strings"
	"time"

	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/robot_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/earthly_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/robot_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type RobotApiImpl struct {
	robot_api.UnimplementedRobotApiServer
	bokerAddr  string
	serverAddr string
}

func NewRobotApiImpl(bokerAddr, serverAddr string) *RobotApiImpl {
	if !strings.HasSuffix(bokerAddr, "/") {
		bokerAddr = bokerAddr + "/"
	}
	return &RobotApiImpl{
		bokerAddr:  bokerAddr,
		serverAddr: serverAddr,
	}
}

func (apiImpl *RobotApiImpl) Create(ctx context.Context, req *robot_api.CreateRequest) (*robot_api.CreateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_api.CreateResponse{
			Code:   robot_api.CreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_api.CreateResponse{
			Code:   robot_api.CreateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_api.CreateResponse{
			Code:   robot_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_api.CreateResponse{
			Code:   robot_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_api.CreateResponse{
			Code:   robot_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	robotId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//创建robot记录
		err = robot_dao.RobotInfoDao.Insert(sessCtx, &robot_dao.RobotInfoDbItem{
			RobotId:   robotId,
			ProjectId: req.ProjectId,
			BasicInfo: robot_dao.BasicRobotInfoDbItem{
				Name: req.BasicInfo.Name,
			},
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
			Token:        uniuri.NewLenChars(32, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")),
			RobotVersion: "",
			RobotCap:     robot_dao.RobotCapDbItem{},
			MetricCount:  0,
		})
		if err != nil {
			return nil, err
		}
		//创建访问权限记录
		for _, memberUserId := range req.AccessUserIdList {
			err = robot_dao.AccessPermDao.Insert(sessCtx, &robot_dao.AccessPermDbItem{
				RobotId:      robotId,
				ProjectId:    req.ProjectId,
				MemberUserId: memberUserId,
				TimeStamp:    nowTime,
			})
			if err != nil {
				return nil, err
			}
		}

		return &robot_api.CreateResponse{
			Code:    robot_api.CreateResponse_CODE_OK,
			RobotId: robotId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.AddCreateEvent(sessionItem, req, projectItem, robotId, nowTime)
	return ret.(*robot_api.CreateResponse), nil
}

func (apiImpl *RobotApiImpl) UpdateBasicInfo(ctx context.Context, req *robot_api.UpdateBasicInfoRequest) (*robot_api.UpdateBasicInfoResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_api.UpdateBasicInfoResponse{
			Code:   robot_api.UpdateBasicInfoResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_api.UpdateBasicInfoResponse{
			Code:   robot_api.UpdateBasicInfoResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_api.UpdateBasicInfoResponse{
			Code:   robot_api.UpdateBasicInfoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_api.UpdateBasicInfoResponse{
			Code:   robot_api.UpdateBasicInfoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_api.UpdateBasicInfoResponse{
			Code:   robot_api.UpdateBasicInfoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查robot是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.UpdateBasicInfoResponse{
			Code:   robot_api.UpdateBasicInfoResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	if robotItem.BasicInfo.Name == req.BasicInfo.Name {
		return &robot_api.UpdateBasicInfoResponse{
			Code: robot_api.UpdateBasicInfoResponse_CODE_OK,
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = robot_dao.RobotInfoDao.UpdateBasicInfo(sessCtx, req.ProjectId, req.RobotId,
			&robot_dao.BasicRobotInfoDbItem{
				Name: req.BasicInfo.Name,
			},
			sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_api.UpdateBasicInfoResponse{
			Code: robot_api.UpdateBasicInfoResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.AddUpdateEvent(sessionItem, req, projectItem, robotItem, nowTime)
	return ret.(*robot_api.UpdateBasicInfoResponse), nil
}

func (apiImpl *RobotApiImpl) AddAccessUser(ctx context.Context, req *robot_api.AddAccessUserRequest) (*robot_api.AddAccessUserResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_api.AddAccessUserResponse{
			Code:   robot_api.AddAccessUserResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_api.AddAccessUserResponse{
			Code:   robot_api.AddAccessUserResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_api.AddAccessUserResponse{
			Code:   robot_api.AddAccessUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_api.AddAccessUserResponse{
			Code:   robot_api.AddAccessUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_api.AddAccessUserResponse{
			Code:   robot_api.AddAccessUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查robot是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.AddAccessUserResponse{
			Code:   robot_api.AddAccessUserResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}

	exist, err := robot_dao.AccessPermDao.Exist(ctx, req.RobotId, req.ProjectId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &robot_api.AddAccessUserResponse{
			Code: robot_api.AddAccessUserResponse_CODE_OK,
		}, nil
	}
	//检查member是否是项目成员
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{req.MemberUserId})
	if err != nil {
		return nil, err
	}
	if len(memberInfoList) == 0 || memberInfoList[0].Leaved {
		return &robot_api.AddAccessUserResponse{
			Code:   robot_api.AddAccessUserResponse_CODE_NO_MEMBER,
			ErrMsg: "目标成员不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = robot_dao.AccessPermDao.Insert(sessCtx, &robot_dao.AccessPermDbItem{
			RobotId:      req.RobotId,
			ProjectId:    req.ProjectId,
			MemberUserId: req.MemberUserId,
			TimeStamp:    nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &robot_api.AddAccessUserResponse{
			Code: robot_api.AddAccessUserResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.AddAddAccessUserEvent(sessionItem, req, projectItem, robotItem, memberInfoList[0], nowTime)
	return ret.(*robot_api.AddAccessUserResponse), nil
}

func (apiImpl *RobotApiImpl) RemoveAccessUser(ctx context.Context, req *robot_api.RemoveAccessUserRequest) (*robot_api.RemoveAccessUserResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_api.RemoveAccessUserResponse{
			Code:   robot_api.RemoveAccessUserResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_api.RemoveAccessUserResponse{
			Code:   robot_api.RemoveAccessUserResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_api.RemoveAccessUserResponse{
			Code:   robot_api.RemoveAccessUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_api.RemoveAccessUserResponse{
			Code:   robot_api.RemoveAccessUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_api.RemoveAccessUserResponse{
			Code:   robot_api.RemoveAccessUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.RemoveAccessUserResponse{
			Code:   robot_api.RemoveAccessUserResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	exist, err := robot_dao.AccessPermDao.Exist(ctx, req.RobotId, req.ProjectId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &robot_api.RemoveAccessUserResponse{
			Code: robot_api.RemoveAccessUserResponse_CODE_OK,
		}, nil
	}

	//检查member是否是项目成员
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{req.MemberUserId})
	if err != nil {
		return nil, err
	}
	if len(memberInfoList) == 0 || memberInfoList[0].Leaved {
		return &robot_api.RemoveAccessUserResponse{
			Code:   robot_api.RemoveAccessUserResponse_CODE_NO_MEMBER,
			ErrMsg: "目标成员不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = robot_dao.AccessPermDao.Remove(sessCtx, req.RobotId, req.ProjectId, req.MemberUserId)
		if err != nil {
			return nil, err
		}
		return &robot_api.RemoveAccessUserResponse{
			Code: robot_api.RemoveAccessUserResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.AddRemoveAccessUserEvent(sessionItem, req, projectItem, robotItem, memberInfoList[0], nowTime)
	return ret.(*robot_api.RemoveAccessUserResponse), nil
}

func (apiImpl *RobotApiImpl) List(ctx context.Context, req *robot_api.ListRequest) (*robot_api.ListResponse, error) {
	emptyList := []*robot_api.RobotInfo{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_api.ListResponse{
			Code:      robot_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			RobotList: emptyList,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_api.ListResponse{
			Code:      robot_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			RobotList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_api.ListResponse{
			Code:      robot_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			RobotList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	robotItemList := []*robot_dao.RobotInfoDbItem{}
	count := uint32(0)
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		count, err = robot_dao.RobotInfoDao.Count(ctx, req.ProjectId)
		if err != nil {
			return nil, err
		}
		robotItemList, err = robot_dao.RobotInfoDao.List(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
		if err != nil {
			return nil, err
		}
	} else {
		robotIdList, err := robot_dao.AccessPermDao.DistinctRobotId(ctx, req.ProjectId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		count = uint32(len(robotIdList))
		robotItemList, err = robot_dao.RobotInfoDao.ListById(ctx, req.ProjectId, robotIdList, int64(req.Offset), int64(req.Limit))
		if err != nil {
			return nil, err
		}
	}
	//列出访问权限
	robotIdList := []string{}
	for _, robotItem := range robotItemList {
		robotIdList = append(robotIdList, robotItem.RobotId)
	}
	accessItemList, err := robot_dao.AccessPermDao.ListByRobot(ctx, req.ProjectId, robotIdList)
	if err != nil {
		return nil, err
	}
	//按机器人ID分组
	accessItemMap := map[string][]string{}
	for _, accessItem := range accessItemList {
		tmpList := accessItemMap[accessItem.RobotId]
		if tmpList == nil {
			tmpList = []string{}
		}
		tmpList = append(tmpList, accessItem.MemberUserId)
		accessItemMap[accessItem.RobotId] = tmpList
	}
	//获取用户信息
	memberInfoList, err := api_common.ListMemberInfo(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//组装数据
	robotList := []*robot_api.RobotInfo{}
	for _, robotItem := range robotItemList {
		online, _ := dao.CacheDao.ExistRobot(ctx, robotItem.RobotId) //skip error check
		accessMemberIdList := accessItemMap[robotItem.RobotId]
		if accessMemberIdList == nil {
			accessMemberIdList = []string{}
		}
		canMetric := apiImpl.calcCanMetric(sessionItem, accessMemberIdList, projectItem, roleItem)
		robotInfo := robotItem.ToRobotInfo(accessMemberIdList, canMetric, online)
		createMember, ok := memberInfoMap[robotItem.CreateUserId]
		if ok {
			robotInfo.CreateDisplayName = createMember.DisplayName
			robotInfo.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[robotItem.UpdateUserId]
		if ok {
			robotInfo.UpdateDisplayName = updateMember.DisplayName
			robotInfo.UpdateLogoUri = updateMember.LogoUri
		}
		robotList = append(robotList, robotInfo)
	}
	return &robot_api.ListResponse{
		Code:       robot_api.ListResponse_CODE_OK,
		TotalCount: count,
		RobotList:  robotList,
	}, nil
}

func (apiImpl *RobotApiImpl) calcCanMetric(
	sessionItem *dao.SessionDbItem,
	accessMemberIdList []string,
	projectItem *project_dao.ProjectInfoDbItem,
	roleItem *project_dao.RoleInfoDbItem) bool {
	if sessionItem.UserId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin {
		return true
	}
	for _, memberId := range accessMemberIdList {
		if memberId == sessionItem.UserId {
			return true
		}
	}
	return false
}

func (apiImpl *RobotApiImpl) Get(ctx context.Context, req *robot_api.GetRequest) (*robot_api.GetResponse, error) {
	emptyInfo := &robot_api.RobotInfo{
		BasicInfo:          &robot_api.BasicRobotInfo{},
		AccessMemberIdList: []string{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_api.GetResponse{
			Code:   robot_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Robot:  emptyInfo,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_api.GetResponse{
			Code:   robot_api.GetResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Robot:  emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_api.GetResponse{
			Code:   robot_api.GetResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Robot:  emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.GetResponse{
			Code:   robot_api.GetResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
			Robot:  emptyInfo,
		}, nil
	}
	accessItemList, err := robot_dao.AccessPermDao.ListByRobot(ctx, req.ProjectId, []string{req.RobotId})
	if err != nil {
		return nil, err
	}
	accessMemberIdList := []string{}
	for _, accessItem := range accessItemList {
		accessMemberIdList = append(accessMemberIdList, accessItem.MemberUserId)
	}
	//对非管理员检查访问权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		match := false
		for _, accessItem := range accessItemList {
			if accessItem.MemberUserId == sessionItem.UserId {
				match = true
				break
			}
		}
		if !match {
			return &robot_api.GetResponse{
				Code:   robot_api.GetResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
				Robot:  emptyInfo,
			}, nil
		}
	}
	//获取用户信息
	memberInfoList, err := api_common.ListMemberInfo(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	online, _ := dao.CacheDao.ExistRobot(ctx, robotItem.RobotId) //skip error check
	userPerm := apiImpl.calcCanMetric(sessionItem, accessMemberIdList, projectItem, roleItem)
	robotInfo := robotItem.ToRobotInfo(accessMemberIdList, userPerm, online)
	createMember, ok := memberInfoMap[robotItem.CreateUserId]
	if ok {
		robotInfo.CreateDisplayName = createMember.DisplayName
		robotInfo.CreateLogoUri = createMember.LogoUri
	}
	updateMember, ok := memberInfoMap[robotItem.UpdateUserId]
	if ok {
		robotInfo.UpdateDisplayName = updateMember.DisplayName
		robotInfo.UpdateLogoUri = updateMember.LogoUri
	}
	return &robot_api.GetResponse{
		Code:  robot_api.GetResponse_CODE_OK,
		Robot: robotInfo,
	}, nil
}

func (apiImpl *RobotApiImpl) GetToken(ctx context.Context, req *robot_api.GetTokenRequest) (*robot_api.GetTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_api.GetTokenResponse{
			Code:   robot_api.GetTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_api.GetTokenResponse{
			Code:   robot_api.GetTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_api.GetTokenResponse{
			Code:   robot_api.GetTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//只有管理员有权限访问令牌
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_api.GetTokenResponse{
			Code:   robot_api.GetTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.GetTokenResponse{
			Code:   robot_api.GetTokenResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}
	return &robot_api.GetTokenResponse{
		Code:       robot_api.GetTokenResponse_CODE_OK,
		ServerAddr: apiImpl.serverAddr,
		Token:      robotItem.Token,
	}, nil
}

func (apiImpl *RobotApiImpl) RenewToken(ctx context.Context, req *robot_api.RenewTokenRequest) (*robot_api.RenewTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_api.RenewTokenResponse{
			Code:   robot_api.RenewTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_api.RenewTokenResponse{
			Code:   robot_api.RenewTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_api.RenewTokenResponse{
			Code:   robot_api.RenewTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_api.RenewTokenResponse{
			Code:   robot_api.RenewTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_api.RenewTokenResponse{
			Code:   robot_api.RenewTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查机器人是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.RenewTokenResponse{
			Code:   robot_api.RenewTokenResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}

	token := uniuri.NewLenChars(32, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = robot_dao.RobotInfoDao.UpdateToken(sessCtx, req.ProjectId, req.RobotId, token, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_api.RenewTokenResponse{
			Code:       robot_api.RenewTokenResponse_CODE_OK,
			ServerAddr: apiImpl.serverAddr,
			Token:      token,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.AddRenewTokenEvent(sessionItem, projectItem, robotItem, nowTime)
	return ret.(*robot_api.RenewTokenResponse), nil
}

func (apiImpl *RobotApiImpl) Remove(ctx context.Context, req *robot_api.RemoveRequest) (*robot_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_api.RemoveResponse{
			Code:   robot_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_api.RemoveResponse{
			Code:   robot_api.RemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_api.RemoveResponse{
			Code:   robot_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_api.RemoveResponse{
			Code:   robot_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_api.RemoveResponse{
			Code:   robot_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查robot是否存在
	robotItem, err := robot_dao.RobotInfoDao.Get(ctx, req.ProjectId, req.RobotId)
	if err != nil {
		return &robot_api.RemoveResponse{
			Code:   robot_api.RemoveResponse_CODE_NO_ROBOT,
			ErrMsg: "机器人不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除机器人
		err = robot_dao.RobotInfoDao.Remove(sessCtx, req.ProjectId, req.RobotId)
		if err != nil {
			return nil, err
		}
		//删除访问权限
		err = robot_dao.AccessPermDao.RemoveByRobot(sessCtx, req.ProjectId, req.RobotId)
		if err != nil {
			return nil, err
		}
		//删除metric记录
		err = robot_dao.MetricDao.RemoveByRobot(sessCtx, req.RobotId)
		//删除earthly的机器人关联
		err = earthly_dao.RobotLinkDao.RemoveByRobot(sessCtx, req.ProjectId, req.RobotId)
		if err != nil {
			return nil, err
		}
		return &robot_api.RemoveResponse{
			Code: robot_api.RemoveResponse_CODE_OK,
		}, nil

	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.AddRemoveEvent(sessionItem, projectItem, robotItem, nowTime)
	return ret.(*robot_api.RemoveResponse), nil
}
