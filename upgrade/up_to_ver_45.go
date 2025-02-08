//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package upgrade

import (
	"context"
	"math"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"github.com/dchest/uniuri"
)

type UpToVer45 struct{}

func (up *UpToVer45) Exec(ctx context.Context) error {
	projectItemList, err := project_dao.ProjectInfoDao.ListAll(ctx, 0, math.MaxInt64)
	if err != nil {
		return err
	}
	for _, projectItem := range projectItemList {
		err = up.fixTrigerAgentSecret(ctx, projectItem.ProjectId)
		if err != nil {
			return err
		}
	}
	return dao.VersionDao.Set(ctx, dao.VERSION_KEY_SCHEMA, 45)
}

func (up *UpToVer45) fixTrigerAgentSecret(ctx context.Context, projectId string) error {
	exist, err := triger_dao.AgentSecretDao.Exist(ctx, projectId)
	if err != nil {
		return err
	}
	if exist {
		return nil
	}
	secret := uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
	err = triger_dao.AgentSecretDao.Insert(ctx, &triger_dao.AgentSecretDbItem{
		ProjectId: projectId,
		Secret:    secret,
	})
	if err != nil {
		return err
	}
	return nil
}
