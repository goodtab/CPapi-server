package upgrade

import (
	"context"

	"jihulab.com/linksaas/server/api-server/dao"
)

type UpToVer10 struct{}

func (up *UpToVer10) Exec(ctx context.Context) error {
	//移除了书本市场，这里不做任何处理
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 10)
}
