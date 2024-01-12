package project_doc_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/comment_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_doc_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas/api-server/dao/watch_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_comment_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_doc_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_entry_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_watch_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

// 创建文档
func (apiImpl *ProjectDocApiImpl) CreateDoc(ctx context.Context, req *project_doc_api.CreateDocRequest) (*project_doc_api.CreateDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.CreateDocResponse{
			Code:   project_doc_api.CreateDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.CreateDocResponse{
			Code:   project_doc_api.CreateDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.CreateDocResponse{
			Code:   project_doc_api.CreateDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.CreateDocResponse{
			Code:   project_doc_api.CreateDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	docId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocContentDao.Insert(sessCtx, &project_doc_dao.DocContentDbItem{
			DocId:   docId,
			Content: req.BaseInfo.Content,
		})
		if err != nil {
			return nil, err
		}
		//处理历史记录
		err = project_doc_dao.ContentHistoryDao.Insert(sessCtx, &project_doc_dao.ContentHistoryDbItem{
			DocId:        docId,
			TimeStamp:    nowTime,
			Content:      req.BaseInfo.Content,
			UpdateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		err = apiImpl.removeUnNeedHistory(sessCtx, docId)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.CreateDocResponse{
			Code:  project_doc_api.CreateDocResponse_CODE_OK,
			DocId: docId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_doc_api.CreateDocResponse), nil
}

// 更新文档内容
func (apiImpl *ProjectDocApiImpl) UpdateDocContent(ctx context.Context, req *project_doc_api.UpdateDocContentRequest) (*project_doc_api.UpdateDocContentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.DocId, req.ProjectId)
	if err != nil {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC) {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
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
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查编辑状态
	editInfo, ok := dao.CacheDao.GetDocEdit(ctx, req.DocId)
	if !ok {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if editInfo.ProjectId != req.ProjectId || editInfo.DocId != req.DocId || editInfo.EditUserId != sessionItem.UserId {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docContentItem, err := project_doc_dao.DocContentDao.Get(ctx, req.DocId)
	if err != nil {
		return nil, err
	}
	//不保存重复内容
	if req.Content == docContentItem.Content {
		dao.CacheDao.RemoveDocEdit(ctx, req.DocId)
		return &project_doc_api.UpdateDocContentResponse{
			Code: project_doc_api.UpdateDocContentResponse_CODE_OK,
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocContentDao.Update(sessCtx, req.DocId, req.Content)
		if err != nil {
			return nil, err
		}
		err = project_entry_dao.EntryDao.SetUpdateInfo(sessCtx, req.DocId, req.ProjectId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		//处理历史记录
		err = project_doc_dao.ContentHistoryDao.Insert(sessCtx, &project_doc_dao.ContentHistoryDbItem{
			DocId:        req.DocId,
			TimeStamp:    nowTime,
			Content:      req.Content,
			UpdateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		err = apiImpl.removeUnNeedHistory(sessCtx, req.DocId)
		if err != nil {
			return nil, err
		}

		return &project_doc_api.UpdateDocContentResponse{
			Code: project_doc_api.UpdateDocContentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}

	return ret.(*project_doc_api.UpdateDocContentResponse), nil
}

// 获取文档
func (apiImpl *ProjectDocApiImpl) GetDoc(ctx context.Context, req *project_doc_api.GetDocRequest) (*project_doc_api.GetDocResponse, error) {
	emptyDoc := &project_doc_api.Doc{
		BaseInfo: &project_doc_api.BaseDoc{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Doc:    emptyDoc,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Doc:    emptyDoc,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Doc:    emptyDoc,
		}, nil
	} else if err != nil {
		return nil, err
	}

	contentItem, err := project_doc_dao.DocContentDao.Get(ctx, req.DocId)
	if err != nil {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			Doc:    emptyDoc,
		}, nil
	}

	return &project_doc_api.GetDocResponse{
		Code: project_doc_api.GetDocResponse_CODE_OK,
		Doc: &project_doc_api.Doc{
			DocId: contentItem.DocId,
			BaseInfo: &project_doc_api.BaseDoc{
				Content: contentItem.Content,
			},
		},
	}, nil
}

// 删除文档
func (apiImpl *ProjectDocApiImpl) RemoveDoc(ctx context.Context, req *project_doc_api.RemoveDocRequest) (*project_doc_api.RemoveDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.DocId, req.ProjectId)
	if err != nil {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC) {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	if !entryItem.MarkRemove {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "文档未关闭",
		}, nil
	}
	//只有管理员和文档创建者可以删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || entryItem.CreateUserId == sessionItem.UserId) {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除入口
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.DocId, req.ProjectId)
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
		//删除内容
		err = project_doc_dao.DocContentDao.Remove(sessCtx, req.DocId)
		if err != nil {
			return nil, err
		}
		//删除历史
		err = project_doc_dao.ContentHistoryDao.RemoveByDoc(sessCtx, req.DocId)
		if err != nil {
			return nil, err
		}
		//删除关注
		err = watch_dao.MyWatchDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_ENTRY), req.DocId)
		if err != nil {
			return nil, err
		}
		//删除未读评论通知
		err = comment_dao.UnReadDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY), req.DocId)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.RemoveDocResponse{
			Code: project_doc_api.RemoveDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	api_common.AddRemoveEntryEvent(sessionItem, projectItem, entryItem, time.Now().UnixNano()/1e6)
	return ret.(*project_doc_api.RemoveDocResponse), nil
}

// 开始更新文档内容
func (apiImpl *ProjectDocApiImpl) StartUpdateDoc(ctx context.Context, req *project_doc_api.StartUpdateDocRequest) (*project_doc_api.StartUpdateDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.DocId, req.ProjectId)
	if err != nil {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC) {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	canUpdate := false
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || entryItem.CreateUserId == sessionItem.UserId || entryItem.EntryPerm.UpdateForAll {
		canUpdate = true
	}

	for _, userId := range entryItem.EntryPerm.ExtraUpdateUserIdList {
		if userId == sessionItem.UserId {
			canUpdate = true
			break
		}
	}
	if entryItem.MarkRemove {
		canUpdate = false
	}

	if !canUpdate {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查是否有其他人在编辑

	editInfo, ok := dao.CacheDao.GetDocEdit(ctx, req.DocId)
	if ok {
		if editInfo.ProjectId != req.ProjectId || editInfo.EditUserId != sessionItem.UserId {
			return &project_doc_api.StartUpdateDocResponse{
				Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_PERMISSION, //FIXME
				ErrMsg: "没有权限",
			}, nil
		}
	}

	//创建cache对象
	err = dao.CacheDao.SetDocEdit(ctx, &dao.DocEditDbItem{
		ProjectId:  req.ProjectId,
		DocId:      req.DocId,
		EditUserId: sessionItem.UserId,
	})
	if err != nil {
		return nil, err
	}
	return &project_doc_api.StartUpdateDocResponse{
		Code: project_doc_api.StartUpdateDocResponse_CODE_OK,
	}, nil
}

// 持续更新文档内容(心跳)
func (apiImpl *ProjectDocApiImpl) KeepUpdateDoc(ctx context.Context, req *project_doc_api.KeepUpdateDocRequest) (*project_doc_api.KeepUpdateDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.KeepUpdateDocResponse{
			Code:       project_doc_api.KeepUpdateDocResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			KeepUpdate: false,
		}, nil
	}
	editInfo, ok := dao.CacheDao.GetDocEdit(ctx, req.DocId)
	if !ok {
		return &project_doc_api.KeepUpdateDocResponse{
			Code:       project_doc_api.KeepUpdateDocResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			KeepUpdate: false,
		}, nil
	}
	if editInfo.EditUserId != sessionItem.UserId {
		return &project_doc_api.KeepUpdateDocResponse{
			Code:       project_doc_api.KeepUpdateDocResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			KeepUpdate: false,
		}, nil
	}
	dao.CacheDao.KeepDocEdit(ctx, req.DocId)
	return &project_doc_api.KeepUpdateDocResponse{
		Code:       project_doc_api.KeepUpdateDocResponse_CODE_OK,
		KeepUpdate: true,
	}, nil
}

func (apiImpl *ProjectDocApiImpl) EndUpdateDoc(ctx context.Context, req *project_doc_api.EndUpdateDocRequest) (*project_doc_api.EndUpdateDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.EndUpdateDocResponse{
			Code:   project_doc_api.EndUpdateDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	editInfo, ok := dao.CacheDao.GetDocEdit(ctx, req.DocId)
	if !ok {
		return &project_doc_api.EndUpdateDocResponse{
			Code: project_doc_api.EndUpdateDocResponse_CODE_OK,
		}, nil
	}

	if editInfo.EditUserId != sessionItem.UserId {
		return &project_doc_api.EndUpdateDocResponse{
			Code:   project_doc_api.EndUpdateDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	dao.CacheDao.RemoveDocEdit(ctx, req.DocId)
	return &project_doc_api.EndUpdateDocResponse{
		Code: project_doc_api.EndUpdateDocResponse_CODE_OK,
	}, nil
}
