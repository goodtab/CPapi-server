package client_cfg_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/client_cfg_api"
	"jihulab.com/linksaas/server/api-server/config"
	"jihulab.com/linksaas/server/api-server/dao/client_cfg_dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
)

type ClientCfgApiImpl struct {
	client_cfg_api.UnimplementedClientCfgApiServer
	enableAdmin  bool
	enableSearch bool
	clientCfg    *config.ClientCfg
}

func NewClientCfgApiImpl(enableAdmin, enableSearch bool, clientCfg *config.ClientCfg) *ClientCfgApiImpl {
	return &ClientCfgApiImpl{
		enableAdmin:  enableAdmin,
		enableSearch: enableSearch,
		clientCfg:    clientCfg,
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
	appStoreFsId, _ := fs_dao.GlobalFsDao.GetAppStoreFs(ctx)             //skip error check
	bookStoreFsId, _ := fs_dao.GlobalFsDao.GetBookStoreFs(ctx)           //skip error check
	dockerTemplateFsId, _ := fs_dao.GlobalFsDao.GetDockerTemplateFs(ctx) //skip error check
	rssFsId, _ := fs_dao.GlobalFsDao.GetRssFs(ctx)                       //skip error check
	return &client_cfg_api.GetCfgResponse{
		ItemList: itemList,
		AdList:   adList,
		ServerCap: &client_cfg_api.ServerCap{
			ProjectDoc:       true,
			ExpertQa:         true,
			Sprit:            true,
			Search:           true,
			Appraise:         true,
			Issue:            true,
			ProjectApp:       true,
			ProjectBookStore: true,
			ProjectBookShelf: true,
			ProjectAward:     true,
			ProjectSetting:   true,
		},
		CanInvite:               apiImpl.clientCfg.CanInvite,
		CanRegister:             apiImpl.clientCfg.CanRegister,
		EnableAdmin:             apiImpl.enableAdmin,
		EnableSearch:            apiImpl.enableSearch,
		EnablePubAppStore:       apiImpl.clientCfg.EnablePubAppStore,
		EnablePubBookStore:      apiImpl.clientCfg.EnablePubBookStore,
		EnablePubDockerTemplate: apiImpl.clientCfg.EnablePubDockerTemplate,
		EnableRss:               apiImpl.clientCfg.EnableRss,
		AppStoreFsId:            appStoreFsId,
		BookStoreFsId:           bookStoreFsId,
		DockerTemplateFsId:      dockerTemplateFsId,
		RssFsId:                 rssFsId,
	}, nil
}
