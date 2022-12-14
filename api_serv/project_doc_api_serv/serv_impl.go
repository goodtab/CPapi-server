package project_doc_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectDocApiImpl struct {
	project_doc_api.UnimplementedProjectDocApiServer
}

//关注文档
func (apiImpl *ProjectDocApiImpl) WatchDoc(ctx context.Context, req *project_doc_api.WatchDocRequest) (*project_doc_api.WatchDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.WatchDocResponse{
			Code:   project_doc_api.WatchDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.WatchDocResponse{
			Code:   project_doc_api.WatchDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.WatchDocResponse{
			Code:   project_doc_api.WatchDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.WatchDocResponse{
			Code:   project_doc_api.WatchDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.WatchDocResponse{
			Code:   project_doc_api.WatchDocResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.WatchDocResponse{
			Code:   project_doc_api.WatchDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	canRead := false
	if docItem.BaseInfo.DocPerm.ReadForAll {
		canRead = true
	} else {
		for _, userId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			if userId == sessionItem.UserId {
				canRead = true
			}
		}
	}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		canRead = true
	}
	if !canRead {
		return &project_doc_api.WatchDocResponse{
			Code:   project_doc_api.WatchDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := project_doc_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_doc_api.WatchDocResponse{
			Code: project_doc_api.WatchDocResponse_CODE_OK,
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.WatchInfoDao.Insert(sessCtx, &project_doc_dao.WatchInfoDbItem{
			UserId:     sessionItem.UserId,
			ProjectId:  req.ProjectId,
			DocSpaceId: req.DocSpaceId,
			DocId:      req.DocId,
		})
		if err != nil {
			return nil, err
		}
		return &project_doc_api.WatchDocResponse{
			Code: project_doc_api.WatchDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addWatchDocEvent(sessionItem, req, projectItem, docSpaceItem, docItem)
	return ret.(*project_doc_api.WatchDocResponse), nil
}

//取消关注文档
func (apiImpl *ProjectDocApiImpl) UnWatchDoc(ctx context.Context, req *project_doc_api.UnWatchDocRequest) (*project_doc_api.UnWatchDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.UnWatchDocResponse{
			Code:   project_doc_api.UnWatchDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.UnWatchDocResponse{
			Code:   project_doc_api.UnWatchDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.UnWatchDocResponse{
			Code:   project_doc_api.UnWatchDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.UnWatchDocResponse{
			Code:   project_doc_api.UnWatchDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.UnWatchDocResponse{
			Code:   project_doc_api.UnWatchDocResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.UnWatchDocResponse{
			Code:   project_doc_api.UnWatchDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	//检查是否已关注
	exist, err := project_doc_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.UnWatchDocResponse{
			Code: project_doc_api.UnWatchDocResponse_CODE_OK,
		}, nil
	}
	//取消关联
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.WatchInfoDao.Remove(sessCtx, sessionItem.UserId, req.ProjectId, req.DocSpaceId, req.DocId)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.UnWatchDocResponse{
			Code: project_doc_api.UnWatchDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUnWatchDocEvent(sessionItem, req, projectItem, docSpaceItem, docItem)
	return ret.(*project_doc_api.UnWatchDocResponse), nil
}
