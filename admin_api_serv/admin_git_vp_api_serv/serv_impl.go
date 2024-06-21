//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_git_vp_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas/api-server/config"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/git_vp_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/git_vp_api"
	"github.com/dchest/uniuri"
	"go.mongodb.org/mongo-driver/mongo"
)

type GitVpAdminApiImpl struct {
	git_vp_api.UnimplementedGitVpAdminApiServer
	adminCfg *config.AdminCfg
}

func NewGitVpAdminApiImpl(adminCfg *config.AdminCfg) *GitVpAdminApiImpl {
	return &GitVpAdminApiImpl{adminCfg: adminCfg}
}

func (apiImpl *GitVpAdminApiImpl) GetSecret(ctx context.Context, req *git_vp_api.AdminGetSecretRequest) (*git_vp_api.AdminGetSecretResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &git_vp_api.AdminGetSecretResponse{
			Code:   git_vp_api.AdminGetSecretResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &git_vp_api.AdminGetSecretResponse{
			Code:   git_vp_api.AdminGetSecretResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.GitVpPerm.Read {
		return &git_vp_api.AdminGetSecretResponse{
			Code:   git_vp_api.AdminGetSecretResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	vpSourceItem, err := git_vp_dao.SourceDao.Get(ctx, req.VpSourceId)
	if err != nil {
		return &git_vp_api.AdminGetSecretResponse{
			Code:   git_vp_api.AdminGetSecretResponse_CODE_NO_VP_SOURCE,
			ErrMsg: "数据来源不存在",
		}, nil
	}
	return &git_vp_api.AdminGetSecretResponse{
		Code:   git_vp_api.AdminGetSecretResponse_CODE_OK,
		Secret: vpSourceItem.Secret,
	}, nil
}

func (apiImpl *GitVpAdminApiImpl) RenewSecret(ctx context.Context, req *git_vp_api.AdminRenewSecretRequest) (*git_vp_api.AdminRenewSecretResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &git_vp_api.AdminRenewSecretResponse{
			Code:   git_vp_api.AdminRenewSecretResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &git_vp_api.AdminRenewSecretResponse{
			Code:   git_vp_api.AdminRenewSecretResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.GitVpPerm.RenewSecret {
		return &git_vp_api.AdminRenewSecretResponse{
			Code:   git_vp_api.AdminRenewSecretResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := git_vp_dao.SourceDao.Exist(ctx, req.VpSourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &git_vp_api.AdminRenewSecretResponse{
			Code:   git_vp_api.AdminRenewSecretResponse_CODE_NO_VP_SOURCE,
			ErrMsg: "数据来源不存在",
		}, nil
	}

	secret := uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = git_vp_dao.SourceDao.UpdateSecret(sessCtx, req.VpSourceId, secret)
		if err != nil {
			return nil, err
		}
		return &git_vp_api.AdminRenewSecretResponse{
			Code:   git_vp_api.AdminRenewSecretResponse_CODE_OK,
			Secret: secret,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*git_vp_api.AdminRenewSecretResponse), nil
}

func (apiImpl *GitVpAdminApiImpl) AddGitVpSource(ctx context.Context, req *git_vp_api.AdminAddGitVpSourceRequest) (*git_vp_api.AdminAddGitVpSourceResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &git_vp_api.AdminAddGitVpSourceResponse{
			Code:   git_vp_api.AdminAddGitVpSourceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &git_vp_api.AdminAddGitVpSourceResponse{
			Code:   git_vp_api.AdminAddGitVpSourceResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.GitVpPerm.AddVpSource {
		return &git_vp_api.AdminAddGitVpSourceResponse{
			Code:   git_vp_api.AdminAddGitVpSourceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := git_vp_dao.SourceDao.Exist(ctx, req.VpSourceInfo.GitVpSourceId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &git_vp_api.AdminAddGitVpSourceResponse{
			Code:   git_vp_api.AdminAddGitVpSourceResponse_CODE_VP_SOURCE_EXIST,
			ErrMsg: "数据来源已存在",
		}, nil
	}

	secret := uniuri.NewLenChars(64, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = git_vp_dao.SourceDao.Insert(sessCtx, &git_vp_dao.GitVpSourceInfoDbItem{
			GitVpSourceId: req.VpSourceInfo.GitVpSourceId,
			Weight:        req.VpSourceInfo.Weight,
			Secret:        secret,
		})
		if err != nil {
			return nil, err
		}
		return &git_vp_api.AdminAddGitVpSourceResponse{
			Code: git_vp_api.AdminAddGitVpSourceResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*git_vp_api.AdminAddGitVpSourceResponse), nil
}

func (apiImpl *GitVpAdminApiImpl) UpdateGitVpSource(ctx context.Context, req *git_vp_api.AdminUpdateGitVpSourceRequest) (*git_vp_api.AdminUpdateGitVpSourceResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &git_vp_api.AdminUpdateGitVpSourceResponse{
			Code:   git_vp_api.AdminUpdateGitVpSourceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &git_vp_api.AdminUpdateGitVpSourceResponse{
			Code:   git_vp_api.AdminUpdateGitVpSourceResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.GitVpPerm.UpdateVpSource {
		return &git_vp_api.AdminUpdateGitVpSourceResponse{
			Code:   git_vp_api.AdminUpdateGitVpSourceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := git_vp_dao.SourceDao.Exist(ctx, req.VpSourceInfo.GitVpSourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &git_vp_api.AdminUpdateGitVpSourceResponse{
			Code:   git_vp_api.AdminUpdateGitVpSourceResponse_CODE_NO_VP_SOURCE,
			ErrMsg: "数据来源不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = git_vp_dao.SourceDao.UpdateWeight(sessCtx, req.VpSourceInfo.GitVpSourceId, req.VpSourceInfo.Weight)
		if err != nil {
			return nil, err
		}
		return &git_vp_api.AdminUpdateGitVpSourceResponse{
			Code: git_vp_api.AdminUpdateGitVpSourceResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*git_vp_api.AdminUpdateGitVpSourceResponse), nil
}

func (apiImpl *GitVpAdminApiImpl) RemoveGitVpSource(ctx context.Context, req *git_vp_api.AdminRemoveGitVpSourceRequest) (*git_vp_api.AdminRemoveGitVpSourceResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &git_vp_api.AdminRemoveGitVpSourceResponse{
			Code:   git_vp_api.AdminRemoveGitVpSourceResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &git_vp_api.AdminRemoveGitVpSourceResponse{
			Code:   git_vp_api.AdminRemoveGitVpSourceResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.GitVpPerm.RemoveVpSource {
		return &git_vp_api.AdminRemoveGitVpSourceResponse{
			Code:   git_vp_api.AdminRemoveGitVpSourceResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = git_vp_dao.SourceDao.Remove(sessCtx, req.VpSourceId)
		if err != nil {
			return nil, err
		}
		err = git_vp_dao.RecordDao.RemoveBySource(sessCtx, req.VpSourceId)
		if err != nil {
			return nil, err
		}
		return &git_vp_api.AdminRemoveGitVpSourceResponse{
			Code: git_vp_api.AdminRemoveGitVpSourceResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*git_vp_api.AdminRemoveGitVpSourceResponse), nil
}

func (apiImpl *GitVpAdminApiImpl) RemoveGitVp(ctx context.Context, req *git_vp_api.AdminRemoveGitVpRequest) (*git_vp_api.AdminRemoveGitVpResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &git_vp_api.AdminRemoveGitVpResponse{
			Code:   git_vp_api.AdminRemoveGitVpResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &git_vp_api.AdminRemoveGitVpResponse{
			Code:   git_vp_api.AdminRemoveGitVpResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.GitVpPerm.RemoveVp {
		return &git_vp_api.AdminRemoveGitVpResponse{
			Code:   git_vp_api.AdminRemoveGitVpResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := git_vp_dao.RecordDao.Exist(ctx, req.WebUrl, req.VpSourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &git_vp_api.AdminRemoveGitVpResponse{
			Code: git_vp_api.AdminRemoveGitVpResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = git_vp_dao.RecordDao.Remove(sessCtx, req.WebUrl, req.VpSourceId)
		if err != nil {
			return nil, err
		}
		return &git_vp_api.AdminRemoveGitVpResponse{
			Code: git_vp_api.AdminRemoveGitVpResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*git_vp_api.AdminRemoveGitVpResponse), nil
}
