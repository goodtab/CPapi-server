package admin_bookstore_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/bookstore_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/bookstore_dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
)

func (apiImpl *BookstoreAdminImpl) AddBook(ctx context.Context, req *bookstore_api.AdminAddBookRequest) (*bookstore_api.AdminAddBookResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &bookstore_api.AdminAddBookResponse{
			Code:   bookstore_api.AdminAddBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &bookstore_api.AdminAddBookResponse{
			Code:   bookstore_api.AdminAddBookResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.BookStore.AddBook {
		return &bookstore_api.AdminAddBookResponse{
			Code:   bookstore_api.AdminAddBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查分类
	exist, err := bookstore_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &bookstore_api.AdminAddBookResponse{
			Code:   bookstore_api.AdminAddBookResponse_CODE_NO_CATE,
			ErrMsg: "书籍分类不存在",
		}, nil
	}

	//检查文件是否存在
	bookStoreFsId, err := fs_dao.GlobalFsDao.GetBookStoreFs(ctx)
	if err != nil {
		return nil, err
	}
	exist, err = fs_dao.FsFileDao.Exist(ctx, bookStoreFsId, req.FileId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &bookstore_api.AdminAddBookResponse{
			Code:   bookstore_api.AdminAddBookResponse_CODE_NO_FILE,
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
		err = bookstore_dao.BookDao.Insert(sessCtx, &bookstore_dao.BookInfoDbItem{
			BookId:      bookId,
			BookTitle:   req.BookTitle,
			CateId:      req.CateId,
			FileId:      req.FileId,
			CoverFileId: req.CoverFileId,
			CreateTime:  nowTime,
			UpdateTime:  nowTime,
		})
		if err != nil {
			return nil, err
		}
		count, err := bookstore_dao.BookDao.Count(sessCtx, &bookstore_api.ListBookParam{
			FilterByCateId: true,
			CateId:         req.CateId,
		})
		if err != nil {
			return nil, err
		}
		err = bookstore_dao.CateDao.UpdateBookCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		return &bookstore_api.AdminAddBookResponse{
			Code:   bookstore_api.AdminAddBookResponse_CODE_OK,
			BookId: bookId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*bookstore_api.AdminAddBookResponse), nil
}

func (apiImpl *BookstoreAdminImpl) UpdateBook(ctx context.Context, req *bookstore_api.AdminUpdateBookRequest) (*bookstore_api.AdminUpdateBookResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &bookstore_api.AdminUpdateBookResponse{
			Code:   bookstore_api.AdminUpdateBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &bookstore_api.AdminUpdateBookResponse{
			Code:   bookstore_api.AdminUpdateBookResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.BookStore.UpdateBook {
		return &bookstore_api.AdminUpdateBookResponse{
			Code:   bookstore_api.AdminUpdateBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	bookItem, err := bookstore_dao.BookDao.Get(ctx, req.BookId)
	if err != nil {
		return &bookstore_api.AdminUpdateBookResponse{
			Code:   bookstore_api.AdminUpdateBookResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}
	if bookItem.CateId != req.CateId {
		exist, err := bookstore_dao.CateDao.Exist(ctx, req.CateId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &bookstore_api.AdminUpdateBookResponse{
				Code:   bookstore_api.AdminUpdateBookResponse_CODE_NO_CATE,
				ErrMsg: "书籍分类不存在",
			}, nil
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookstore_dao.BookDao.Update(sessCtx, req.BookId, req.BookTitle, req.CateId)
		if err != nil {
			return nil, err
		}
		if bookItem.CateId != req.CateId {
			oldCount, err := bookstore_dao.BookDao.Count(sessCtx, &bookstore_api.ListBookParam{
				FilterByCateId: true,
				CateId:         bookItem.CateId,
			})
			if err != nil {
				return nil, err
			}
			newCount, err := bookstore_dao.BookDao.Count(sessCtx, &bookstore_api.ListBookParam{
				FilterByCateId: true,
				CateId:         req.CateId,
			})
			if err != nil {
				return nil, err
			}
			err = bookstore_dao.CateDao.UpdateBookCount(sessCtx, bookItem.CateId, oldCount)
			if err != nil {
				return nil, err
			}
			err = bookstore_dao.CateDao.UpdateBookCount(sessCtx, req.CateId, newCount)
			if err != nil {
				return nil, err
			}
		}
		return &bookstore_api.AdminUpdateBookResponse{
			Code: bookstore_api.AdminUpdateBookResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*bookstore_api.AdminUpdateBookResponse), nil
}

func (apiImpl *BookstoreAdminImpl) SetBookExtra(ctx context.Context, req *bookstore_api.AdminSetBookExtraRequest) (*bookstore_api.AdminSetBookExtraResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &bookstore_api.AdminSetBookExtraResponse{
			Code:   bookstore_api.AdminSetBookExtraResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &bookstore_api.AdminSetBookExtraResponse{
			Code:   bookstore_api.AdminSetBookExtraResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !(adminUserCfg.Perm.BookStore.AddBook || adminUserCfg.Perm.BookStore.UpdateBook) {
		return &bookstore_api.AdminSetBookExtraResponse{
			Code:   bookstore_api.AdminSetBookExtraResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		tocList := []bookstore_dao.TocValueDbItem{}
		for _, toc := range req.TocList {
			tocList = append(tocList, bookstore_dao.TocValueDbItem{
				Level: toc.Level,
				Value: toc.Value,
			})
		}
		err = bookstore_dao.BookExtraDao.Set(sessCtx, &bookstore_dao.BookExtraInfoDBItem{
			BookId:  req.BookId,
			TocList: tocList,
		})
		if err != nil {
			return nil, err
		}
		return &bookstore_api.AdminSetBookExtraResponse{
			Code: bookstore_api.AdminSetBookExtraResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*bookstore_api.AdminSetBookExtraResponse), nil
}

func (apiImpl *BookstoreAdminImpl) RemoveBook(ctx context.Context, req *bookstore_api.AdminRemoveBookRequest) (*bookstore_api.AdminRemoveBookResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &bookstore_api.AdminRemoveBookResponse{
			Code:   bookstore_api.AdminRemoveBookResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &bookstore_api.AdminRemoveBookResponse{
			Code:   bookstore_api.AdminRemoveBookResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.BookStore.RemoveBook {
		return &bookstore_api.AdminRemoveBookResponse{
			Code:   bookstore_api.AdminRemoveBookResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	bookItem, err := bookstore_dao.BookDao.Get(ctx, req.BookId)
	if err != nil {
		return &bookstore_api.AdminRemoveBookResponse{
			Code:   bookstore_api.AdminRemoveBookResponse_CODE_NO_BOOK,
			ErrMsg: "书籍不存在",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookstore_dao.BookDao.Remove(sessCtx, req.BookId)
		if err != nil {
			return nil, err
		}
		err = bookstore_dao.BookExtraDao.Remove(sessCtx, req.BookId)
		if err != nil {
			return nil, err
		}
		count, err := bookstore_dao.BookDao.Count(sessCtx, &bookstore_api.ListBookParam{
			FilterByCateId: true,
			CateId:         bookItem.CateId,
		})
		if err != nil {
			return nil, err
		}
		err = bookstore_dao.CateDao.UpdateBookCount(sessCtx, bookItem.CateId, count)
		if err != nil {
			return nil, err
		}
		return &bookstore_api.AdminRemoveBookResponse{
			Code: bookstore_api.AdminRemoveBookResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*bookstore_api.AdminRemoveBookResponse), nil
}
