package upgrade

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
)

type UpToVer20 struct{}

func (up *UpToVer20) Exec(ctx context.Context) error {
	//do nothing
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 20)
}
