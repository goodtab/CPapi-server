package bookstore_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/bookstore_api"
	"jihulab.com/linksaas/server/api-server/dao/bookstore_dao"
)

type BookstoreApiImpl struct {
	bookstore_api.UnimplementedBookstoreApiServer
}

func (apiImpl *BookstoreApiImpl) ListCate(ctx context.Context, req *bookstore_api.ListCateRequest) (*bookstore_api.ListCateResponse, error) {
	cateItemList, err := bookstore_dao.CateDao.List(ctx)
	if err != nil {
		return nil, err
	}
	cateInfoList := []*bookstore_api.CateInfo{}
	for _, cateItem := range cateItemList {
		cateInfoList = append(cateInfoList, cateItem.ToCateInfo())
	}
	return &bookstore_api.ListCateResponse{
		Code:     bookstore_api.ListCateResponse_CODE_OK,
		CateList: cateInfoList,
	}, nil
}

func (apiImpl *BookstoreApiImpl) ListBook(ctx context.Context, req *bookstore_api.ListBookRequest) (*bookstore_api.ListBookResponse, error) {
	count, err := bookstore_dao.BookDao.Count(ctx, req.ListParam)
	if err != nil {
		return nil, err
	}
	bookItemList, err := bookstore_dao.BookDao.List(ctx, req.ListParam, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	cateItemList, err := bookstore_dao.CateDao.List(ctx)
	if err != nil {
		return nil, err
	}
	cateMap := map[string]string{}
	for _, cateItem := range cateItemList {
		cateMap[cateItem.CateId] = cateItem.CateName
	}

	infoList := []*bookstore_api.BookInfo{}
	for _, bookItem := range bookItemList {
		cateName := cateMap[bookItem.CateId]
		infoList = append(infoList, bookItem.ToBookInfo(cateName))
	}

	return &bookstore_api.ListBookResponse{
		Code:       bookstore_api.ListBookResponse_CODE_OK,
		TotalCount: count,
		BookList:   infoList,
	}, nil
}

func (apiImpl *BookstoreApiImpl) GetInstallInfo(ctx context.Context, req *bookstore_api.GetInstallInfoRequest) (*bookstore_api.GetInstallInfoResponse, error) {
	//TODO
	return nil, nil
}
