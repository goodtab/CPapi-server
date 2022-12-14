package project_book_shelf_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_book_shelf_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_book_shelf_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectBookShelfApiImpl struct {
	project_book_shelf_api.UnimplementedProjectBookShelfApiServer
}

func (apiImpl *ProjectBookShelfApiImpl) SetReadLoc(ctx context.Context, req *project_book_shelf_api.SetReadLocRequest) (*project_book_shelf_api.SetReadLocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.SetReadLocResponse{
			Code:   project_book_shelf_api.SetReadLocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.SetReadLocResponse{
			Code:   project_book_shelf_api.SetReadLocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.SetReadLocResponse{
			Code:   project_book_shelf_api.SetReadLocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := project_book_shelf_dao.BookDao.Exist(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_book_shelf_api.SetReadLocResponse{
			Code:   project_book_shelf_api.SetReadLocResponse_CODE_NO_BOOK,
			ErrMsg: "书本不存在",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_book_shelf_dao.ReadLocDao.Set(sessCtx, &project_book_shelf_dao.ReadLocDbItem{
			BookId:       req.BookId,
			MemberUserId: sessionItem.UserId,
			ProjectId:    req.ProjectId,
			CfiLoc:       req.CfiLoc,
		})
		if err != nil {
			return nil, err
		}
		return &project_book_shelf_api.SetReadLocResponse{
			Code: project_book_shelf_api.SetReadLocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_book_shelf_api.SetReadLocResponse), nil
}

func (apiImpl *ProjectBookShelfApiImpl) GetReadLoc(ctx context.Context, req *project_book_shelf_api.GetReadLocRequest) (*project_book_shelf_api.GetReadLocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.GetReadLocResponse{
			Code:   project_book_shelf_api.GetReadLocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.GetReadLocResponse{
			Code:   project_book_shelf_api.GetReadLocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.GetReadLocResponse{
			Code:   project_book_shelf_api.GetReadLocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := project_book_shelf_dao.BookDao.Exist(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_book_shelf_api.GetReadLocResponse{
			Code:   project_book_shelf_api.GetReadLocResponse_CODE_NO_BOOK,
			ErrMsg: "书本不存在",
		}, nil
	}

	locItem, err := project_book_shelf_dao.ReadLocDao.Get(ctx, req.ProjectId, req.BookId, sessionItem.UserId)
	if err != nil {
		return &project_book_shelf_api.GetReadLocResponse{
			Code:   project_book_shelf_api.GetReadLocResponse_CODE_OK,
			CfiLoc: "",
		}, nil
	}
	return &project_book_shelf_api.GetReadLocResponse{
		Code:   project_book_shelf_api.GetReadLocResponse_CODE_OK,
		CfiLoc: locItem.CfiLoc,
	}, nil
}
