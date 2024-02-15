package project_entry_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/comment_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas/api-server/dao/watch_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/notices/notices_entry"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_comment_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_entry_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_watch_api"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *ProjectEntryApiImpl) UpdateMarkRemove(ctx context.Context, req *project_entry_api.UpdateMarkRemoveRequest) (*project_entry_api.UpdateMarkRemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
		}, nil
	}
	canUpdate := api_common.CheckEntryCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.EntryDao.UpdateMarkRemove(sessCtx, req.EntryId, req.ProjectId, req.MarkRemove)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code: project_entry_api.UpdateMarkRemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	nowTime := time.Now().UnixNano() / 1e6
	if req.MarkRemove {
		go apiImpl.addCloseEvent(sessionItem, req, projectItem, entryItem, nowTime)
	} else {
		go apiImpl.addOpenEvent(sessionItem, req, projectItem, entryItem, nowTime)
	}
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_entry.NewEntryNotice{
		ProjectId:    req.ProjectId,
		EntryId:      req.EntryId,
		CreateUserId: sessionItem.UserId,
	})
	return ret.(*project_entry_api.UpdateMarkRemoveResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) RemovePages(ctx context.Context, req *project_entry_api.RemovePagesRequest) (*project_entry_api.RemovePagesResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.RemovePagesResponse{
			Code:   project_entry_api.RemovePagesResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.RemovePagesResponse{
			Code:   project_entry_api.RemovePagesResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.RemovePagesResponse{
			Code:   project_entry_api.RemovePagesResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.RemovePagesResponse{
			Code:   project_entry_api.RemovePagesResponse_CODE_NO_ENTRY,
			ErrMsg: "静态页面不存在",
		}, nil
	}
	canUpdate := api_common.CheckEntryCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.RemovePagesResponse{
			Code:   project_entry_api.RemovePagesResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_PAGES) {
		return &project_entry_api.RemovePagesResponse{
			Code:   project_entry_api.RemovePagesResponse_CODE_NO_ENTRY,
			ErrMsg: "不是静态页面",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除内容入口
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.EntryId, req.ProjectId)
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
		err = watch_dao.MyWatchDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_ENTRY), req.EntryId)
		if err != nil {
			return nil, err
		}
		//删除未读评论通知
		err = comment_dao.UnReadDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY), req.EntryId)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.RemovePagesResponse{
			Code: project_entry_api.RemovePagesResponse_CODE_OK,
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
		EntryId:   req.EntryId,
	})
	return ret.(*project_entry_api.RemovePagesResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) RemoveFile(ctx context.Context, req *project_entry_api.RemoveFileRequest) (*project_entry_api.RemoveFileResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.RemoveFileResponse{
			Code:   project_entry_api.RemoveFileResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.RemoveFileResponse{
			Code:   project_entry_api.RemoveFileResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.RemoveFileResponse{
			Code:   project_entry_api.RemoveFileResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.RemoveFileResponse{
			Code:   project_entry_api.RemoveFileResponse_CODE_NO_ENTRY,
			ErrMsg: "文件不存在",
		}, nil
	}
	canUpdate := api_common.CheckEntryCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.RemoveFileResponse{
			Code:   project_entry_api.RemoveFileResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_FILE) {
		return &project_entry_api.RemoveFileResponse{
			Code:   project_entry_api.RemoveFileResponse_CODE_NO_ENTRY,
			ErrMsg: "不是文件",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除内容入口
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.EntryId, req.ProjectId)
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
		err = watch_dao.MyWatchDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_ENTRY), req.EntryId)
		if err != nil {
			return nil, err
		}
		//删除未读评论通知
		err = comment_dao.UnReadDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY), req.EntryId)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.RemoveFileResponse{
			Code: project_entry_api.RemoveFileResponse_CODE_OK,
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
		EntryId:   req.EntryId,
	})
	return ret.(*project_entry_api.RemoveFileResponse), nil
}
