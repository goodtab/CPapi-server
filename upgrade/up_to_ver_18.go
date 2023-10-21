package upgrade

import (
	"context"

	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/appstore_dao"
)

type UpToVer18 struct{}

func (up *UpToVer18) Exec(ctx context.Context) error {
	err := appstore_dao.AppDao.InitAllCount(ctx)
	if err != nil {
		return err
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 18)
}
