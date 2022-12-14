package project_doc_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_doc"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

//创建文档空间
func (apiImpl *ProjectDocApiImpl) CreateDocSpace(ctx context.Context, req *project_doc_api.CreateDocSpaceRequest) (*project_doc_api.CreateDocSpaceResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.CreateDocSpaceResponse{
			Code:   project_doc_api.CreateDocSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.CreateDocSpaceResponse{
			Code:   project_doc_api.CreateDocSpaceResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.CreateDocSpaceResponse{
			Code:   project_doc_api.CreateDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.CreateDocSpaceResponse{
			Code:   project_doc_api.CreateDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.CreateDocSpaceResponse{
			Code:   project_doc_api.CreateDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	docSpaceId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocSpaceDao.Insert(sessCtx, &project_doc_dao.DocSpaceDbItem{
			DocSpaceId: docSpaceId,
			BaseInfo: project_doc_dao.BaseDocSpaceDbItem{
				Title: req.BaseInfo.Title,
			},
			ProjectId:      req.ProjectId,
			CreateTime:     nowTime,
			UpdateTime:     nowTime,
			CreateUserId:   sessionItem.UserId,
			DocCount:       0,
			Removed:        false,
			SystemDocSpace: false,
		})
		if err != nil {
			return nil, err
		}
		return &project_doc_api.CreateDocSpaceResponse{
			Code:       project_doc_api.CreateDocSpaceResponse_CODE_OK,
			DocSpaceId: docSpaceId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateSpaceEvent(sessionItem, req, projectItem, docSpaceId, nowTime)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_doc.NewDocSpaceNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: docSpaceId,
	})
	return ret.(*project_doc_api.CreateDocSpaceResponse), nil
}

//更新文档空间
func (apiImpl *ProjectDocApiImpl) UpdateDocSpace(ctx context.Context, req *project_doc_api.UpdateDocSpaceRequest) (*project_doc_api.UpdateDocSpaceResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.UpdateDocSpaceResponse{
			Code:   project_doc_api.UpdateDocSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.UpdateDocSpaceResponse{
			Code:   project_doc_api.UpdateDocSpaceResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.UpdateDocSpaceResponse{
			Code:   project_doc_api.UpdateDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.UpdateDocSpaceResponse{
			Code:   project_doc_api.UpdateDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.UpdateDocSpaceResponse{
			Code:   project_doc_api.UpdateDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.UpdateDocSpaceResponse{
			Code:   project_doc_api.UpdateDocSpaceResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	if docSpaceItem.SystemDocSpace {
		return &project_doc_api.UpdateDocSpaceResponse{
			Code:   project_doc_api.UpdateDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocSpaceDao.UpdateBaseInfo(sessCtx, req.ProjectId, req.DocSpaceId, &project_doc_dao.BaseDocSpaceDbItem{
			Title: req.BaseInfo.Title,
		})
		if err != nil {
			return nil, err
		}
		return &project_doc_api.UpdateDocSpaceResponse{
			Code: project_doc_api.UpdateDocSpaceResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateSpaceEvent(sessionItem, req, projectItem, docSpaceItem)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_doc.UpdateDocSpaceNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
	})
	return ret.(*project_doc_api.UpdateDocSpaceResponse), nil
}

//列出文档空间
func (apiImpl *ProjectDocApiImpl) ListDocSpace(ctx context.Context, req *project_doc_api.ListDocSpaceRequest) (*project_doc_api.ListDocSpaceResponse, error) {
	emptyList := []*project_doc_api.DocSpace{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.ListDocSpaceResponse{
			Code:         project_doc_api.ListDocSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			DocSpaceList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.ListDocSpaceResponse{
			Code:         project_doc_api.ListDocSpaceResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			DocSpaceList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.ListDocSpaceResponse{
			Code:         project_doc_api.ListDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			DocSpaceList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	tmpItemList, err := project_doc_dao.DocSpaceDao.List(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	//把系统空间放在最前
	sysSpaceItemList := []*project_doc_dao.DocSpaceDbItem{}
	nonSysSpaceItemList := []*project_doc_dao.DocSpaceDbItem{}
	for _, tmpItem := range tmpItemList {
		if tmpItem.SystemDocSpace {
			sysSpaceItemList = append(sysSpaceItemList, tmpItem)
		} else {
			nonSysSpaceItemList = append(nonSysSpaceItemList, tmpItem)
		}
	}
	sysSpaceItemList = append(sysSpaceItemList, nonSysSpaceItemList...)

	infoList := []*project_doc_api.DocSpace{}
	for _, docSpaceItem := range sysSpaceItemList {
		userPerm := apiImpl.calcSpaceUserPerm(sessionItem, projectItem, roleItem, docSpaceItem)
		infoList = append(infoList, docSpaceItem.ToDocSpace(userPerm))
	}
	return &project_doc_api.ListDocSpaceResponse{
		Code:         project_doc_api.ListDocSpaceResponse_CODE_OK,
		DocSpaceList: infoList,
	}, nil
}

func (apiImpl *ProjectDocApiImpl) calcSpaceUserPerm(sessionItem *dao.SessionDbItem,
	projectItem *project_dao.ProjectInfoDbItem,
	roleItem *project_dao.RoleInfoDbItem, docSpaceItem *project_doc_dao.DocSpaceDbItem) *project_doc_api.UserPerm {
	canUpdate := false
	canRemove := false
	if sessionItem.SessionId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin {
		canUpdate = true
		if docSpaceItem.DocCount == 0 {
			canRemove = true
		}
	}
	return &project_doc_api.UserPerm{
		CanUpdate: canUpdate,
		CanRemove: canRemove,
	}
}

//获取当个文档空间信息
func (apiImpl *ProjectDocApiImpl) GetDocSpace(ctx context.Context, req *project_doc_api.GetDocSpaceRequest) (*project_doc_api.GetDocSpaceResponse, error) {
	emptyDocSpace := &project_doc_api.DocSpace{
		BaseInfo: &project_doc_api.BaseDocSpace{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.GetDocSpaceResponse{
			Code:     project_doc_api.GetDocSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			DocSpace: emptyDocSpace,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.GetDocSpaceResponse{
			Code:     project_doc_api.GetDocSpaceResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			DocSpace: emptyDocSpace,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.GetDocSpaceResponse{
			Code:     project_doc_api.GetDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			DocSpace: emptyDocSpace,
		}, nil
	} else if err != nil {
		return nil, err
	}

	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.GetDocSpaceResponse{
			Code:     project_doc_api.GetDocSpaceResponse_CODE_NO_DOC_SPACE,
			ErrMsg:   "文档空间不存在",
			DocSpace: emptyDocSpace,
		}, nil
	}
	userPerm := apiImpl.calcSpaceUserPerm(sessionItem, projectItem, roleItem, docSpaceItem)
	return &project_doc_api.GetDocSpaceResponse{
		Code:     project_doc_api.GetDocSpaceResponse_CODE_OK,
		DocSpace: docSpaceItem.ToDocSpace(userPerm),
	}, nil
}

//删除文档空间
func (apiImpl *ProjectDocApiImpl) RemoveDocSpace(ctx context.Context, req *project_doc_api.RemoveDocSpaceRequest) (*project_doc_api.RemoveDocSpaceResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.RemoveDocSpaceResponse{
			Code:   project_doc_api.RemoveDocSpaceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.RemoveDocSpaceResponse{
			Code:   project_doc_api.RemoveDocSpaceResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.RemoveDocSpaceResponse{
			Code:   project_doc_api.RemoveDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.RemoveDocSpaceResponse{
			Code:   project_doc_api.RemoveDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	spaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.RemoveDocSpaceResponse{
			Code:   project_doc_api.RemoveDocSpaceResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	if spaceItem.SystemDocSpace {
		return &project_doc_api.RemoveDocSpaceResponse{
			Code:   project_doc_api.RemoveDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || spaceItem.CreateUserId == sessionItem.UserId) {
		return &project_doc_api.RemoveDocSpaceResponse{
			Code:   project_doc_api.RemoveDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if projectItem.DefaultDocSpaceId == req.DocSpaceId {
		return &project_doc_api.RemoveDocSpaceResponse{
			Code:   project_doc_api.RemoveDocSpaceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if spaceItem.DocCount > 0 {
		return &project_doc_api.RemoveDocSpaceResponse{
			Code:   project_doc_api.RemoveDocSpaceResponse_CODE_EXIST_DOC,
			ErrMsg: "还有文档在文档空间",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocSpaceDao.UpdateRemoveFlag(sessCtx, req.ProjectId, req.DocSpaceId, true)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.RemoveDocSpaceResponse{
			Code: project_doc_api.RemoveDocSpaceResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveSpaceEvent(sessionItem, projectItem, spaceItem)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_doc.RemoveDocSpaceNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
	})
	return ret.(*project_doc_api.RemoveDocSpaceResponse), nil
}
