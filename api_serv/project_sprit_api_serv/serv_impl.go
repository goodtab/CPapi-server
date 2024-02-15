package project_sprit_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/comment_dao"
	"atomgit.com/openlinksaas/api-server/dao/issue_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas/api-server/dao/watch_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/notices/notices_entry"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_comment_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_entry_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_issue_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_sprit_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_watch_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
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
			SpritId:      spritId,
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
	emptyInfo := &project_sprit_api.SpritInfo{}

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
		//删除内容入口
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.SpritId, req.ProjectId)
		if err != nil {
			return nil, err
		}
		//处理父目录状态
		if entryItem.ParentFolderId != "" {
			count, err := project_entry_dao.EntryDao.CountByParentFolder(sessCtx, req.ProjectId, entryItem.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = project_entry_dao.FolderDao.UpdateSubEntryCount(sessCtx, req.ProjectId, entryItem.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//删除关注
		err = watch_dao.MyWatchDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_ENTRY), req.SpritId)
		if err != nil {
			return nil, err
		}
		//删除未读评论通知
		err = comment_dao.UnReadDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY), req.SpritId)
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
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_entry.RemoveEntryNotice{
		ProjectId: req.ProjectId,
		EntryId:   req.SpritId,
	})
	return ret.(*project_sprit_api.RemoveResponse), nil
}
