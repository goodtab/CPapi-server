//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package agent_git_vp_api_serv

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/git_vp_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/git_vp_api"
	"go.mongodb.org/mongo-driver/mongo"
)

type GitVpAgentApiImpl struct {
	git_vp_api.UnimplementedGitVpAgentApiServer
}

func (apiImpl *GitVpAgentApiImpl) GetTime(ctx context.Context, req *git_vp_api.AgentGetTimeRequest) (*git_vp_api.AgentGetTimeResponse, error) {
	nowTime := time.Now().UnixNano() / 1e6
	return &git_vp_api.AgentGetTimeResponse{
		TimeStamp: nowTime,
	}, nil
}

func (apiImpl *GitVpAgentApiImpl) sign(randomStr string, timeStmp int64, secret string) string {
	toSign := fmt.Sprintf("%s%d%s", randomStr, timeStmp, secret)
	h := md5.New()
	h.Write([]byte(toSign))
	data := h.Sum(nil)
	signStr := hex.EncodeToString(data)
	return strings.ToLower(signStr)
}

func (apiImpl *GitVpAgentApiImpl) SetGitVp(ctx context.Context, req *git_vp_api.AgentSetGitVpRequest) (*git_vp_api.AgentSetGitVpResponse, error) {
	sourceItem, err := git_vp_dao.SourceDao.Get(ctx, req.GitVpSourceId)
	if err != nil {
		return &git_vp_api.AgentSetGitVpResponse{
			Code:   git_vp_api.AgentSetGitVpResponse_CODE_NO_VP_SOURCE,
			ErrMsg: "数据来源不存在",
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if nowTime-req.TimeStamp > 60*1000 || req.TimeStamp-nowTime > 60*1000 {
		return &git_vp_api.AgentSetGitVpResponse{
			Code:   git_vp_api.AgentSetGitVpResponse_CODE_WRONG_TIME,
			ErrMsg: "时间偏差过大",
		}, nil
	}
	signStr := apiImpl.sign(req.RandomStr, req.TimeStamp, sourceItem.Secret)
	if signStr != req.SignStr {
		return &git_vp_api.AgentSetGitVpResponse{
			Code:   git_vp_api.AgentSetGitVpResponse_CODE_WRONG_SIGN,
			ErrMsg: "签名错误",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = git_vp_dao.RecordDao.Upsert(sessCtx, &git_vp_dao.GitVpInfoDbItem{
			WebUrl:        req.VpInfo.WebUrl,
			GitVpSourceId: req.GitVpSourceId,
			LogoUrl:       req.VpInfo.LogoUrl,
			Name:          req.VpInfo.Name,
			Desc:          req.VpInfo.Desc,
			GitSshUrl:     req.VpInfo.GitSshUrl,
			GitHttpUrl:    req.VpInfo.GitHttpUrl,
			SiteUrl:       req.VpInfo.SiteUrl,
			WatchCount:    req.VpInfo.WatchCount,
			StarCount:     req.VpInfo.StarCount,
			ForkCount:     req.VpInfo.ForkCount,
			BranchCount:   req.VpInfo.BranchCount,
			TagCount:      req.VpInfo.TagCount,
			ReleaseCount:  req.VpInfo.ReleaseCount,
			CommitCount:   req.VpInfo.CommitCount,
			TimeStamp:     req.VpInfo.TimeStamp,
		})
		if err != nil {
			return nil, err
		}
		return &git_vp_api.AgentSetGitVpResponse{
			Code: git_vp_api.AgentSetGitVpResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*git_vp_api.AgentSetGitVpResponse), nil
}
