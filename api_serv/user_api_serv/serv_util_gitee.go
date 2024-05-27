//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package user_api_serv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/user_dao"
	"atomgit.com/openlinksaas/api-server/notice_serv"
	"atomgit.com/openlinksaas/proto-gen-go.git/user_api"
	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

func getGiteeAccessToken(clientId, clientSecret, code string) (string, string, error) {
	query := make(url.Values)
	query.Add("grant_type", "authorization_code")
	query.Add("code", code)
	query.Add("client_id", clientId)
	query.Add("client_secret", clientSecret)
	query.Add("redirect_uri", "https://www.linksaas.pro/callback/gitee")

	reqUrl := fmt.Sprintf("https://gitee.com/oauth/token?%s", query.Encode())
	res, err := http.Post(reqUrl, "application/x-www-form-urlencoded", nil)

	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	resData, err := io.ReadAll(res.Body)
	if err != nil {
		return "", "", err
	}
	resObj := map[string]any{}
	err = json.Unmarshal(resData, &resObj)
	if err != nil {
		return "", "", err
	}

	//失败 {"error":"invalid_grant","error_description":"授权方式无效，或者登录回调地址无效、过期或已被撤销"}
	//成功 {"access_token":"c91ba7f72c7896f37c152754e952516a","token_type":"bearer","expires_in":86400,"refresh_token":"67b622718d8ac57398213aa2936c6ac50d0d670b48e11c1418b054b2335a860b","scope":"user_info projects issues","created_at":1716778376}

	errMsg, ok := resObj["error"]
	if ok {
		return "", "", fmt.Errorf(errMsg.(string))
	}
	accessToken := resObj["access_token"]
	refreshToken := resObj["refresh_token"]
	if accessToken == nil || refreshToken == nil {
		return "", "", fmt.Errorf("wrong response")
	}
	return accessToken.(string), refreshToken.(string), nil
}

func refreshGiteeAccessToken(refreshToken string) (string, string, error) {
	query := make(url.Values)
	query.Add("grant_type", "refresh_token")
	query.Add("refresh_token", refreshToken)

	reqUrl := fmt.Sprintf("https://gitee.com/oauth/token?%s", query.Encode())

	res, err := http.Post(reqUrl, "application/x-www-form-urlencoded", nil)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	resData, err := io.ReadAll(res.Body)
	if err != nil {
		return "", "", err
	}
	resObj := map[string]any{}
	err = json.Unmarshal(resData, &resObj)
	if err != nil {
		return "", "", err
	}
	//成功 {"access_token":"16c2d74f45c00a5bf289e026ee77df25","token_type":"bearer","expires_in":86400,"refresh_token":"37981438ea28b07437520b2eba8a890414e8ac2c79b3ff977ae589bdec4c6216","scope":"user_info projects issues","created_at":1716779215}

	//失败 {"error":"invalid_grant","error_description":"授权方式无效，或者登录回调地址无效、过期或已被撤销"}
	errMsg, ok := resObj["error"]
	if ok {
		return "", "", fmt.Errorf(errMsg.(string))
	}
	accessToken := resObj["access_token"]
	newRefreshToken := resObj["refresh_token"]
	if accessToken == nil || newRefreshToken == nil {
		return "", "", fmt.Errorf("wrong response")
	}
	return accessToken.(string), newRefreshToken.(string), nil
}

func getGiteeUserName(accessToken string) (string, string, string, error) {
	reqUrl := fmt.Sprintf("https://gitee.com/api/v5/user?access_token=%s", accessToken)
	req, err := http.NewRequest("GET", reqUrl, nil)
	if err != nil {
		return "", "", "", err
	}
	req.Header.Set("Content-Type", "application/json;charset=UTF-8")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer res.Body.Close()
	resData, err := io.ReadAll(res.Body)
	if err != nil {
		return "", "", "", err
	}
	resObj := map[string]any{}
	err = json.Unmarshal(resData, &resObj)
	if err != nil {
		return "", "", "", err
	}
	//失败返回
	// {"message":"401 Unauthorized: Access token does not exist"}
	//成功返回
	// {
	// 	"id": 10295679,
	// 	"login": "waibaoxia",
	// 	"name": "凌犀",
	// 	"avatar_url": "https://gitee.com/assets/no_portrait.png",
	// 	"url": "https://gitee.com/api/v5/users/waibaoxia",
	// 	"html_url": "https://gitee.com/waibaoxia",
	// 	"remark": "",
	// 	"followers_url": "https://gitee.com/api/v5/users/waibaoxia/followers",
	// 	"following_url": "https://gitee.com/api/v5/users/waibaoxia/following_url{/other_user}",
	// 	"gists_url": "https://gitee.com/api/v5/users/waibaoxia/gists{/gist_id}",
	// 	"starred_url": "https://gitee.com/api/v5/users/waibaoxia/starred{/owner}{/repo}",
	// 	"subscriptions_url": "https://gitee.com/api/v5/users/waibaoxia/subscriptions",
	// 	"organizations_url": "https://gitee.com/api/v5/users/waibaoxia/orgs",
	// 	"repos_url": "https://gitee.com/api/v5/users/waibaoxia/repos",
	// 	"events_url": "https://gitee.com/api/v5/users/waibaoxia/events{/privacy}",
	// 	"received_events_url": "https://gitee.com/api/v5/users/waibaoxia/received_events",
	// 	"type": "User",
	// 	"blog": null,
	// 	"weibo": null,
	// 	"bio": "",
	// 	"public_repos": 0,
	// 	"public_gists": 0,
	// 	"followers": 0,
	// 	"following": 0,
	// 	"stared": 0,
	// 	"watched": 7,
	// 	"created_at": "2022-01-06T23:18:15+08:00",
	// 	"updated_at": "2024-05-27T10:44:39+08:00",
	// 	"email": null
	// }
	errMsg, ok := resObj["message"]
	if ok {
		return "", "", "", fmt.Errorf(errMsg.(string))
	}
	login := resObj["login"]
	name := resObj["name"]
	avatarUrl := resObj["avatar_url"]
	if login == nil || name == nil || avatarUrl == nil {
		return "", "", "", fmt.Errorf("wrong response")
	}
	return "gitee:" + login.(string), name.(string), avatarUrl.(string), nil
}

