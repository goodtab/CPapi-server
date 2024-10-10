//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_draw_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_draw_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_draw_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
)

func (apiImpl *ProjectDrawApiImpl) GetDrawByShare(ctx context.Context, req *project_draw_api.GetDrawByShareRequest) (*project_draw_api.GetDrawByShareResponse, error) {
	emptyInfo := &project_draw_api.DrawInfo{}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_draw_api.GetDrawByShareResponse{
			Code:   project_draw_api.GetDrawByShareResponse_CODE_WRONG_SECRET,
			ErrMsg: "错误的访问密钥",
			Info:   emptyInfo,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_draw_api.GetDrawByShareResponse{
			Code:   project_draw_api.GetDrawByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg: "分享已过期",
			Info:   emptyInfo,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_DRAW) {
		return &project_draw_api.GetDrawByShareResponse{
			Code:   project_draw_api.GetDrawByShareResponse_CODE_WRONG_TARGET,
			ErrMsg: "错误的分享目标",
			Info:   emptyInfo,
		}, nil
	}

	contentItem, err := project_draw_dao.ContentDao.Get(ctx, shareItem.TargetId)
	if err != nil {
		return &project_draw_api.GetDrawByShareResponse{
			Code:   project_draw_api.GetDrawByShareResponse_CODE_NO_TARGET,
			ErrMsg: "分享目标不存在",
			Info:   emptyInfo,
		}, nil
	}
	return &project_draw_api.GetDrawByShareResponse{
		Code: project_draw_api.GetDrawByShareResponse_CODE_OK,
		Info: &project_draw_api.DrawInfo{
			DrawId:  contentItem.DrawId,
			Content: contentItem.Content,
		},
	}, nil
}
