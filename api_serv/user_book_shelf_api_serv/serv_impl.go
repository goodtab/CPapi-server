package user_book_shelf_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/user_book_shelf_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/user_book_shelf_dao"
)

type UserBookShelfApiImpl struct {
	user_book_shelf_api.UnimplementedUserBookShelfApiServer
}

func (apiImpl *UserBookShelfApiImpl) SetReadLoc(ctx context.Context, req *user_book_shelf_api.SetReadLocRequest) (*user_book_shelf_api.SetReadLocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.SetReadLocResponse{
			Code:   user_book_shelf_api.SetReadLocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	//检查书籍是否存在
	exist, err := user_book_shelf_dao.BookDao.Exist(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_book_shelf_api.SetReadLocResponse{
			Code:   user_book_shelf_api.SetReadLocResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_book_shelf_dao.ReadLocDao.Set(sessCtx, &user_book_shelf_dao.ReadLocDbItem{
			BookId: req.BookId,
			UserId: sessionItem.UserId,
			CfiLoc: req.CfiLoc,
		})
		if err != nil {
			return nil, err
		}
		return &user_book_shelf_api.SetReadLocResponse{
			Code: user_book_shelf_api.SetReadLocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_book_shelf_api.SetReadLocResponse), nil
}

func (apiImpl *UserBookShelfApiImpl) GetReadLoc(ctx context.Context, req *user_book_shelf_api.GetReadLocRequest) (*user_book_shelf_api.GetReadLocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.GetReadLocResponse{
			Code:   user_book_shelf_api.GetReadLocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查书籍是否存在
	exist, err := user_book_shelf_dao.BookDao.Exist(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_book_shelf_api.GetReadLocResponse{
			Code:   user_book_shelf_api.GetReadLocResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}

	locItem, err := user_book_shelf_dao.ReadLocDao.Get(ctx, req.BookId, sessionItem.UserId)
	if err != nil {
		return &user_book_shelf_api.GetReadLocResponse{
			Code:   user_book_shelf_api.GetReadLocResponse_CODE_OK,
			CfiLoc: "",
		}, nil
	}
	return &user_book_shelf_api.GetReadLocResponse{
		Code:   user_book_shelf_api.GetReadLocResponse_CODE_OK,
		CfiLoc: locItem.CfiLoc,
	}, nil
}
