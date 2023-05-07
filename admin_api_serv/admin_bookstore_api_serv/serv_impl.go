package admin_bookstore_api_serv

import "jihulab.com/linksaas/proto-gen-go/bookstore_api"

type BookstoreAdminImpl struct {
	bookstore_api.UnimplementedBookstoreAdminApiServer
	adminCfgPath string
}

func NewBookstoreAdminImpl(adminCfgPath string) *BookstoreAdminImpl {
	return &BookstoreAdminImpl{adminCfgPath: adminCfgPath}
}
