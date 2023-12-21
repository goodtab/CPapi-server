package upgrade

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
)

type UpToVer16 struct{}

func (up *UpToVer16) Exec(ctx context.Context) error {
	//do nothing
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 16)
}
