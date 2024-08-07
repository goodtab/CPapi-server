//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package user_memo_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/proto-gen-go.git/user_memo_api"
)

type UserMemoApiImpl struct {
	user_memo_api.UnimplementedUserMemoApiServer
}

func (apiImpl *UserMemoApiImpl) ListTag(ctx context.Context, req *user_memo_api.ListTagRequest) (*user_memo_api.ListTagResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserMemoApiImpl) CreateMemo(ctx context.Context, req *user_memo_api.CreateMemoRequest) (*user_memo_api.CreateMemoResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserMemoApiImpl) UpdateMemo(ctx context.Context, req *user_memo_api.UpdateMemoRequest) (*user_memo_api.UpdateMemoResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserMemoApiImpl) ListMemo(ctx context.Context, req *user_memo_api.ListMemoRequest) (*user_memo_api.ListMemoResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserMemoApiImpl) GetMemo(ctx context.Context, req *user_memo_api.GetMemoRequest) (*user_memo_api.GetMemoResponse, error) {
	//TODO
	return nil, nil
}

func (apiImpl *UserMemoApiImpl) RemoveMemo(ctx context.Context, req *user_memo_api.RemoveMemoRequest) (*user_memo_api.RemoveMemoResponse, error) {
	//TODO
	return nil, nil
}
