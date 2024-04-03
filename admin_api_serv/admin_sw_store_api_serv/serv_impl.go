package admin_sw_strore_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/proto-gen-go.git/sw_store_api"
)

type SwStoreAdminApiImpl struct {
	sw_store_api.UnimplementedSwStoreAdminApiServer
	adminCfgPath string
}

func NewSwStoreAdminApiImpl(adminCfgPath string) *SwStoreAdminApiImpl {
	return &SwStoreAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *SwStoreAdminApiImpl) AddCate(ctx context.Context, req *sw_store_api.AdminAddCateRequest) (*sw_store_api.AdminAddCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SwStoreAdminApiImpl) UpdateCate(ctx context.Context, req *sw_store_api.AdminUpdateCateRequest) (*sw_store_api.AdminUpdateCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SwStoreAdminApiImpl) RemoveCate(ctx context.Context, req *sw_store_api.AdminRemoveCateRequest) (*sw_store_api.AdminRemoveCateResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SwStoreAdminApiImpl) AddSoftWare(ctx context.Context, req *sw_store_api.AdminAddSoftWareRequest) (*sw_store_api.AdminAddSoftWareResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SwStoreAdminApiImpl) UpdateSoftWare(ctx context.Context, req *sw_store_api.AdminUpdateSoftWareRequest) (*sw_store_api.AdminUpdateSoftWareResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *SwStoreAdminApiImpl) RemoveSoftWare(ctx context.Context, req *sw_store_api.AdminRemoveSoftWareRequest) (*sw_store_api.AdminRemoveSoftWareResponse, error) {
	//TODO
	return nil, nil
}
