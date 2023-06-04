package project_member_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_member_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectMemberApiImpl) CreateGoal(ctx context.Context, req *project_member_api.CreateGoalRequest) (*project_member_api.CreateGoalResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_member_api.CreateGoalResponse{
			Code:   project_member_api.CreateGoalResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_member_api.CreateGoalResponse{
			Code:   project_member_api.CreateGoalResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_member_api.CreateGoalResponse{
			Code:   project_member_api.CreateGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_member_api.CreateGoalResponse{
			Code:   project_member_api.CreateGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	goalId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//写入目标
		okrList := []project_dao.OkrDbItem{}
		for _, okr := range req.BasicInfo.OkrList {
			okrList = append(okrList, project_dao.OkrDbItem{
				Objective:     okr.Objective,
				KeyResultList: okr.KeyResultList,
			})
		}
		err = project_dao.GoalInfoDao.Insert(sessCtx, &project_dao.GoalInfoDbItem{
			GoalId:       goalId,
			ProjectId:    req.ProjectId,
			MemberUserId: sessionItem.UserId,
			BasicInfo: project_dao.BasicGoalInfoDbItem{
				FromTime: req.BasicInfo.FromTime,
				ToTime:   req.BasicInfo.ToTime,
				OkrList:  okrList,
			},
			CreateTime: nowTime,
			UpdateTime: nowTime,
			Lock:       false,
		})
		if err != nil {
			return nil, err
		}
		//设置最后目标ID
		err = project_dao.MemberInfoDao.SetLastGoalId(sessCtx, req.ProjectId, sessionItem.UserId, goalId)
		if err != nil {
			return nil, err
		}
		return &project_member_api.CreateGoalResponse{
			Code:   project_member_api.CreateGoalResponse_CODE_OK,
			GoalId: goalId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateGoalEvent(sessionItem, projectItem, req, goalId, nowTime)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_project.UpdateMemberNotice{
		ProjectId:    req.ProjectId,
		MemberUserId: sessionItem.UserId,
	})
	return ret.(*project_member_api.CreateGoalResponse), nil
}

func (apiImpl *ProjectMemberApiImpl) UpdateGoal(ctx context.Context, req *project_member_api.UpdateGoalRequest) (*project_member_api.UpdateGoalResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_member_api.UpdateGoalResponse{
			Code:   project_member_api.UpdateGoalResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, memberItem, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_member_api.UpdateGoalResponse{
			Code:   project_member_api.UpdateGoalResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_member_api.UpdateGoalResponse{
			Code:   project_member_api.UpdateGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_member_api.UpdateGoalResponse{
			Code:   project_member_api.UpdateGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	goalItem, err := project_dao.GoalInfoDao.Get(ctx, req.ProjectId, req.GoalId)
	if err != nil {
		return &project_member_api.UpdateGoalResponse{
			Code:   project_member_api.UpdateGoalResponse_CODE_NO_GOAL,
			ErrMsg: "目标不存在",
		}, nil
	}

	if goalItem.MemberUserId != sessionItem.UserId {
		return &project_member_api.UpdateGoalResponse{
			Code:   project_member_api.UpdateGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if memberItem.LastGoalId != req.GoalId {
		return &project_member_api.UpdateGoalResponse{
			Code:   project_member_api.UpdateGoalResponse_CODE_NOT_LAST_GOAL,
			ErrMsg: "只能修改最后一个目标",
		}, nil
	}
	//检查是否是锁定状态
	if goalItem.Lock {
		return &project_member_api.UpdateGoalResponse{
			Code:   project_member_api.UpdateGoalResponse_CODE_IN_LOCK,
			ErrMsg: "目标处于锁定状态",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		okrList := []project_dao.OkrDbItem{}
		for _, okr := range req.BasicInfo.OkrList {
			okrList = append(okrList, project_dao.OkrDbItem{
				Objective:     okr.Objective,
				KeyResultList: okr.KeyResultList,
			})
		}
		err = project_dao.GoalInfoDao.UpdateBasicInfo(sessCtx, req.ProjectId, goalItem.MemberUserId, req.GoalId,
			&project_dao.BasicGoalInfoDbItem{
				FromTime: req.BasicInfo.FromTime,
				ToTime:   req.BasicInfo.ToTime,
				OkrList:  okrList,
			}, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_member_api.UpdateGoalResponse{
			Code: project_member_api.UpdateGoalResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	if err == nil {
		apiImpl.addUpdateGoalEvent(sessionItem, projectItem, req, nowTime)
	}
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_project.UpdateMemberNotice{
		ProjectId:    req.ProjectId,
		MemberUserId: goalItem.MemberUserId,
	})
	return ret.(*project_member_api.UpdateGoalResponse), nil
}

func (apiImpl *ProjectMemberApiImpl) ListGoal(ctx context.Context, req *project_member_api.ListGoalRequest) (*project_member_api.ListGoalResponse, error) {
	emptyList := []*project_member_api.GoalInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_member_api.ListGoalResponse{
			Code:     project_member_api.ListGoalResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			GoalList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_member_api.ListGoalResponse{
			Code:     project_member_api.ListGoalResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			GoalList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_member_api.ListGoalResponse{
			Code:     project_member_api.ListGoalResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			GoalList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if sessionItem.UserId != req.MemberUserId {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.MemberUserId, true, false)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_member_api.ListGoalResponse{
				Code:     project_member_api.ListGoalResponse_CODE_NO_MEMBER,
				ErrMsg:   "项目成员不存在",
				GoalList: emptyList,
			}, nil
		}
	}

	count, err := project_dao.GoalInfoDao.CountByMember(ctx, req.ProjectId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	goalItemList, err := project_dao.GoalInfoDao.ListByMember(ctx, req.ProjectId, req.MemberUserId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfo(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	goalList := []*project_member_api.GoalInfo{}
	for _, goalItem := range goalItemList {
		goal := goalItem.ToGoalInfo()
		memberInfo, ok := memberInfoMap[goalItem.MemberUserId]
		if ok {
			goal.MemberDisplayName = memberInfo.DisplayName
			goal.MemberLogoUri = memberInfo.LogoUri
		}
		goalList = append(goalList, goal)
	}
	return &project_member_api.ListGoalResponse{
		Code:       project_member_api.ListGoalResponse_CODE_OK,
		TotalCount: count,
		GoalList:   goalList,
	}, nil
}

func (apiImpl *ProjectMemberApiImpl) RemoveGoal(ctx context.Context, req *project_member_api.RemoveGoalRequest) (*project_member_api.RemoveGoalResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_member_api.RemoveGoalResponse{
			Code:   project_member_api.RemoveGoalResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, memberItem, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_member_api.RemoveGoalResponse{
			Code:   project_member_api.RemoveGoalResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_member_api.RemoveGoalResponse{
			Code:   project_member_api.RemoveGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if memberItem.LastGoalId == req.GoalId {
		return &project_member_api.RemoveGoalResponse{
			Code:   project_member_api.RemoveGoalResponse_CODE_NOT_ALLOW,
			ErrMsg: "只能删除历史目标",
		}, nil
	}

	golaItem, err := project_dao.GoalInfoDao.Get(ctx, req.ProjectId, req.GoalId)
	if err != nil {
		return &project_member_api.RemoveGoalResponse{
			Code:   project_member_api.RemoveGoalResponse_CODE_NO_GOAL,
			ErrMsg: "目标不存在",
		}, nil
	}
	//只有管理员和自己可以删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || golaItem.MemberUserId == sessionItem.UserId) {
		return &project_member_api.RemoveGoalResponse{
			Code:   project_member_api.RemoveGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查是否是锁定状态
	if golaItem.Lock {
		return &project_member_api.RemoveGoalResponse{
			Code:   project_member_api.RemoveGoalResponse_CODE_IN_LOCK,
			ErrMsg: "目标处于锁定状态",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.GoalInfoDao.Remove(sessCtx, req.ProjectId, req.GoalId)
		if err != nil {
			return nil, err
		}
		return &project_member_api.RemoveGoalResponse{
			Code: project_member_api.RemoveGoalResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	apiImpl.addRemoveGoalEvent(sessionItem, projectItem, golaItem, nowTime)
	return ret.(*project_member_api.RemoveGoalResponse), nil
}

func (apiImpl *ProjectMemberApiImpl) LockGoal(ctx context.Context, req *project_member_api.LockGoalRequest) (*project_member_api.LockGoalResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_member_api.LockGoalResponse{
			Code:   project_member_api.LockGoalResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, memberItem, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_member_api.LockGoalResponse{
			Code:   project_member_api.LockGoalResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_member_api.LockGoalResponse{
			Code:   project_member_api.LockGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_member_api.LockGoalResponse{
			Code:   project_member_api.LockGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	goalItem, err := project_dao.GoalInfoDao.Get(ctx, req.ProjectId, req.GoalId)
	if err != nil {
		return &project_member_api.LockGoalResponse{
			Code:   project_member_api.LockGoalResponse_CODE_NO_GOAL,
			ErrMsg: "目标不存在",
		}, nil
	}
	if goalItem.Lock {
		return &project_member_api.LockGoalResponse{
			Code: project_member_api.LockGoalResponse_CODE_OK,
		}, nil
	}

	userItem, err := user_dao.UserInfoDao.Get(ctx, goalItem.MemberUserId)
	if err != nil {
		return nil, err
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.GoalInfoDao.UpdateLock(sessCtx, req.ProjectId, goalItem.MemberUserId, req.GoalId, true, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_member_api.LockGoalResponse{
			Code: project_member_api.LockGoalResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addLockGoalEvent(sessionItem, projectItem, goalItem, userItem, nowTime)
	if memberItem.LastGoalId == req.GoalId {
		api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_project.UpdateMemberNotice{
			ProjectId:    req.ProjectId,
			MemberUserId: goalItem.MemberUserId,
		})
	}
	return ret.(*project_member_api.LockGoalResponse), nil
}

func (apiImpl *ProjectMemberApiImpl) UnlockGoal(ctx context.Context, req *project_member_api.UnlockGoalRequest) (*project_member_api.UnlockGoalResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_member_api.UnlockGoalResponse{
			Code:   project_member_api.UnlockGoalResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, memberItem, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_member_api.UnlockGoalResponse{
			Code:   project_member_api.UnlockGoalResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_member_api.UnlockGoalResponse{
			Code:   project_member_api.UnlockGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_member_api.UnlockGoalResponse{
			Code:   project_member_api.UnlockGoalResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	goalItem, err := project_dao.GoalInfoDao.Get(ctx, req.ProjectId, req.GoalId)
	if err != nil {
		return &project_member_api.UnlockGoalResponse{
			Code:   project_member_api.UnlockGoalResponse_CODE_NO_GOAL,
			ErrMsg: "目标不存在",
		}, nil
	}
	if !goalItem.Lock {
		return &project_member_api.UnlockGoalResponse{
			Code: project_member_api.UnlockGoalResponse_CODE_OK,
		}, nil
	}

	userItem, err := user_dao.UserInfoDao.Get(ctx, goalItem.MemberUserId)
	if err != nil {
		return nil, err
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_dao.GoalInfoDao.UpdateLock(sessCtx, req.ProjectId, goalItem.MemberUserId, req.GoalId, false, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_member_api.UnlockGoalResponse{
			Code: project_member_api.UnlockGoalResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUnlockGoalEvent(sessionItem, projectItem, goalItem, userItem, nowTime)
	if memberItem.LastGoalId == req.GoalId {
		api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_project.UpdateMemberNotice{
			ProjectId:    req.ProjectId,
			MemberUserId: goalItem.MemberUserId,
		})
	}
	return ret.(*project_member_api.UnlockGoalResponse), nil
}
