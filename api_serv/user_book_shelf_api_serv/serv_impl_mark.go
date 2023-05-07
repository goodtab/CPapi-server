package user_book_shelf_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/user_book_shelf_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/user_book_shelf_dao"
)

func (apiImpl *UserBookShelfApiImpl) AddMark(ctx context.Context, req *user_book_shelf_api.AddMarkRequest) (*user_book_shelf_api.AddMarkResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.AddMarkResponse{
			Code:   user_book_shelf_api.AddMarkResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查书籍是否存在
	exist, err := user_book_shelf_dao.BookDao.Exist(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_book_shelf_api.AddMarkResponse{
			Code:   user_book_shelf_api.AddMarkResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	markId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_book_shelf_dao.MarkDao.Insert(sessCtx, &user_book_shelf_dao.MarkInfoDbItem{
			MarkId:      markId,
			BookId:      req.BookId,
			UserId:      sessionItem.UserId,
			MarkContent: req.MarkContent,
			CfiRange:    req.CfiRange,
			TimeStamp:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &user_book_shelf_api.AddMarkResponse{
			Code:   user_book_shelf_api.AddMarkResponse_CODE_OK,
			MarkId: markId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_book_shelf_api.AddMarkResponse), nil
}

func (apiImpl *UserBookShelfApiImpl) ListMark(ctx context.Context, req *user_book_shelf_api.ListMarkRequest) (*user_book_shelf_api.ListMarkResponse, error) {
	emptyList := []*user_book_shelf_api.MarkInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.ListMarkResponse{
			Code:     user_book_shelf_api.ListMarkResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}

	//检查书籍是否存在
	exist, err := user_book_shelf_dao.BookDao.Exist(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_book_shelf_api.ListMarkResponse{
			Code:     user_book_shelf_api.ListMarkResponse_CODE_NO_BOOK,
			ErrMsg:   "书籍不存在",
			InfoList: emptyList,
		}, nil
	}
	markItemList, err := user_book_shelf_dao.MarkDao.ListByBook(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return nil, err
	}
	infoList := []*user_book_shelf_api.MarkInfo{}
	for _, markItem := range markItemList {
		infoList = append(infoList, markItem.ToMarkInfo())
	}
	return &user_book_shelf_api.ListMarkResponse{
		Code:     user_book_shelf_api.ListMarkResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *UserBookShelfApiImpl) GetMark(ctx context.Context, req *user_book_shelf_api.GetMarkRequest) (*user_book_shelf_api.GetMarkResponse, error) {
	emptyInfo := &user_book_shelf_api.MarkInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.GetMarkResponse{
			Code:   user_book_shelf_api.GetMarkResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}

	//检查书籍是否存在
	exist, err := user_book_shelf_dao.BookDao.Exist(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_book_shelf_api.GetMarkResponse{
			Code:   user_book_shelf_api.GetMarkResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
			Info:   emptyInfo,
		}, nil
	}

	markItem, err := user_book_shelf_dao.MarkDao.Get(ctx, sessionItem.UserId, req.BookId, req.MarkId)
	if err != nil {
		return &user_book_shelf_api.GetMarkResponse{
			Code:   user_book_shelf_api.GetMarkResponse_CODE_NO_MARK,
			ErrMsg: "标注不存在",
			Info:   emptyInfo,
		}, nil
	}
	return &user_book_shelf_api.GetMarkResponse{
		Code: user_book_shelf_api.GetMarkResponse_CODE_OK,
		Info: markItem.ToMarkInfo(),
	}, nil
}

func (apiImpl *UserBookShelfApiImpl) RemoveMark(ctx context.Context, req *user_book_shelf_api.RemoveMarkRequest) (*user_book_shelf_api.RemoveMarkResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_book_shelf_api.RemoveMarkResponse{
			Code:   user_book_shelf_api.RemoveMarkResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查书籍是否存在
	exist, err := user_book_shelf_dao.BookDao.Exist(ctx, sessionItem.UserId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_book_shelf_api.RemoveMarkResponse{
			Code:   user_book_shelf_api.RemoveMarkResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}
	//检查标签是否存在
	exist, err = user_book_shelf_dao.MarkDao.Exist(ctx, sessionItem.UserId, req.BookId, req.MarkId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_book_shelf_api.RemoveMarkResponse{
			Code:   user_book_shelf_api.RemoveMarkResponse_CODE_NO_MARK,
			ErrMsg: "标注不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_book_shelf_dao.MarkDao.Remove(sessCtx, sessionItem.UserId, req.BookId, req.MarkId)
		if err != nil {
			return nil, err
		}
		return &user_book_shelf_api.RemoveMarkResponse{
			Code: user_book_shelf_api.RemoveMarkResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_book_shelf_api.RemoveMarkResponse), nil
}
