package project_idea_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_idea_api"
)

func (apiImpl *ProjectIdeaApiImpl) ListStoreCate(ctx context.Context, req *project_idea_api.ListStoreCateRequest) (*project_idea_api.ListStoreCateResponse, error) {
	cateItemList, err := idea_dao.IdeaStoreCateDao.List(ctx)
	if err != nil {
		return nil, err
	}

	cateList := []*project_idea_api.IdeaStoreCate{}
	for _, cateItem := range cateItemList {
		cateList = append(cateList, cateItem.ToIdeaStoreCate())
	}

	return &project_idea_api.ListStoreCateResponse{
		Code:     project_idea_api.ListStoreCateResponse_CODE_OK,
		CateList: cateList,
	}, nil
}

func (apiImpl *ProjectIdeaApiImpl) ListStore(ctx context.Context, req *project_idea_api.ListStoreRequest) (*project_idea_api.ListStoreResponse, error) {
	exist, err := idea_dao.IdeaStoreCateDao.Exist(ctx, req.StoreCateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_idea_api.ListStoreResponse{
			Code:      project_idea_api.ListStoreResponse_CODE_NO_STORE_CATE,
			ErrMsg:    "知识点仓库分类不存在",
			StoreList: []*project_idea_api.IdeaStore{},
		}, nil
	}

	storeItemList, err := idea_dao.IdeaStoreDao.ListByCate(ctx, req.StoreCateId)
	if err != nil {
		return nil, err
	}
	storeList := []*project_idea_api.IdeaStore{}
	for _, storeItem := range storeItemList {
		storeList = append(storeList, storeItem.ToIdeaStore())
	}

	return &project_idea_api.ListStoreResponse{
		Code:      project_idea_api.ListStoreResponse_CODE_OK,
		StoreList: storeList,
	}, nil
}

func (apiImpl *ProjectIdeaApiImpl) ImportStore(ctx context.Context, req *project_idea_api.ImportStoreRequest) (*project_idea_api.ImportStoreResponse, error) {
	//TODO
	return nil, nil
}
