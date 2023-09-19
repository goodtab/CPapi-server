package dao

import (
	"context"

	"jihulab.com/linksaas/server/api-server/dao/appstore_dao"
)

type UpToVer18 struct{}

func (up *UpToVer18) Exec(ctx context.Context) error {
	err := appstore_dao.AppDao.InitAllCount(ctx)
	if err != nil {
		return err
	}
	return VersionDao.Set(ctx, VERSION_KEY_SCHEMA, 18)
}