func (apiImpl *UserApiImpl) loginGitee(ctx context.Context, req *user_api.LoginRequest) (*user_api.LoginResponse, error) {
	//获取accessToken
	accessToken, refreshToken, err := getGiteeAccessToken(apiImpl.servCfg.Gitee.ClientId, apiImpl.servCfg.Gitee.ClientSecret, req.Passwd)
	if err != nil {
		return nil, err
	}
	//获取用户信息
	userName, displayName, logoUri, err := getGiteeUserName(accessToken)
	if err != nil {
		return nil, err
	}
	//检查用户是否存在
	userInfoItem, err := user_dao.UserInfoDao.GetByName(ctx, userName)
	if err != nil { //用户不存在
		dbSess, err := dao.StartSession()
		if err != nil {
			return nil, err
		}
		defer dao.EndSession(dbSess)

		userId, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
			userId := uuid.NewString()
			err = api_common.CreateUser(sessCtx, userId, userName, displayName, logoUri, "", false, user_api.USER_TYPE_USER_TYPE_ATOM_GIT)
			if err != nil {
				return "", err
			}
			return userId, nil
		})
		if err != nil {
			return nil, err
		}
		userInfoItem, err = user_dao.UserInfoDao.Get(ctx, userId.(string))
		if err != nil {
			return &user_api.LoginResponse{
				Code:   user_api.LoginResponse_CODE_WRONG_USERNAME,
				ErrMsg: "用户不存在",
			}, nil
		}
		apiImpl.logger.Info("create user success in atomgit login", zap.String("userName", userName))
	} else {
		if userInfoItem.BasicInfo.DisplayName != displayName || userInfoItem.BasicInfo.LogoUri != logoUri {
			err = user_dao.UserInfoDao.UpdateBasicInfo(ctx, userInfoItem.UserId, &user_dao.BasicUserInfoDbItem{
				DisplayName: displayName,
				LogoUri:     logoUri,
			})
			return nil, err
		}
	}
	userInfoItem.BasicInfo.DisplayName = displayName
	userInfoItem.BasicInfo.LogoUri = logoUri
	//创建会话
	noticeKey, ok := notice_serv.GetUserKey(userInfoItem.UserId)
	if !ok {
		return nil, errors.New("get sub key failed")
	}
	secretItem, err := user_dao.UserSecretDao.Get(ctx, userInfoItem.UserId)
	if err != nil {
		secretItem = &user_dao.UserSecretDbItem{}
	}
	//创建会话
	sessionId := uniuri.NewLen(32) + strings.ReplaceAll(uuid.NewString(), "-", "")

	dao.CacheDao.SetSession(ctx, &dao.SessionDbItem{
		SessionId:         sessionId,
		UserId:            userInfoItem.UserId,
		UserName:          userInfoItem.UserName,
		DisplayName:       userInfoItem.BasicInfo.DisplayName,
		LogoUri:           userInfoItem.BasicInfo.LogoUri,
		UserType:          uint32(user_api.USER_TYPE_USER_TYPE_ATOM_GIT),
		TestAccount:       userInfoItem.TestAccount,
		ExtraAccessToken:  accessToken,
		ExtraRefreshToken: refreshToken,
		ExtraLastRefresh:  time.Now().Unix(),
	})

	go sendOnlineNotice(userInfoItem.UserId)

	return &user_api.LoginResponse{
		Code:       user_api.LoginResponse_CODE_OK,
		SessionId:  sessionId,
		UserInfo:   userInfoItem.ToUserInfo(),
		NoticeUrl:  apiImpl.bokerAddr + "user/" + userInfoItem.UserId + "/",
		NoticeKey:  noticeKey,
		UserSecret: secretItem.Secret,
		ExtraToken: accessToken,
	}, nil
}
