package project_book_shelf_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_book_shelf_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_book_shelf_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectBookShelfApiImpl) AddBook(ctx context.Context, req *project_book_shelf_api.AddBookRequest) (*project_book_shelf_api.AddBookResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.AddBookResponse{
			Code:   project_book_shelf_api.AddBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.AddBookResponse{
			Code:   project_book_shelf_api.AddBookResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.AddBookResponse{
			Code:   project_book_shelf_api.AddBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_book_shelf_api.AddBookResponse{
			Code:   project_book_shelf_api.AddBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员，可以添加书本
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_book_shelf_api.AddBookResponse{
			Code:   project_book_shelf_api.AddBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查对应文件是否存在
	fsId := projectItem.EbookFsId
	if req.InStore {
		fsId, err = fs_dao.GlobalFsDao.GetBookStoreFs(ctx)
		if err != nil {
			return nil, err
		}
	}
	exist, err := fs_dao.FsFileDao.Exist(ctx, fsId, req.FileId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_book_shelf_api.AddBookResponse{
			Code:   project_book_shelf_api.AddBookResponse_CODE_NO_BOOK_FILE,
			ErrMsg: "书籍文件不存在",
		}, nil
	}

	bookId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_book_shelf_dao.BookDao.Insert(sessCtx, &project_book_shelf_dao.BookInfoDbItem{
			BookId:       bookId,
			ProjectId:    req.ProjectId,
			BookTitle:    req.BookTitle,
			FileLocId:    req.FileId,
			CoverFileId:  req.CoverFileId,
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			InStore:      req.InStore,
		})
		if err != nil {
			return nil, err
		}
		return &project_book_shelf_api.AddBookResponse{
			Code:   project_book_shelf_api.AddBookResponse_CODE_OK,
			BookId: bookId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addAddBookEvent(sessionItem, projectItem, bookId, req.BookTitle, nowTime)
	return ret.(*project_book_shelf_api.AddBookResponse), nil
}

func (apiImpl *ProjectBookShelfApiImpl) UpdateBook(ctx context.Context, req *project_book_shelf_api.UpdateBookRequest) (*project_book_shelf_api.UpdateBookResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.UpdateBookResponse{
			Code:   project_book_shelf_api.UpdateBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.UpdateBookResponse{
			Code:   project_book_shelf_api.UpdateBookResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.UpdateBookResponse{
			Code:   project_book_shelf_api.UpdateBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_book_shelf_api.UpdateBookResponse{
			Code:   project_book_shelf_api.UpdateBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员，可以更新书本
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_book_shelf_api.UpdateBookResponse{
			Code:   project_book_shelf_api.UpdateBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	bookItem, err := project_book_shelf_dao.BookDao.Get(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return &project_book_shelf_api.UpdateBookResponse{
			Code:   project_book_shelf_api.UpdateBookResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}
	if bookItem.InStore {
		return &project_book_shelf_api.UpdateBookResponse{
			Code:   project_book_shelf_api.UpdateBookResponse_CODE_NOT_ALLOW,
			ErrMsg: "不允许修改书籍标题",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_book_shelf_dao.BookDao.Update(sessCtx, req.BookId, req.ProjectId, req.BookTitle)
		if err != nil {
			return nil, err
		}
		return &project_book_shelf_api.UpdateBookResponse{
			Code: project_book_shelf_api.UpdateBookResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_book_shelf_api.UpdateBookResponse), nil
}

func (apiImpl *ProjectBookShelfApiImpl) ListBook(ctx context.Context, req *project_book_shelf_api.ListBookRequest) (*project_book_shelf_api.ListBookResponse, error) {
	emptyList := []*project_book_shelf_api.BookInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.ListBookResponse{
			Code:     project_book_shelf_api.ListBookResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	//检测权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.ListBookResponse{
			Code:     project_book_shelf_api.ListBookResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.ListBookResponse{
			Code:     project_book_shelf_api.ListBookResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := project_book_shelf_dao.BookDao.Count(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	bookItemList, err := project_book_shelf_dao.BookDao.List(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, bookItem := range bookItemList {
		memberUserIdList = append(memberUserIdList, bookItem.CreateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	infoList := []*project_book_shelf_api.BookInfo{}
	for _, bookItem := range bookItemList {
		info := bookItem.ToBookInfo()
		memberInfo, ok := memberInfoMap[bookItem.CreateUserId]
		if ok {
			info.CreateDisplayName = memberInfo.DisplayName
			info.CreateLogoUri = memberInfo.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &project_book_shelf_api.ListBookResponse{
		Code:       project_book_shelf_api.ListBookResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *ProjectBookShelfApiImpl) QueryByFileId(ctx context.Context, req *project_book_shelf_api.QueryByFileIdRequest) (*project_book_shelf_api.QueryByFileIdResponse, error) {
	emptyList := []string{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.QueryByFileIdResponse{
			Code:       project_book_shelf_api.QueryByFileIdResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			BookIdList: emptyList,
		}, nil
	}
	//检测权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.QueryByFileIdResponse{
			Code:       project_book_shelf_api.QueryByFileIdResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			BookIdList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.QueryByFileIdResponse{
			Code:       project_book_shelf_api.QueryByFileIdResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			BookIdList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	bookIdList, err := project_book_shelf_dao.BookDao.QueryByStoreFileId(ctx, req.ProjectId, req.FileIdInStore)
	if err != nil {
		return nil, err
	}

	return &project_book_shelf_api.QueryByFileIdResponse{
		Code:       project_book_shelf_api.QueryByFileIdResponse_CODE_OK,
		BookIdList: bookIdList,
	}, nil
}

func (apiImpl *ProjectBookShelfApiImpl) GetBook(ctx context.Context, req *project_book_shelf_api.GetBookRequest) (*project_book_shelf_api.GetBookResponse, error) {
	emptyInfo := &project_book_shelf_api.BookInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.GetBookResponse{
			Code:   project_book_shelf_api.GetBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	//检测权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.GetBookResponse{
			Code:   project_book_shelf_api.GetBookResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.GetBookResponse{
			Code:   project_book_shelf_api.GetBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	bookItem, err := project_book_shelf_dao.BookDao.Get(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return &project_book_shelf_api.GetBookResponse{
			Code:   project_book_shelf_api.GetBookResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
			Info:   emptyInfo,
		}, nil
	}
	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{bookItem.CreateUserId})
	if err != nil {
		return nil, err
	}
	//生成结果
	info := bookItem.ToBookInfo()
	if len(memberInfoList) > 0 {
		info.CreateDisplayName = memberInfoList[0].DisplayName
		info.CreateLogoUri = memberInfoList[0].LogoUri
	}
	return &project_book_shelf_api.GetBookResponse{
		Code: project_book_shelf_api.GetBookResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *ProjectBookShelfApiImpl) RemoveBook(ctx context.Context, req *project_book_shelf_api.RemoveBookRequest) (*project_book_shelf_api.RemoveBookResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.RemoveBookResponse{
			Code:   project_book_shelf_api.RemoveBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.RemoveBookResponse{
			Code:   project_book_shelf_api.RemoveBookResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.RemoveBookResponse{
			Code:   project_book_shelf_api.RemoveBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_book_shelf_api.RemoveBookResponse{
			Code:   project_book_shelf_api.RemoveBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员，可以添加书本
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_book_shelf_api.RemoveBookResponse{
			Code:   project_book_shelf_api.RemoveBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	bookItem, err := project_book_shelf_dao.BookDao.Get(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return &project_book_shelf_api.RemoveBookResponse{
			Code:   project_book_shelf_api.RemoveBookResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_book_shelf_dao.BookDao.Remove(sessCtx, req.ProjectId, req.BookId)
		if err != nil {
			return nil, err
		}
		err = project_book_shelf_dao.MarkDao.RemoveByBook(sessCtx, req.ProjectId, req.BookId)
		if err != nil {
			return nil, err
		}
		err = project_book_shelf_dao.ReadLocDao.RemoveByBook(sessCtx, req.ProjectId, req.BookId)
		if err != nil {
			return nil, err
		}
		return &project_book_shelf_api.RemoveBookResponse{
			Code: project_book_shelf_api.RemoveBookResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveBookEvent(sessionItem, projectItem, req.BookId, bookItem.BookTitle)
	return ret.(*project_book_shelf_api.RemoveBookResponse), nil
}
