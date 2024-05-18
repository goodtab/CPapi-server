//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package appstore_api_serv

import (
	"context"
	"strings"
	"time"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/appstore_dao"
	"atomgit.com/openlinksaas/api-server/dao/user_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/appstore_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *AppstoreApiImpl) AddComment(ctx context.Context, req *appstore_api.AddCommentRequest) (*appstore_api.AddCommentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &appstore_api.AddCommentResponse{
			Code:   appstore_api.AddCommentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查应用是否存在
	exist, err := appstore_dao.AppDao.Exist(ctx, req.AppId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &appstore_api.AddCommentResponse{
			Code:   appstore_api.AddCommentResponse_CODE_NO_APP,
			ErrMsg: "应用不存在",
		}, nil
	}

	//检查发送次数
	day := time.Now().Format("2006-01-02")
	counterExist, err := appstore_dao.CommentCounterDao.Exist(ctx, sessionItem.UserId, day)
	if err != nil {
		return nil, err
	}
	if counterExist {
		counterItem, err := appstore_dao.CommentCounterDao.Get(ctx, sessionItem.UserId, day)
		if err != nil {
			return nil, err
		}
		if counterItem.Count >= 3 {
			return &appstore_api.AddCommentResponse{
				Code:   appstore_api.AddCommentResponse_CODE_REQ_LIMIT,
				ErrMsg: "频率次数达到当天限制",
			}, nil
		}
	}

	keywordList, err := utils.CheckKeyWrod(ctx, req.Comment)
	if err != nil {
		return nil, err
	}
	for _, keyword := range keywordList {
		req.Comment = strings.ReplaceAll(req.Comment, keyword, "**")
	}

	commentId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = appstore_dao.CommentDao.Insert(sessCtx, &appstore_dao.AppCommentDbItem{
			CommentId:    commentId,
			AppId:        req.AppId,
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			Comment:      req.Comment,
		})
		if err != nil {
			return nil, err
		}
		count, err := appstore_dao.CommentDao.Count(sessCtx, req.AppId)
		if err != nil {
			return nil, err
		}
		err = appstore_dao.AppDao.UpdateCommentCount(sessCtx, req.AppId, count)
		if err != nil {
			return nil, err
		}
		if counterExist {
			err = appstore_dao.CommentCounterDao.IncCount(sessCtx, sessionItem.UserId, day)
			if err != nil {
				return nil, err
			}
		} else {
			err = appstore_dao.CommentCounterDao.Insert(sessCtx, &appstore_dao.CommentCounterDbItem{
				UserId: sessionItem.UserId,
				Day:    day,
				Count:  1,
			})
			if err != nil {
				return nil, err
			}
		}
		return &appstore_api.AddCommentResponse{
			Code:      appstore_api.AddCommentResponse_CODE_OK,
			CommentId: commentId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*appstore_api.AddCommentResponse), nil
}

func (apiImpl *AppstoreApiImpl) RemoveComment(ctx context.Context, req *appstore_api.RemoveCommentRequest) (*appstore_api.RemoveCommentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &appstore_api.RemoveCommentResponse{
			Code:   appstore_api.RemoveCommentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查应用是否存在
	exist, err := appstore_dao.AppDao.Exist(ctx, req.AppId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &appstore_api.RemoveCommentResponse{
			Code:   appstore_api.RemoveCommentResponse_CODE_NO_APP,
			ErrMsg: "应用不存在",
		}, nil
	}
	//检查评论是否存在
	commentItem, err := appstore_dao.CommentDao.Get(ctx, req.AppId, req.CommentId)
	if err != nil {
		return &appstore_api.RemoveCommentResponse{
			Code:   appstore_api.RemoveCommentResponse_CODE_NO_COMMENT,
			ErrMsg: "评论不存在",
		}, nil
	}
	if commentItem.CreateUserId != sessionItem.UserId {
		return &appstore_api.RemoveCommentResponse{
			Code:   appstore_api.RemoveCommentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = appstore_dao.CommentDao.Remove(sessCtx, req.AppId, req.CommentId)
		if err != nil {
			return nil, err
		}
		count, err := appstore_dao.CommentDao.Count(sessCtx, req.AppId)
		if err != nil {
			return nil, err
		}
		err = appstore_dao.AppDao.UpdateCommentCount(sessCtx, req.AppId, count)
		if err != nil {
			return nil, err
		}
		return &appstore_api.RemoveCommentResponse{
			Code: appstore_api.RemoveCommentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*appstore_api.RemoveCommentResponse), nil
}

func (apiImpl *AppstoreApiImpl) ListComment(ctx context.Context, req *appstore_api.ListCommentRequest) (*appstore_api.ListCommentResponse, error) {
	emptyList := []*appstore_api.AppComment{}
	//检查应用是否存在
	exist, err := appstore_dao.AppDao.Exist(ctx, req.AppId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &appstore_api.ListCommentResponse{
			Code:        appstore_api.ListCommentResponse_CODE_NO_APP,
			ErrMsg:      "应用不存在",
			CommentList: emptyList,
		}, nil
	}

	count, err := appstore_dao.CommentDao.Count(ctx, req.AppId)
	if err != nil {
		return nil, err
	}
	commentItemList, err := appstore_dao.CommentDao.List(ctx, req.AppId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充用户信息
	userIdList := []string{}
	for _, commentItem := range commentItemList {
		userIdList = append(userIdList, commentItem.CreateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//生成结果
	commentList := []*appstore_api.AppComment{}
	for _, commentItem := range commentItemList {
		comment := commentItem.ToAppComment()
		userItem, ok := userItemMap[commentItem.CreateUserId]
		if ok {
			comment.CreateDisplayName = userItem.BasicInfo.DisplayName
			comment.CreateLogoUri = userItem.BasicInfo.LogoUri
		}
		commentList = append(commentList, comment)
	}
	return &appstore_api.ListCommentResponse{
		Code:        appstore_api.ListCommentResponse_CODE_OK,
		TotalCount:  count,
		CommentList: commentList,
	}, nil
}
