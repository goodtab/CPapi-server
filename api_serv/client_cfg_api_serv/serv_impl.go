package client_cfg_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/client_cfg_api"
	"jihulab.com/linksaas/server/api-server/dao/client_cfg_dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
)

type ClientCfgApiImpl struct {
	client_cfg_api.UnimplementedClientCfgApiServer
	canInvite    bool
	canRegister  bool
	enableAdmin  bool
	enableSearch bool
}

func NewClientCfgApiImpl(canInvite, canRegister, enableAdmin, enableSearch bool) *ClientCfgApiImpl {
	return &ClientCfgApiImpl{
		canInvite:    canInvite,
		canRegister:  canRegister,
		enableAdmin:  enableAdmin,
		enableSearch: enableSearch,
	}
}

func (apiImpl *ClientCfgApiImpl) GetCfg(ctx context.Context, req *client_cfg_api.GetCfgRequest) (*client_cfg_api.GetCfgResponse, error) {
	menuItemList, err := client_cfg_dao.ExtraMenuDao.List(ctx)
	if err != nil {
		return nil, err
	}
	itemList := []*client_cfg_api.ExtraMenuItem{}
	for _, menuItem := range menuItemList {
		itemList = append(itemList, menuItem.ToExtraMenuItem())
	}
	adItemList, err := client_cfg_dao.AdDao.List(ctx)
	if err != nil {
		return nil, err
	}
	adList := []*client_cfg_api.AdItem{}
	for _, adItem := range adItemList {
		adList = append(adList, adItem.ToAdItem())
	}
	appStoreFsId, _ := fs_dao.GlobalFsDao.GetAppStoreFs(ctx)   //skip error check
	bookStoreFsId, _ := fs_dao.GlobalFsDao.GetBookStoreFs(ctx) //skip error check
	return &client_cfg_api.GetCfgResponse{
		ItemList: itemList,
		AdList:   adList,
		ServerCap: &client_cfg_api.ServerCap{
			ProjectDoc:       true,
			ExpertQa:         true,
			Sprit:            true,
			Restrict:         true,
			Search:           true,
			Appraise:         true,
			Issue:            true,
			ProjectApp:       true,
			ProjectBookStore: true,
			ProjectBookShelf: true,
			ProjectAward:     true,
			ProjectSetting:   true,
		},
		CanInvite:     apiImpl.canInvite,
		CanRegister:   apiImpl.canRegister,
		EnableAdmin:   apiImpl.enableAdmin,
		EnableSearch:  apiImpl.enableSearch,
		AppStoreFsId:  appStoreFsId,
		BookStoreFsId: bookStoreFsId,
	}, nil
}
