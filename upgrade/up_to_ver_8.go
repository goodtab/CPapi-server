//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package upgrade

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/requirement_dao"
)

type UpToVer8 struct{}

func (up *UpToVer8) Exec(ctx context.Context) error {
	err := requirement_dao.RequirementInfoDao.FixStateAndCloseFlag(ctx)
	if err != nil {
		return err
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 8)
}
