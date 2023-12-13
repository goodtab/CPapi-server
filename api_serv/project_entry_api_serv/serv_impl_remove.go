package project_entry_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_entry_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
	"jihulab.com/linksaas/server/api-server/utils"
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
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if entryItem.EntryType == uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_FOLDER) {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "不能标记删除目录",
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
		apiImpl.addCloseEvent(sessionItem, req, projectItem, entryItem, nowTime)
	} else {
		apiImpl.addOpenEvent(sessionItem, req, projectItem, entryItem, nowTime)
	}
	return ret.(*project_entry_api.UpdateMarkRemoveResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) RemoveFolder(ctx context.Context, req *project_entry_api.RemoveFolderRequest) (*project_entry_api.RemoveFolderResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.RemoveFolderResponse{
			Code:   project_entry_api.RemoveFolderResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.RemoveFolderResponse{
			Code:   project_entry_api.RemoveFolderResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.RemoveFolderResponse{
			Code:   project_entry_api.RemoveFolderResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.FolderId, req.ProjectId)
	if err != nil {
		return &project_entry_api.RemoveFolderResponse{
			Code:   project_entry_api.RemoveFolderResponse_CODE_NO_FOLDER,
			ErrMsg: "目录不存在",
		}, nil
	}
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.RemoveFolderResponse{
			Code:   project_entry_api.RemoveFolderResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_FOLDER) {
		return &project_entry_api.RemoveFolderResponse{
			Code:   project_entry_api.RemoveFolderResponse_CODE_NO_FOLDER,
			ErrMsg: "不是目录节点",
		}, nil
	}

	count, err := project_entry_dao.EntryDao.Count(ctx, req.ProjectId, &project_entry_api.ListParam{
		FilterByFolderId: true,
		FolderId:         req.FolderId,
	}, []string{})
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return &project_entry_api.RemoveFolderResponse{
			Code:   project_entry_api.RemoveFolderResponse_CODE_HAS_CHILD,
			ErrMsg: "无法删除非空目录",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.FolderId, req.ProjectId)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.RemoveFolderResponse{
			Code: project_entry_api.RemoveFolderResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_entry_api.RemoveFolderResponse), nil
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
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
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
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.EntryId, req.ProjectId)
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
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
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
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.EntryId, req.ProjectId)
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
	return ret.(*project_entry_api.RemoveFileResponse), nil
}
