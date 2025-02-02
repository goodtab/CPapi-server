//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package upgrade

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao"
)

type UpToVer27 struct{}

func (up *UpToVer27) Exec(ctx context.Context) error {
	// do nothing
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 27)
}
