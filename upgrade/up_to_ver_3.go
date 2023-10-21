package upgrade

import (
	"context"

	"jihulab.com/linksaas/server/api-server/dao"
)

type UpToVer3 struct{}

func (up *UpToVer3) Exec(ctx context.Context) error {
	//项目应用已被移除
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 3)
}
