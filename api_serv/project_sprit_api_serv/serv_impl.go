package project_sprit_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_issue_api"
	"jihulab.com/linksaas/proto-gen-go/project_sprit_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectSpritApiImpl struct {
	project_sprit_api.UnimplementedProjectSpritApiServer
}

func (apiImpl *ProjectSpritApiImpl) Create(ctx context.Context, req *project_sprit_api.CreateRequest) (*project_sprit_api.CreateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.CreateResponse{
			Code:   project_sprit_api.CreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.CreateResponse{
			Code:   project_sprit_api.CreateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.CreateResponse{
			Code:   project_sprit_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_sprit_api.CreateResponse{
			Code:   project_sprit_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	spritId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.SpritDao.Insert(sessCtx, &issue_dao.SpritInfoDbItem{
			SpritId: spritId,
			BasicInfo: issue_dao.BasicSpritInfoDbItem{
				Title:             req.BasicInfo.Title,
				StartTime:         req.BasicInfo.StartTime,
				EndTime:           req.BasicInfo.EndTime,
				NonWorkDayList:    req.BasicInfo.NonWorkDayList,
				IssueListType:     uint32(req.BasicInfo.IssueListType),
				HideDocPanel:      req.BasicInfo.HideDocPanel,
				HideGanttPanel:    req.BasicInfo.HideGanttPanel,
				HideBurndownPanel: req.BasicInfo.HideBurndownPanel,
				HideStatPanel:     req.BasicInfo.HideStatPanel,
				HideSummaryPanel:  req.BasicInfo.HideSummaryPanel,
				HideChannel:       req.BasicInfo.HideChannel,
			},
			ProjectId:    req.ProjectId,
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
			UpdateUserId: sessionItem.UserId,
			SummaryState: uint32(project_sprit_api.SUMMARY_STATE_SUMMARY_COLLECT),
		})
		if err != nil {
			return nil, err
		}
		err = issue_dao.SpritStateDao.Insert(sessCtx, &issue_dao.SpritStateDbItem{
			SpritId:        spritId,
			TaskCount:      0,
			TaskCountDirty: false,
			BugCount:       0,
			BugCountDirty:  false,
		})
		if err != nil {
			return nil, err
		}
		return &project_sprit_api.CreateResponse{
			Code:    project_sprit_api.CreateResponse_CODE_OK,
			SpritId: spritId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	apiImpl.addCreateEvent(sessionItem, req, projectItem, spritId, nowTime)
	return ret.(*project_sprit_api.CreateResponse), nil
}

func (apiImpl *ProjectSpritApiImpl) Update(ctx context.Context, req *project_sprit_api.UpdateRequest) (*project_sprit_api.UpdateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.UpdateResponse{
			Code:   project_sprit_api.UpdateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.UpdateResponse{
			Code:   project_sprit_api.UpdateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.UpdateResponse{
			Code:   project_sprit_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.UpdateResponse{
			Code:   project_sprit_api.UpdateResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_sprit_api.UpdateResponse{
			Code:   project_sprit_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := issue_dao.SpritDao.Update(sessCtx, req.ProjectId, req.SpritId, &issue_dao.BasicSpritInfoDbItem{
			Title:             req.BasicInfo.Title,
			StartTime:         req.BasicInfo.StartTime,
			EndTime:           req.BasicInfo.EndTime,
			NonWorkDayList:    req.BasicInfo.NonWorkDayList,
			IssueListType:     uint32(req.BasicInfo.IssueListType),
			HideDocPanel:      req.BasicInfo.HideDocPanel,
			HideGanttPanel:    req.BasicInfo.HideGanttPanel,
			HideBurndownPanel: req.BasicInfo.HideBurndownPanel,
			HideStatPanel:     req.BasicInfo.HideStatPanel,
			HideSummaryPanel:  req.BasicInfo.HideSummaryPanel,
			HideChannel:       req.BasicInfo.HideChannel,
		}, nowTime, sessionItem.UserId)
		if err != nil {
			return nil, err
		}

		return &project_sprit_api.UpdateResponse{
			Code: project_sprit_api.UpdateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_project.UpdateSpritNotice{
		ProjectId: req.ProjectId,
		SpritId:   req.SpritId,
	})
	apiImpl.addUpdateEvent(sessionItem, req, projectItem, spritItem, nowTime)
	return ret.(*project_sprit_api.UpdateResponse), nil
}

func (apiImpl *ProjectSpritApiImpl) List(ctx context.Context, req *project_sprit_api.ListRequest) (*project_sprit_api.ListResponse, error) {
	emptyList := []*project_sprit_api.SpritInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.ListResponse{
			Code:     project_sprit_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.ListResponse{
			Code:     project_sprit_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.ListResponse{
			Code:     project_sprit_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	count, err := issue_dao.SpritDao.Count(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	//列出关注的迭代
	watchItemList, err := issue_dao.WatchSpritInfoDao.ListByUser(ctx, sessionItem.UserId, req.ProjectId)
	if err != nil {
		return nil, err
	}
	tmpSpritIdList := []string{}
	watchMap := map[string]bool{}
	for _, watchItem := range watchItemList {
		watchMap[watchItem.SpritId] = true
		tmpSpritIdList = append(tmpSpritIdList, watchItem.SpritId)
	}

	var spritItemList []*issue_dao.SpritInfoDbItem
	if req.FilterByWatch {
		count = uint32(len(tmpSpritIdList))
		if count == 0 {
			spritItemList = []*issue_dao.SpritInfoDbItem{}
		} else {
			start := req.Offset
			if start >= count {
				start = count - 1
			}
			end := start + req.Limit
			if end > count {
				end = count
			}
			tmpSpritIdList = tmpSpritIdList[start:end]
			spritItemList, err = issue_dao.SpritDao.ListById(ctx, req.ProjectId, tmpSpritIdList)
			if err != nil {
				return nil, err
			}
		}
	} else {
		spritItemList, err = issue_dao.SpritDao.List(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
		if err != nil {
			return nil, err
		}
	}

	spritIdList := []string{}
	memberUserIdList := []string{}
	channelIdList := []string{}
	for _, spritItem := range spritItemList {
		spritIdList = append(spritIdList, spritItem.SpritId)
		memberUserIdList = append(memberUserIdList, spritItem.CreateUserId)
		memberUserIdList = append(memberUserIdList, spritItem.UpdateUserId)
		if spritItem.LinkChannelId != "" {
			channelIdList = append(channelIdList, spritItem.LinkChannelId)
		}
	}
	//获取状态信息
	stateItemList, err := apiImpl.listState(ctx, req.ProjectId, spritIdList)
	if err != nil {
		return nil, err
	}
	stateItemMap := map[string]*issue_dao.SpritStateDbItem{}
	for _, stateItem := range stateItemList {
		stateItemMap[stateItem.SpritId] = stateItem
	}
	//补充频道信息
	channelItemList, err := channel_dao.ChannelInfoDao.ListById(ctx, req.ProjectId, channelIdList)
	if err != nil {
		return nil, err
	}
	channelItemMap := map[string]*channel_dao.ChannelInfoDbItem{}
	for _, channelItem := range channelItemList {
		channelItemMap[channelItem.ChannelId] = channelItem
	}

	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	infoList := []*project_sprit_api.SpritInfo{}
	for _, spritItem := range spritItemList {
		taskCount := uint32(0)
		bugCount := uint32(0)
		stateItem, ok := stateItemMap[spritItem.SpritId]
		if ok {
			taskCount = stateItem.TaskCount
			bugCount = stateItem.BugCount
		}
		chanTitle := ""
		chanItem, ok := channelItemMap[spritItem.LinkChannelId]
		if ok {
			chanTitle = chanItem.BasicInfo.ChannelName
		}
		info := spritItem.ToSpritInfo(taskCount, bugCount, chanTitle)
		createMember, ok := memberInfoMap[spritItem.CreateUserId]
		if ok {
			info.CreateDisplayName = createMember.DisplayName
			info.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[spritItem.UpdateUserId]
		if ok {
			info.UpdateDisplayName = updateMember.DisplayName
			info.UpdateLogoUri = updateMember.LogoUri
		}
		info.MyWatch = watchMap[spritItem.SpritId]
		infoList = append(infoList, info)
	}
	return &project_sprit_api.ListResponse{
		Code:       project_sprit_api.ListResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *ProjectSpritApiImpl) listState(ctx context.Context, projectId string, spritIdList []string) ([]*issue_dao.SpritStateDbItem, error) {
	stateItemList, err := issue_dao.SpritStateDao.ListById(ctx, spritIdList)
	if err != nil {
		return nil, err
	}
	for _, stateItem := range stateItemList {
		if stateItem.BugCountDirty {
			count, err := issue_dao.IssueDao.Count(ctx, projectId, &project_issue_api.ListParam{
				FilterByIssueType: true,
				IssueType:         project_issue_api.ISSUE_TYPE_ISSUE_TYPE_BUG,
				FilterBySpritId:   true,
				SpritIdList:       []string{stateItem.SpritId},
			}, []string{})
			if err != nil {
				return nil, err
			}
			err = issue_dao.SpritStateDao.SetBugCount(ctx, stateItem.SpritId, count)
			if err != nil {
				return nil, err
			}
			stateItem.BugCount = count
			stateItem.BugCountDirty = false
		}
		if stateItem.TaskCountDirty {
			count, err := issue_dao.IssueDao.Count(ctx, projectId, &project_issue_api.ListParam{
				FilterByIssueType: true,
				IssueType:         project_issue_api.ISSUE_TYPE_ISSUE_TYPE_TASK,
				FilterBySpritId:   true,
				SpritIdList:       []string{stateItem.SpritId},
			}, []string{})
			if err != nil {
				return nil, err
			}
			err = issue_dao.SpritStateDao.SetTaskCount(ctx, stateItem.SpritId, count)
			if err != nil {
				return nil, err
			}
			stateItem.TaskCount = count
			stateItem.TaskCountDirty = false
		}
	}
	return stateItemList, nil
}

func (apiImpl *ProjectSpritApiImpl) Get(ctx context.Context, req *project_sprit_api.GetRequest) (*project_sprit_api.GetResponse, error) {
	emptyInfo := &project_sprit_api.SpritInfo{
		BasicInfo: &project_sprit_api.BasicSpritInfo{
			NonWorkDayList: []int64{},
		},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.GetResponse{
			Code:   project_sprit_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.GetResponse{
			Code:   project_sprit_api.GetResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.GetResponse{
			Code:   project_sprit_api.GetResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.GetResponse{
			Code:   project_sprit_api.GetResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
			Info:   emptyInfo,
		}, nil
	}
	stateItemList, err := apiImpl.listState(ctx, req.ProjectId, []string{req.SpritId})
	if err != nil {
		return nil, err
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{spritItem.CreateUserId, spritItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	taskCount := uint32(0)
	bugCount := uint32(0)
	if len(stateItemList) > 0 {
		taskCount = stateItemList[0].TaskCount
		bugCount = stateItemList[0].BugCount
	}
	chanTitle := ""
	if spritItem.LinkChannelId != "" {
		chanItemList, err := channel_dao.ChannelInfoDao.ListById(ctx, req.ProjectId, []string{spritItem.LinkChannelId})
		if err != nil {
			return nil, err
		}
		if len(chanItemList) > 0 {
			chanTitle = chanItemList[0].BasicInfo.ChannelName
		}
	}

	myWatch, err := issue_dao.WatchSpritInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.SpritId)
	if err != nil {
		return nil, err
	}

	info := spritItem.ToSpritInfo(taskCount, bugCount, chanTitle)
	createMember, ok := memberInfoMap[spritItem.CreateUserId]
	if ok {
		info.CreateDisplayName = createMember.DisplayName
		info.CreateLogoUri = createMember.LogoUri
	}
	updateMember, ok := memberInfoMap[spritItem.UpdateUserId]
	if ok {
		info.UpdateDisplayName = updateMember.DisplayName
		info.UpdateLogoUri = updateMember.LogoUri
	}
	info.MyWatch = myWatch

	return &project_sprit_api.GetResponse{
		Code: project_sprit_api.GetResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *ProjectSpritApiImpl) Remove(ctx context.Context, req *project_sprit_api.RemoveRequest) (*project_sprit_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.RemoveResponse{
			Code:   project_sprit_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.RemoveResponse{
			Code:   project_sprit_api.RemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.RemoveResponse{
			Code:   project_sprit_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_sprit_api.RemoveResponse{
			Code:   project_sprit_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_sprit_api.RemoveResponse{
			Code:   project_sprit_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.RemoveResponse{
			Code:   project_sprit_api.RemoveResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//清除issue里面的sprit关联
		err = issue_dao.IssueDao.ClearSprit(sessCtx, req.ProjectId, req.SpritId)
		if err != nil {
			return nil, err
		}
		err = issue_dao.SpritDao.Remove(sessCtx, req.ProjectId, req.SpritId)
		if err != nil {
			return nil, err
		}
		err = issue_dao.SpritStateDao.Remove(sessCtx, req.SpritId)
		if err != nil {
			return nil, err
		}
		err = issue_dao.SpritLinkDocDao.RemoveBySprit(sessCtx, req.ProjectId, req.SpritId)
		if err != nil {
			return nil, err
		}
		err = issue_dao.WatchSpritInfoDao.RemoveBySprit(sessCtx, req.ProjectId, req.SpritId)
		if err != nil {
			return nil, err
		}
		err = issue_dao.SummaryItemDao.RemoveBySprit(sessCtx, req.SpritId)
		if err != nil {
			return nil, err
		}
		return &project_sprit_api.RemoveResponse{
			Code: project_sprit_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveEvent(sessionItem, projectItem, spritItem)
	return ret.(*project_sprit_api.RemoveResponse), nil
}

func (apiImpl *ProjectSpritApiImpl) Watch(ctx context.Context, req *project_sprit_api.WatchRequest) (*project_sprit_api.WatchResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.WatchResponse{
			Code:   project_sprit_api.WatchResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.WatchResponse{
			Code:   project_sprit_api.WatchResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.WatchResponse{
			Code:   project_sprit_api.WatchResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_sprit_api.WatchResponse{
			Code:   project_sprit_api.WatchResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查迭代是否存在
	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.WatchResponse{
			Code:   project_sprit_api.WatchResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}
	//检查是否已经关注
	exist, err := issue_dao.WatchSpritInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.SpritId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_sprit_api.WatchResponse{
			Code: project_sprit_api.WatchResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.WatchSpritInfoDao.Insert(sessCtx, &issue_dao.WatchSpritInfoDbItem{
			UserId:    sessionItem.UserId,
			ProjectId: req.ProjectId,
			SpritId:   req.SpritId,
		})
		if err != nil {
			return nil, err
		}
		return &project_sprit_api.WatchResponse{
			Code: project_sprit_api.WatchResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录日志
	apiImpl.addWatchEvent(sessionItem, projectItem, spritItem)
	return ret.(*project_sprit_api.WatchResponse), nil
}

func (apiImpl *ProjectSpritApiImpl) UnWatch(ctx context.Context, req *project_sprit_api.UnWatchRequest) (*project_sprit_api.UnWatchResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.UnWatchResponse{
			Code:   project_sprit_api.UnWatchResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.UnWatchResponse{
			Code:   project_sprit_api.UnWatchResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.UnWatchResponse{
			Code:   project_sprit_api.UnWatchResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_sprit_api.UnWatchResponse{
			Code:   project_sprit_api.UnWatchResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查迭代是否存在
	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.UnWatchResponse{
			Code:   project_sprit_api.UnWatchResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}
	//检查是否已经关注
	exist, err := issue_dao.WatchSpritInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.SpritId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_sprit_api.UnWatchResponse{
			Code: project_sprit_api.UnWatchResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.WatchSpritInfoDao.Remove(sessCtx, sessionItem.UserId, req.ProjectId, req.SpritId)
		if err != nil {
			return nil, err
		}
		return &project_sprit_api.UnWatchResponse{
			Code: project_sprit_api.UnWatchResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUnWatchEvent(sessionItem, projectItem, spritItem)
	return ret.(*project_sprit_api.UnWatchResponse), nil
}
