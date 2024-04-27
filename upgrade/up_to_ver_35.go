//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package upgrade

import (
	"context"
	"math"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_learn_dao"
	"atomgit.com/openlinksaas/api-server/dao/user_dao"
)

type UpToVer35 struct{}

func (up *UpToVer35) Exec(ctx context.Context) error {
	userItemList, err := user_dao.UserInfoDao.ListAll(ctx, false, 0, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, userItem := range userItemList {
		exist, err := skill_learn_dao.LearnSummaryDao.Exist(ctx, userItem.UserId, false, false)
		if err != nil {
			return err
		}
		if exist {
			continue
		}
		err = skill_learn_dao.LearnSummaryDao.Insert(ctx, &skill_learn_dao.LearnSummaryInfoDbItem{
			UserId:   userItem.UserId,
			Dirty:    true,
			ItemList: []skill_learn_dao.LearnSummaryItemDbItem{},
		})
		if err != nil {
			return err
		}
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 35)
}
