package robot_earthly_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/robot_earthly_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/earthly_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *RobotEarthlyApiImpl) CreateAction(ctx context.Context, req *robot_earthly_api.CreateActionRequest) (*robot_earthly_api.CreateActionResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.CreateActionResponse{
			Code:   robot_earthly_api.CreateActionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.CreateActionResponse{
			Code:   robot_earthly_api.CreateActionResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.CreateActionResponse{
			Code:   robot_earthly_api.CreateActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_earthly_api.CreateActionResponse{
			Code:   robot_earthly_api.CreateActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_earthly_api.CreateActionResponse{
			Code:   robot_earthly_api.CreateActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	repoItem, err := earthly_dao.RepoInfoDao.Get(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return &robot_earthly_api.CreateActionResponse{
			Code:   robot_earthly_api.CreateActionResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}

	actionId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		defItemList := []earthly_dao.ParamDefDbItem{}
		for _, pd := range req.BasicInfo.ParamDefList {
			defItemList = append(defItemList, earthly_dao.ParamDefDbItem{
				Name:         pd.Name,
				Desc:         pd.Desc,
				DefaultValue: pd.DefaultValue,
			})
		}
		err = earthly_dao.ActionDao.Insert(sessCtx, &earthly_dao.ActionInfoDbItem{
			ActionId:  actionId,
			RepoId:    req.RepoId,
			ProjectId: req.ProjectId,
			BasicInfo: earthly_dao.BasicActionInfoDbItem{
				ActionName:   req.BasicInfo.ActionName,
				LocalPath:    req.BasicInfo.LocalPath,
				Target:       req.BasicInfo.Target,
				ParamDefList: defItemList,
			},
			ExecCount:    0,
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = earthly_dao.RepoInfoDao.IncActionCount(sessCtx, req.ProjectId, req.RepoId)
		if err != nil {
			return nil, err
		}
		return &robot_earthly_api.CreateActionResponse{
			Code:     robot_earthly_api.CreateActionResponse_CODE_OK,
			ActionId: actionId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateActionEvent(sessionItem, req, projectItem, repoItem, actionId, nowTime)
	return ret.(*robot_earthly_api.CreateActionResponse), nil
}

func (apiImpl *RobotEarthlyApiImpl) ListAction(ctx context.Context, req *robot_earthly_api.ListActionRequest) (*robot_earthly_api.ListActionResponse, error) {
	emptyList := []*robot_earthly_api.ActionInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.ListActionResponse{
			Code:     robot_earthly_api.ListActionResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.ListActionResponse{
			Code:     robot_earthly_api.ListActionResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.ListActionResponse{
			Code:     robot_earthly_api.ListActionResponse_CODE_NO_PERMISSION,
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
		return &robot_earthly_api.ListActionResponse{
			Code:     robot_earthly_api.ListActionResponse_CODE_NO_REPO,
			ErrMsg:   "仓库不存在",
			InfoList: emptyList,
		}, nil
	}

	actionItemList, err := earthly_dao.ActionDao.List(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return nil, err
	}
	//获取成员信息
	memberUserIdList := []string{}
	for _, actionItem := range actionItemList {
		memberUserIdList = append(memberUserIdList, actionItem.CreateUserId)
		memberUserIdList = append(memberUserIdList, actionItem.UpdateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//生成结果
	infoList := []*robot_earthly_api.ActionInfo{}
	for _, actionItem := range actionItemList {
		info := actionItem.ToActionInfo()
		info.ArtifactUrl = apiImpl.atrifactUrl
		createMember, ok := memberInfoMap[actionItem.CreateUserId]
		if ok {
			info.CreateDisplayName = createMember.DisplayName
			info.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[actionItem.UpdateUserId]
		if ok {
			info.UpdateDisplayName = updateMember.DisplayName
			info.UpdateLogoUri = updateMember.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &robot_earthly_api.ListActionResponse{
		Code:     robot_earthly_api.ListActionResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *RobotEarthlyApiImpl) GetAction(ctx context.Context, req *robot_earthly_api.GetActionRequest) (*robot_earthly_api.GetActionResponse, error) {
	emptyInfo := &robot_earthly_api.ActionInfo{
		BasicInfo: &robot_earthly_api.BasicActionInfo{
			ParamDefList: []*robot_earthly_api.ParamDef{},
		},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.GetActionResponse{
			Code:   robot_earthly_api.GetActionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.GetActionResponse{
			Code:   robot_earthly_api.GetActionResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.GetActionResponse{
			Code:   robot_earthly_api.GetActionResponse_CODE_NO_PERMISSION,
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
		return &robot_earthly_api.GetActionResponse{
			Code:   robot_earthly_api.GetActionResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
			Info:   emptyInfo,
		}, nil
	}

	actionItem, err := earthly_dao.ActionDao.Get(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return &robot_earthly_api.GetActionResponse{
			Code:   robot_earthly_api.GetActionResponse_CODE_NO_ACTION,
			ErrMsg: "执行命令不存在",
			Info:   emptyInfo,
		}, nil
	}
	//获取成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{actionItem.CreateUserId, actionItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//生成结果
	info := actionItem.ToActionInfo()
	info.ArtifactUrl = apiImpl.atrifactUrl
	createMember, ok := memberInfoMap[actionItem.CreateUserId]
	if ok {
		info.CreateDisplayName = createMember.DisplayName
		info.CreateLogoUri = createMember.LogoUri
	}
	updateMember, ok := memberInfoMap[actionItem.UpdateUserId]
	if ok {
		info.UpdateDisplayName = updateMember.DisplayName
		info.UpdateLogoUri = updateMember.LogoUri
	}
	return &robot_earthly_api.GetActionResponse{
		Code: robot_earthly_api.GetActionResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *RobotEarthlyApiImpl) UpdateAction(ctx context.Context, req *robot_earthly_api.UpdateActionRequest) (*robot_earthly_api.UpdateActionResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.UpdateActionResponse{
			Code:   robot_earthly_api.UpdateActionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.UpdateActionResponse{
			Code:   robot_earthly_api.UpdateActionResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.UpdateActionResponse{
			Code:   robot_earthly_api.UpdateActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_earthly_api.UpdateActionResponse{
			Code:   robot_earthly_api.UpdateActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_earthly_api.UpdateActionResponse{
			Code:   robot_earthly_api.UpdateActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	repoItem, err := earthly_dao.RepoInfoDao.Get(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return &robot_earthly_api.UpdateActionResponse{
			Code:   robot_earthly_api.UpdateActionResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}
	actionItem, err := earthly_dao.ActionDao.Get(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return &robot_earthly_api.UpdateActionResponse{
			Code:   robot_earthly_api.UpdateActionResponse_CODE_NO_ACTION,
			ErrMsg: "执行命令不存在",
		}, nil
	}
	//检查是否需要更新
	if actionItem.BasicInfo.ActionName == req.BasicInfo.ActionName &&
		actionItem.BasicInfo.LocalPath == req.BasicInfo.LocalPath &&
		actionItem.BasicInfo.Target == req.BasicInfo.Target &&
		len(actionItem.BasicInfo.ParamDefList) == len(req.BasicInfo.ParamDefList) {
		allMatch := true
		for index, pd := range actionItem.BasicInfo.ParamDefList {
			if pd.Name != req.BasicInfo.ParamDefList[index].Name {
				allMatch = false
				break
			}
			if pd.Desc != req.BasicInfo.ParamDefList[index].Desc {
				allMatch = false
				break
			}
			if pd.DefaultValue != req.BasicInfo.ParamDefList[index].DefaultValue {
				allMatch = false
				break
			}
		}
		if allMatch { //不需要更新
			return &robot_earthly_api.UpdateActionResponse{
				Code: robot_earthly_api.UpdateActionResponse_CODE_OK,
			}, nil
		}
	}
	//更新
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		pdItemList := []earthly_dao.ParamDefDbItem{}
		for _, pd := range req.BasicInfo.ParamDefList {
			pdItemList = append(pdItemList, earthly_dao.ParamDefDbItem{
				Name:         pd.Name,
				Desc:         pd.Desc,
				DefaultValue: pd.DefaultValue,
			})
		}
		err = earthly_dao.ActionDao.UpdateBasicInfo(sessCtx, req.ProjectId, req.RepoId, req.ActionId, &earthly_dao.BasicActionInfoDbItem{
			ActionName:   req.BasicInfo.ActionName,
			LocalPath:    req.BasicInfo.LocalPath,
			Target:       req.BasicInfo.Target,
			ParamDefList: pdItemList,
		}, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &robot_earthly_api.UpdateActionResponse{
			Code: robot_earthly_api.UpdateActionResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateActionEvent(sessionItem, req, projectItem, repoItem, nowTime)
	return ret.(*robot_earthly_api.UpdateActionResponse), nil
}

func (apiImpl *RobotEarthlyApiImpl) RemoveAction(ctx context.Context, req *robot_earthly_api.RemoveActionRequest) (*robot_earthly_api.RemoveActionResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &robot_earthly_api.RemoveActionResponse{
			Code:   robot_earthly_api.RemoveActionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &robot_earthly_api.RemoveActionResponse{
			Code:   robot_earthly_api.RemoveActionResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &robot_earthly_api.RemoveActionResponse{
			Code:   robot_earthly_api.RemoveActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &robot_earthly_api.RemoveActionResponse{
			Code:   robot_earthly_api.RemoveActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &robot_earthly_api.RemoveActionResponse{
			Code:   robot_earthly_api.RemoveActionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	repoItem, err := earthly_dao.RepoInfoDao.Get(ctx, req.ProjectId, req.RepoId)
	if err != nil {
		return &robot_earthly_api.RemoveActionResponse{
			Code:   robot_earthly_api.RemoveActionResponse_CODE_NO_REPO,
			ErrMsg: "仓库不存在",
		}, nil
	}
	actionItem, err := earthly_dao.ActionDao.Get(ctx, req.ProjectId, req.RepoId, req.ActionId)
	if err != nil {
		return &robot_earthly_api.RemoveActionResponse{
			Code:   robot_earthly_api.RemoveActionResponse_CODE_NO_ACTION,
			ErrMsg: "执行命令不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		removed, err := earthly_dao.ActionDao.Remove(sessCtx, req.ProjectId, req.RepoId, req.ActionId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		if removed {
			err = earthly_dao.RepoInfoDao.DecActionCount(sessCtx, req.ProjectId, req.RepoId)
			if err != nil {
				return nil, err
			}
			err = earthly_dao.ExecInfoDao.RemoveByAction(sessCtx, req.ProjectId, req.RepoId, req.ActionId)
			if err != nil {
				return nil, err
			}
		}
		return &robot_earthly_api.RemoveActionResponse{
			Code: robot_earthly_api.RemoveActionResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveActionEvent(sessionItem, projectItem, repoItem, actionItem, nowTime)
	return ret.(*robot_earthly_api.RemoveActionResponse), nil
}
