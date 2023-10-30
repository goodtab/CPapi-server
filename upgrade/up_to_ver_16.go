package upgrade

import (
	"context"

	"jihulab.com/linksaas/server/api-server/dao"
)

type UpToVer16 struct{}

func (up *UpToVer16) Exec(ctx context.Context) error {
	//do nothing
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 16)
}
