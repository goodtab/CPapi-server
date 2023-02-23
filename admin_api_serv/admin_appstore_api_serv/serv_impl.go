package admin_appstore_api_serv

import "jihulab.com/linksaas/proto-gen-go/appstore_api"

type AppstoreAdminImpl struct {
	appstore_api.UnimplementedAppstoreAdminApiServer
	adminCfgPath string
}

func NewAppstoreAdminImpl(adminCfgPath string) *AppstoreAdminImpl {
	return &AppstoreAdminImpl{adminCfgPath: adminCfgPath}
}
