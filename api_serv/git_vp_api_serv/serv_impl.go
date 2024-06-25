//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package git_vp_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao/git_vp_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/git_vp_api"
)

type GitVpApiImpl struct {
	git_vp_api.UnimplementedGitVpApiServer
}

func (apiImpl *GitVpApiImpl) ListGitVpSource(ctx context.Context, req *git_vp_api.ListGitVpSourceRequest) (*git_vp_api.ListGitVpSourceResponse, error) {
	sourceItemList, err := git_vp_dao.SourceDao.List(ctx)
	if err != nil {
		return nil, err
	}
	vpSourceList := []*git_vp_api.GitVpSourceInfo{}

	for _, sourceItem := range sourceItemList {
		vpSourceList = append(vpSourceList, sourceItem.ToGitVpSourceInfo())
	}

	return &git_vp_api.ListGitVpSourceResponse{
		Code:         git_vp_api.ListGitVpSourceResponse_CODE_OK,
		VpSourceList: vpSourceList,
	}, nil
}

func (apiImpl *GitVpApiImpl) ListGitVp(ctx context.Context, req *git_vp_api.ListGitVpRequest) (*git_vp_api.ListGitVpResponse, error) {
	emptyList := []*git_vp_api.GitVpInfo{}

	exist, err := git_vp_dao.SourceDao.Exist(ctx, req.GitVpSourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &git_vp_api.ListGitVpResponse{
			Code:   git_vp_api.ListGitVpResponse_CODE_NO_VP_SOURCE,
			ErrMsg: "数据来源不存在",
			VpList: emptyList,
		}, nil
	}

	count, err := git_vp_dao.RecordDao.Count(ctx, req.GitVpSourceId)
	if err != nil {
		return nil, err
	}

	vpItemList, err := git_vp_dao.RecordDao.List(ctx, req.GitVpSourceId, req.SortBy, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	vpList := []*git_vp_api.GitVpInfo{}
	for _, vpItem := range vpItemList {
		vpList = append(vpList, vpItem.ToGitVpInfo())
	}

	return &git_vp_api.ListGitVpResponse{
		Code:       git_vp_api.ListGitVpResponse_CODE_OK,
		TotalCount: count,
		VpList:     vpList,
	}, nil
}
