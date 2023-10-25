package project_sprit_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_entry_api"
	"jihulab.com/linksaas/proto-gen-go/project_issue_api"
	"jihulab.com/linksaas/proto-gen-go/project_sprit_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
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

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.SpritDao.Insert(sessCtx, &issue_dao.SpritInfoDbItem{
			SpritId: spritId,
			BasicInfo: issue_dao.BasicSpritInfoDbItem{
				IssueListType:     uint32(req.BasicInfo.IssueListType),
				HideGanttPanel:    req.BasicInfo.HideGanttPanel,
				HideBurndownPanel: req.BasicInfo.HideBurndownPanel,
				HideStatPanel:     req.BasicInfo.HideStatPanel,
				HideSummaryPanel:  req.BasicInfo.HideSummaryPanel,
			},
			ProjectId:    req.ProjectId,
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
	exist, err := issue_dao.SpritDao.Exist(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return nil, err
	}
	if !exist {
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

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.SpritId, req.ProjectId)
	if err != nil {
		return &project_sprit_api.UpdateResponse{
			Code:   project_sprit_api.UpdateResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_SPRIT) {
		return &project_sprit_api.UpdateResponse{
			Code:   project_sprit_api.UpdateResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}

	hasUpdatePerm := false
	if entryItem.EntryPerm.UpdateForAll || projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || entryItem.CreateUserId == sessionItem.UserId {
		hasUpdatePerm = true
	}
	for _, userId := range entryItem.EntryPerm.ExtraUpdateUserIdList {
		if userId == sessionItem.UserId {
			hasUpdatePerm = true
			break
		}
	}
	if entryItem.MarkRemove {
		hasUpdatePerm = false
	}

	if !hasUpdatePerm {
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
		err = issue_dao.SpritDao.Update(sessCtx, req.ProjectId, req.SpritId, &issue_dao.BasicSpritInfoDbItem{
			IssueListType:     uint32(req.BasicInfo.IssueListType),
			HideGanttPanel:    req.BasicInfo.HideGanttPanel,
			HideBurndownPanel: req.BasicInfo.HideBurndownPanel,
			HideStatPanel:     req.BasicInfo.HideStatPanel,
			HideSummaryPanel:  req.BasicInfo.HideSummaryPanel,
		})
		if err != nil {
			return nil, err
		}
		err = project_entry_dao.EntryDao.SetUpdateInfo(sessCtx, req.SpritId, req.ProjectId, sessionItem.UserId, nowTime)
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
	return ret.(*project_sprit_api.UpdateResponse), nil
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
		BasicInfo: &project_sprit_api.BasicSpritInfo{},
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

	taskCount := uint32(0)
	bugCount := uint32(0)
	if len(stateItemList) > 0 {
		taskCount = stateItemList[0].TaskCount
		bugCount = stateItemList[0].BugCount
	}

	info := spritItem.ToSpritInfo(taskCount, bugCount)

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

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.SpritId, req.ProjectId)
	if err != nil {
		return &project_sprit_api.RemoveResponse{
			Code:   project_sprit_api.RemoveResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_SPRIT) {
		return &project_sprit_api.RemoveResponse{
			Code:   project_sprit_api.RemoveResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}
	if !entryItem.MarkRemove {
		return &project_sprit_api.RemoveResponse{
			Code:   project_sprit_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "迭代未关闭",
		}, nil
	}

	exist, err := issue_dao.SpritDao.Exist(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return nil, err
	}
	if !exist {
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
		err = issue_dao.SummaryItemDao.RemoveBySprit(sessCtx, req.SpritId)
		if err != nil {
			return nil, err
		}
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.SpritId, req.ProjectId)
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
	api_common.AddRemoveEntryEvent(sessionItem, projectItem, entryItem, time.Now().UnixNano()/1e6)
	return ret.(*project_sprit_api.RemoveResponse), nil
}
