package dao

import (
	"context"
)

type UpToVer10 struct{}

func (up *UpToVer10) Exec(ctx context.Context) error {
	//移除了书本市场，这里不做任何处理
	return VersionDao.Set(ctx, VERSION_KEY_SCHEMA, 10)
}
