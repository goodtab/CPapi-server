//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package project_doc_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao/project_dao"
	"atomgit.com/openlinksaas-org/api-server/dao/project_doc_dao"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_doc_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
)

func (apiImpl *ProjectDocApiImpl) GetDocByShare(ctx context.Context, req *project_doc_api.GetDocByShareRequest) (*project_doc_api.GetDocByShareResponse, error) {
	emptyInfo := &project_doc_api.Doc{
		BaseInfo: &project_doc_api.BaseDoc{},
	}

	shareItem, err := project_dao.ShareDao.GetBySecret(ctx, req.ShareId, req.ShareSecret)
	if err != nil {
		return &project_doc_api.GetDocByShareResponse{
			Code:   project_doc_api.GetDocByShareResponse_CODE_WRONG_SECRET,
			ErrMsg: "错误的访问密钥",
			Doc:    emptyInfo,
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if shareItem.ExpireTime < nowTime {
		return &project_doc_api.GetDocByShareResponse{
			Code:   project_doc_api.GetDocByShareResponse_CODE_TIME_EXPIRED,
			ErrMsg: "分享已过期",
			Doc:    emptyInfo,
		}, nil
	}
	if shareItem.TargetType != uint32(project_share_api.SHARE_TARGET_TYPE_SHARE_TARGET_DOC) {
		return &project_doc_api.GetDocByShareResponse{
			Code:   project_doc_api.GetDocByShareResponse_CODE_WRONG_TARGET,
			ErrMsg: "错误的分享目标",
			Doc:    emptyInfo,
		}, nil
	}

	contentItem, err := project_doc_dao.DocContentDao.Get(ctx, shareItem.TargetId)
	if err != nil {
		return &project_doc_api.GetDocByShareResponse{
			Code:   project_doc_api.GetDocByShareResponse_CODE_NO_TARGET,
			ErrMsg: "分享目标不存在",
			Doc:    emptyInfo,
		}, nil
	}
	return &project_doc_api.GetDocByShareResponse{
		Code: project_doc_api.GetDocByShareResponse_CODE_OK,
		Doc: &project_doc_api.Doc{
			DocId: shareItem.TargetId,
			BaseInfo: &project_doc_api.BaseDoc{
				Content: contentItem.Content,
			},
		},
	}, nil
}
