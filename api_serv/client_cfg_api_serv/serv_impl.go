package client_cfg_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/config"
	"atomgit.com/openlinksaas/api-server/dao/client_cfg_dao"
	"atomgit.com/openlinksaas/api-server/dao/fs_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/client_cfg_api"
)

type ClientCfgApiImpl struct {
	client_cfg_api.UnimplementedClientCfgApiServer
	enableAdmin        bool
	clientCfg          *config.ClientCfg
	appStoreFsId       string
	dockerTemplateFsId string
	pubSearchFsId      string
}

func NewClientCfgApiImpl(enableAdmin bool, clientCfg *config.ClientCfg) *ClientCfgApiImpl {
	ctx := context.Background()

	appStoreFsId, _ := fs_dao.GlobalFsDao.GetAppStoreFs(ctx)             //skip error check
	dockerTemplateFsId, _ := fs_dao.GlobalFsDao.GetDockerTemplateFs(ctx) //skip error check
	pubSearchFsId, _ := fs_dao.GlobalFsDao.GetPubSearchFs(ctx)           //skip error check

	return &ClientCfgApiImpl{
		enableAdmin:        enableAdmin,
		clientCfg:          clientCfg,
		appStoreFsId:       appStoreFsId,
		dockerTemplateFsId: dockerTemplateFsId,
		pubSearchFsId:      pubSearchFsId,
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

	return &client_cfg_api.GetCfgResponse{
		ItemList: itemList,
		ServerCap: &client_cfg_api.ServerCap{
			ProjectDoc:     true,
			Sprit:          true,
			Issue:          true,
			ProjectSetting: true,
		},
		CanInvite:               apiImpl.clientCfg.CanInvite,
		CanRegister:             apiImpl.clientCfg.CanRegister,
		EnableAdmin:             apiImpl.enableAdmin,
		EnablePubAppStore:       apiImpl.clientCfg.EnablePubAppStore,
		EnablePubDockerTemplate: apiImpl.clientCfg.EnablePubDockerTemplate,
		EnablePubSearch:         apiImpl.clientCfg.EnablePubSearch,
		AppStoreFsId:            apiImpl.appStoreFsId,
		DockerTemplateFsId:      apiImpl.dockerTemplateFsId,
		PubSearchFsId:           apiImpl.pubSearchFsId,
	}, nil
}
