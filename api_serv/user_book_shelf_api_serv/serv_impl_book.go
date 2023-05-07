package user_book_shelf_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/user_book_shelf_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_book_shelf_dao"
)

func (apiImpl *UserBookShelfApiImpl) AddBook(ctx context.Context, req *user_book_shelf_api.AddBookRequest) (*user_book_shelf_api.AddBookResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.AddBookResponse{
			Code:   user_book_shelf_api.AddBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查文件是否存在
	if !req.InStore {
		return &user_book_shelf_api.AddBookResponse{
			Code:   user_book_shelf_api.AddBookResponse_CODE_NO_BOOK_FILE,
			ErrMsg: "书籍文件不存在",
		}, nil
	}
	fsId, err := fs_dao.GlobalFsDao.GetBookStoreFs(ctx)
	if err != nil {
		return nil, err
	}
	exist, err := fs_dao.FsFileDao.Exist(ctx, fsId, req.FileId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_book_shelf_api.AddBookResponse{
			Code:   user_book_shelf_api.AddBookResponse_CODE_NO_BOOK_FILE,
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
		err = user_book_shelf_dao.BookDao.Insert(sessCtx, &user_book_shelf_dao.BookInfoDbItem{
			BookId:       bookId,
			UserId:       sessionItem.UserId,
			BookTitle:    req.BookTitle,
			FileLocId:    req.FileId,
			CoverFileId:  req.CoverFileId,
			CreateTime:   nowTime,
			LastReadTime: nowTime,
			InStore:      req.InStore,
		})
		if err != nil {
			return nil, err
		}
		return &user_book_shelf_api.AddBookResponse{
			Code:   user_book_shelf_api.AddBookResponse_CODE_OK,
			BookId: bookId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_book_shelf_api.AddBookResponse), nil
}

func (apiImpl *UserBookShelfApiImpl) UpdateBook(ctx context.Context, req *user_book_shelf_api.UpdateBookRequest) (*user_book_shelf_api.UpdateBookResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.UpdateBookResponse{
			Code:   user_book_shelf_api.UpdateBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	bookItem, err := user_book_shelf_dao.BookDao.Get(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return &user_book_shelf_api.UpdateBookResponse{
			Code:   user_book_shelf_api.UpdateBookResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}
	if bookItem.InStore {
		return &user_book_shelf_api.UpdateBookResponse{
			Code:   user_book_shelf_api.UpdateBookResponse_CODE_NOT_ALLOW,
			ErrMsg: "不允许修改书籍标题",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_book_shelf_dao.BookDao.Update(sessCtx, req.BookId, sessionItem.UserId, req.BookTitle)
		if err != nil {
			return nil, err
		}
		return &user_book_shelf_api.UpdateBookResponse{
			Code: user_book_shelf_api.UpdateBookResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_book_shelf_api.UpdateBookResponse), nil
}

func (apiImpl *UserBookShelfApiImpl) ListBook(ctx context.Context, req *user_book_shelf_api.ListBookRequest) (*user_book_shelf_api.ListBookResponse, error) {
	emptyList := []*user_book_shelf_api.BookInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.ListBookResponse{
			Code:     user_book_shelf_api.ListBookResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}

	count, err := user_book_shelf_dao.BookDao.Count(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	bookItemList, err := user_book_shelf_dao.BookDao.List(ctx, sessionItem.UserId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	infoList := []*user_book_shelf_api.BookInfo{}
	for _, bookItem := range bookItemList {
		infoList = append(infoList, bookItem.ToBookInfo())
	}

	return &user_book_shelf_api.ListBookResponse{
		Code:       user_book_shelf_api.ListBookResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *UserBookShelfApiImpl) QueryByFileId(ctx context.Context, req *user_book_shelf_api.QueryByFileIdRequest) (*user_book_shelf_api.QueryByFileIdResponse, error) {
	emptyList := []string{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.QueryByFileIdResponse{
			Code:       user_book_shelf_api.QueryByFileIdResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			BookIdList: emptyList,
		}, nil
	}

	bookIdList, err := user_book_shelf_dao.BookDao.QueryByStoreFileId(ctx, sessionItem.UserId, req.FileIdInStore)
	if err != nil {
		return nil, err
	}
	return &user_book_shelf_api.QueryByFileIdResponse{
		Code:       user_book_shelf_api.QueryByFileIdResponse_CODE_OK,
		BookIdList: bookIdList,
	}, nil
}

func (apiImpl *UserBookShelfApiImpl) GetBook(ctx context.Context, req *user_book_shelf_api.GetBookRequest) (*user_book_shelf_api.GetBookResponse, error) {
	emptyInfo := &user_book_shelf_api.BookInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.GetBookResponse{
			Code:   user_book_shelf_api.GetBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	bookItem, err := user_book_shelf_dao.BookDao.Get(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return &user_book_shelf_api.GetBookResponse{
			Code:   user_book_shelf_api.GetBookResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
			Info:   emptyInfo,
		}, nil
	}
	return &user_book_shelf_api.GetBookResponse{
		Code: user_book_shelf_api.GetBookResponse_CODE_OK,
		Info: bookItem.ToBookInfo(),
	}, nil
}

func (apiImpl *UserBookShelfApiImpl) RemoveBook(ctx context.Context, req *user_book_shelf_api.RemoveBookRequest) (*user_book_shelf_api.RemoveBookResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.RemoveBookResponse{
			Code:   user_book_shelf_api.RemoveBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	exist, err := user_book_shelf_dao.BookDao.Exist(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_book_shelf_api.RemoveBookResponse{
			Code:   user_book_shelf_api.RemoveBookResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_book_shelf_dao.BookDao.Remove(sessCtx, sessionItem.UserId, req.BookId)
		if err != nil {
			return nil, err
		}
		err = user_book_shelf_dao.MarkDao.RemoveByBook(sessCtx, sessionItem.UserId, req.BookId)
		if err != nil {
			return nil, err
		}
		err = user_book_shelf_dao.ReadLocDao.Remove(sessCtx, req.BookId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &user_book_shelf_api.RemoveBookResponse{
			Code: user_book_shelf_api.RemoveBookResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_book_shelf_api.RemoveBookResponse), nil
}
