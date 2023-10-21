package upgrade

import (
	"context"

	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/requirement_dao"
)

type UpToVer8 struct{}

func (up *UpToVer8) Exec(ctx context.Context) error {
	err := requirement_dao.RequirementInfoDao.FixStateAndCloseFlag(ctx)
	if err != nil {
		return err
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 8)
}
