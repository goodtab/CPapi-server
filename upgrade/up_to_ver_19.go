package upgrade

import (
	"context"

	"jihulab.com/linksaas/server/api-server/dao"
)

type UpToVer19 struct{}

func (up *UpToVer19) Exec(ctx context.Context) error {
	//do nothing
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 19)
}
