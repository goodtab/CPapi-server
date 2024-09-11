//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package upgrade

import (
	"context"

	"atomgit.com/openlinksaas-org/api-server/dao"
)

type UpToVer22 struct{}

func (up *UpToVer22) Exec(ctx context.Context) error {
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 22)
}
