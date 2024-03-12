package idea_store_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/idea_store_api"
)

func (apiImpl *IdeaStoreApiImpl) ListStoreCate(ctx context.Context, req *idea_store_api.ListStoreCateRequest) (*idea_store_api.ListStoreCateResponse, error) {
	cateItemList, err := idea_dao.IdeaStoreCateDao.List(ctx)
	if err != nil {
		return nil, err
	}

	cateList := []*idea_store_api.IdeaStoreCate{}
	for _, cateItem := range cateItemList {
		cateList = append(cateList, cateItem.ToIdeaStoreCate())
	}

	return &idea_store_api.ListStoreCateResponse{
		Code:     idea_store_api.ListStoreCateResponse_CODE_OK,
		CateList: cateList,
	}, nil
}

func (apiImpl *IdeaStoreApiImpl) ListStore(ctx context.Context, req *idea_store_api.ListStoreRequest) (*idea_store_api.ListStoreResponse, error) {
	if req.FilterByStoreCateId {
		exist, err := idea_dao.IdeaStoreCateDao.Exist(ctx, req.StoreCateId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &idea_store_api.ListStoreResponse{
				Code:      idea_store_api.ListStoreResponse_CODE_NO_STORE_CATE,
				ErrMsg:    "知识点仓库分类不存在",
				StoreList: []*idea_store_api.IdeaStore{},
			}, nil
		}
	}

	storeItemList, err := idea_dao.IdeaStoreDao.List(ctx, req.FilterByStoreCateId, req.StoreCateId)
	if err != nil {
		return nil, err
	}
	storeList := []*idea_store_api.IdeaStore{}
	for _, storeItem := range storeItemList {
		storeList = append(storeList, storeItem.ToIdeaStore())
	}

	return &idea_store_api.ListStoreResponse{
		Code:      idea_store_api.ListStoreResponse_CODE_OK,
		StoreList: storeList,
	}, nil
}
