package upgrade

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
)

type UpToVer25 struct{}

func (up *UpToVer25) Exec(ctx context.Context) error {
	//do nothing
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 25)
}
