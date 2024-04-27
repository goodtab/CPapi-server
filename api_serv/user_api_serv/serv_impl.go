//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package user_api_serv

import (
	"context"
	"errors"
	"strings"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/config"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/api-server/dao/user_dao"
	"atomgit.com/openlinksaas/api-server/notice_serv"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/notices/notices_project"
	"atomgit.com/openlinksaas/proto-gen-go.git/user_api"
	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"github.com/mojocn/base64Captcha"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

type UserApiImpl struct {
	user_api.UnimplementedUserApiServer
	bokerAddr  string
	mailAddr   string
	smsAddr    string
	atomGitCfg *config.AtomGitCfg
	logger     *zap.Logger
}

func NewUserApiImpl(bokerAddr, mailAddr, smsAddr string, atomGitCfg *config.AtomGitCfg, logger *zap.Logger) *UserApiImpl {
	if !strings.HasSuffix(bokerAddr, "/") {
		bokerAddr = bokerAddr + "/"
	}
	go watchUser()
	return &UserApiImpl{
		bokerAddr:  bokerAddr,
		mailAddr:   mailAddr,
		smsAddr:    smsAddr,
		logger:     logger,
		atomGitCfg: atomGitCfg,
	}
}

func (apiImpl *UserApiImpl) GenCaptcha(ctx context.Context, req *user_api.GenCaptchaRequest) (*user_api.GenCaptchaResponse, error) {
	driver := base64Captcha.NewDriverDigit(80, 240, 4, 0.7, 80)
	captchaId, captchaValue, _ := driver.GenerateIdQuestionAnswer()
	err := dao.CacheDao.SetCaptcha(ctx, captchaId, captchaValue)
	if err != nil {
		return nil, err
	}
	item, err := driver.DrawCaptcha(captchaValue)
	if err != nil {
		return nil, err
	}
	return &user_api.GenCaptchaResponse{
		Code:        user_api.GenCaptchaResponse_CODE_OK,
		CaptchaId:   captchaId,
		Base64Image: item.EncodeB64string(),
	}, nil

}

func (apiImpl *UserApiImpl) PreRegister(ctx context.Context, req *user_api.PreRegisterRequest) (*user_api.PreRegisterResponse, error) {
	//验证captcha
	captchaValue, err := dao.CacheDao.GetCaptcha(ctx, req.CaptchaId)
	// fmt.Println("cmp captcha", captchaValue, req.CaptchaValue, err)
	if err != nil {
		apiImpl.logger.Warn("miss captcha in pre register", zap.String("userName", req.UserName))
		return &user_api.PreRegisterResponse{
			Code:   user_api.PreRegisterResponse_CODE_WRONG_CAPTCHA,
			ErrMsg: "错误的验证码",
		}, nil
	}
	defer dao.CacheDao.RemoveCaptcha(ctx, req.CaptchaId)
	if captchaValue != req.CaptchaValue {
		apiImpl.logger.Warn("wrong captcha in pre register", zap.String("userName", req.UserName), zap.String("captcha", captchaValue), zap.String("userInput", req.CaptchaValue))
		return &user_api.PreRegisterResponse{
			Code:   user_api.PreRegisterResponse_CODE_WRONG_CAPTCHA,
			ErrMsg: "错误的验证码",
		}, nil
	}

	//检测用户是否存在
	exist, err := user_dao.UserInfoDao.ExistByName(ctx, req.UserName)
	if err != nil {
		apiImpl.logger.Error("check user exist error in pre register", zap.Error(err))
		return nil, err
	}
	if exist {
		apiImpl.logger.Warn("user exist in pre register", zap.String("userName", req.UserName))
		return &user_api.PreRegisterResponse{
			Code:   user_api.PreRegisterResponse_CODE_USER_EXIST,
			ErrMsg: "账号已存在",
		}, nil
	}
	//检测是邮箱还是手机
	accountType := getAccountType(req.UserName)
	if accountType == ACCOUNT_OTHER {
		apiImpl.logger.Warn("wrong account type in pre register", zap.String("userName", req.UserName))
		return &user_api.PreRegisterResponse{
			Code:   user_api.PreRegisterResponse_CODE_INVALID_USERNAME,
			ErrMsg: "只支持手机号和邮箱",
		}, nil
	}
	lastTime := dao.CacheDao.GetAuthCodeTime(ctx, req.UserName)
	if (time.Now().Unix() - lastTime) < 60 {
		apiImpl.logger.Warn("req to freq in pre register", zap.String("userName", req.UserName))
		return &user_api.PreRegisterResponse{
			Code:   user_api.PreRegisterResponse_CODE_TOO_FREQUENCY,
			ErrMsg: "请求过于频繁",
		}, nil
	}
	authCode := uniuri.NewLenChars(6, []byte("0123456789"))

	err = dao.CacheDao.SetAuthCode(ctx, req.UserName, authCode)
	if err != nil {
		return nil, err
	}
	dao.CacheDao.SetAuthCodeTime(ctx, req.UserName, time.Now().Unix())

	if accountType == ACCOUNT_EMAIL { //发送邮件
		if apiImpl.mailAddr == "" {
			return &user_api.PreRegisterResponse{
				Code:   user_api.PreRegisterResponse_CODE_NO_MAIL_SERVER,
				ErrMsg: "未配置邮件发送服务",
			}, nil
		}
		err = utils.SendRegMail(ctx, apiImpl.mailAddr, req.UserName, authCode)
		if err != nil {
			apiImpl.logger.Error("send email fail in pre register", zap.String("userName", req.UserName), zap.Error(err))
			return nil, err
		}
	} else if accountType == ACCOUNT_PHONE {
		if apiImpl.smsAddr == "" {
			return &user_api.PreRegisterResponse{
				Code:   user_api.PreRegisterResponse_CODE_NO_SMS_SERVER,
				ErrMsg: "未配置短信发送服务",
			}, nil
		}
		err = utils.SendRegSms(ctx, apiImpl.smsAddr, req.UserName, authCode)
		if err != nil {
			apiImpl.logger.Error("send sms fail in pre register", zap.String("userName", req.UserName), zap.Error(err))
			return nil, err
		}
	}
	apiImpl.logger.Info("send auth code success in pre register", zap.String("userName", req.UserName), zap.String("authCode", authCode))
	return &user_api.PreRegisterResponse{
		Code: user_api.PreRegisterResponse_CODE_OK,
	}, nil
}

func (apiImpl *UserApiImpl) Register(ctx context.Context, req *user_api.RegisterRequest) (*user_api.RegisterResponse, error) {
	authCode, err := dao.CacheDao.GetAuthCode(ctx, req.UserName)
	if err != nil {
		apiImpl.logger.Warn("miss auth code in register", zap.String("userName", req.UserName))
		return &user_api.RegisterResponse{
			Code:   user_api.RegisterResponse_CODE_INVALID_AUTHCODE,
			ErrMsg: "错误的验证码",
		}, nil
	}
	if req.AuthCode != authCode {
		apiImpl.logger.Warn("wrong auth code in register", zap.String("userName", req.UserName), zap.String("authCode", authCode), zap.String("userInput", req.AuthCode))
		return &user_api.RegisterResponse{
			Code:   user_api.RegisterResponse_CODE_INVALID_AUTHCODE,
			ErrMsg: "错误的验证码",
		}, nil
	}
	exist, err := user_dao.UserInfoDao.ExistByName(ctx, req.UserName)
	if err != nil {
		apiImpl.logger.Error("check user exist error in register", zap.String("userName", req.UserName), zap.Error(err))
		return nil, err
	}
	if exist {
		apiImpl.logger.Warn("user exist in register", zap.String("userName", req.UserName))
		return &user_api.RegisterResponse{
			Code:   user_api.RegisterResponse_CODE_USER_EXIST,
			ErrMsg: "用户已存在",
		}, nil
	}
	userId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = api_common.CreateUser(sessCtx, userId, req.UserName, req.BasicInfo.DisplayName, req.BasicInfo.LogoUri, req.Passwd, false, user_api.USER_TYPE_USER_TYPE_INTERNAL)
		if err != nil {
			return nil, err
		}
		return &user_api.RegisterResponse{
			Code: user_api.RegisterResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		apiImpl.logger.Error("create user error in register", zap.String("userName", req.UserName), zap.Error(err))
		return nil, err
	}
	apiImpl.logger.Info("create user success in register", zap.String("userName", req.UserName))
	return ret.(*user_api.RegisterResponse), nil
}

func (apiImpl *UserApiImpl) Login(ctx context.Context, req *user_api.LoginRequest) (*user_api.LoginResponse, error) {
	if req.UserType == user_api.USER_TYPE_USER_TYPE_INTERNAL {
		return apiImpl.loginInternal(ctx, req)
	} else if req.UserType == user_api.USER_TYPE_USER_TYPE_ATOM_GIT {
		return apiImpl.loginAtomGit(ctx, req)
	}
	return &user_api.LoginResponse{
		Code:   user_api.LoginResponse_CODE_WRONG_USERNAME,
		ErrMsg: "用户不存在",
	}, nil
}

func (apiImpl *UserApiImpl) loginAtomGit(ctx context.Context, req *user_api.LoginRequest) (*user_api.LoginResponse, error) {
	//获取accessToken
	accessToken, refreshToken, err := getAtomGitAccessToken(apiImpl.atomGitCfg.ClientId, apiImpl.atomGitCfg.ClientSecret, req.Passwd)
	if err != nil {
		return nil, err
	}
	//获取用户信息
	userName, displayName, logoUri, err := getAtomGitUserName(accessToken)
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
		SessionId:           sessionId,
		UserId:              userInfoItem.UserId,
		UserName:            userInfoItem.UserName,
		DisplayName:         userInfoItem.BasicInfo.DisplayName,
		LogoUri:             userInfoItem.BasicInfo.LogoUri,
		UserType:            uint32(user_api.USER_TYPE_USER_TYPE_ATOM_GIT),
		TestAccount:         userInfoItem.TestAccount,
		AtomGitAccessToken:  accessToken,
		AtomGitRefreshToken: refreshToken,
		AtomGitLastRefresh:  time.Now().Unix(),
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

func (apiImpl *UserApiImpl) loginInternal(ctx context.Context, req *user_api.LoginRequest) (*user_api.LoginResponse, error) {
	userInfoItem, err := user_dao.UserInfoDao.GetByName(ctx, req.UserName)
	if err != nil {
		return &user_api.LoginResponse{
			Code:   user_api.LoginResponse_CODE_WRONG_USERNAME,
			ErrMsg: "用户不存在",
			UserInfo: &user_api.UserInfo{
				BasicInfo: &user_api.BasicUserInfo{},
			},
		}, nil
	}
	err = user_dao.UserPasswdDao.Auth(ctx, userInfoItem.UserId, req.Passwd)
	if err != nil {
		return &user_api.LoginResponse{
			Code:   user_api.LoginResponse_CODE_WRONG_PASSWD,
			ErrMsg: "密码错误",
			UserInfo: &user_api.UserInfo{
				BasicInfo: &user_api.BasicUserInfo{},
			},
		}, nil
	}
	if userInfoItem.UserState == uint32(user_api.USER_STATE_USER_STATE_FORBIDDEN) {
		return &user_api.LoginResponse{
			Code:   user_api.LoginResponse_CODE_USER_FORBIDDEN,
			ErrMsg: "用户被冻结",
			UserInfo: &user_api.UserInfo{
				BasicInfo: &user_api.BasicUserInfo{},
			},
		}, nil
	}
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
		SessionId:   sessionId,
		UserId:      userInfoItem.UserId,
		UserName:    userInfoItem.UserName,
		DisplayName: userInfoItem.BasicInfo.DisplayName,
		LogoUri:     userInfoItem.BasicInfo.LogoUri,
		UserType:    uint32(user_api.USER_TYPE_USER_TYPE_INTERNAL),
		TestAccount: userInfoItem.TestAccount,
	})

	go sendOnlineNotice(userInfoItem.UserId)

	return &user_api.LoginResponse{
		Code:       user_api.LoginResponse_CODE_OK,
		SessionId:  sessionId,
		UserInfo:   userInfoItem.ToUserInfo(),
		NoticeUrl:  apiImpl.bokerAddr + "user/" + userInfoItem.UserId + "/",
		NoticeKey:  noticeKey,
		UserSecret: secretItem.Secret,
		ExtraToken: "",
	}, nil
}

func (apiImpl *UserApiImpl) Logout(ctx context.Context, req *user_api.LogoutRequest) (*user_api.LogoutResponse, error) {
	dao.CacheDao.RemoveSession(ctx, req.SessionId)

	return &user_api.LogoutResponse{
		Code: user_api.LogoutResponse_CODE_OK,
	}, nil
}

func (apiImpl *UserApiImpl) Update(ctx context.Context, req *user_api.UpdateRequest) (*user_api.UpdateResponse, error) {
	sessItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_api.UpdateResponse{
			Code:   user_api.UpdateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := user_dao.UserInfoDao.UpdateBasicInfo(sessCtx, sessItem.UserId, &user_dao.BasicUserInfoDbItem{
			DisplayName: req.BasicInfo.DisplayName,
			LogoUri:     req.BasicInfo.LogoUri,
		})
		if err != nil {
			return nil, err
		}
		return &user_api.UpdateResponse{
			Code: user_api.UpdateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	dao.CacheDao.SetSession(ctx, &dao.SessionDbItem{
		SessionId:   sessItem.SessionId,
		UserId:      sessItem.UserId,
		UserName:    sessItem.UserName,
		DisplayName: req.BasicInfo.DisplayName,
		LogoUri:     req.BasicInfo.LogoUri,
		UserType:    uint32(user_api.USER_TYPE_USER_TYPE_INTERNAL),
		TestAccount: sessItem.TestAccount,
	})
	//发送更新信息通知
	projectIdList, err := project_dao.MemberInfoDao.ListProjectByMember(ctx, sessItem.UserId)
	if err == nil {
		for _, projectId := range projectIdList {
			go api_common.SendNoticeToProjectScope(context.Background(), projectId, &notices_project.UpdateMemberNotice{
				ProjectId:    projectId,
				MemberUserId: sessItem.UserId,
			})
		}
	}
	return ret.(*user_api.UpdateResponse), nil
}

func (apiImpl *UserApiImpl) UpdateFeature(ctx context.Context, req *user_api.UpdateFeatureRequest) (*user_api.UpdateFeatureResponse, error) {
	sessItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_api.UpdateFeatureResponse{
			Code:   user_api.UpdateFeatureResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_dao.UserInfoDao.UpdateFeatureInfo(sessCtx, sessItem.UserId, &user_dao.FeatureInfoDbItem{
			EnableProject:     req.Feature.EnableProject,
			EnableOrg:         req.Feature.EnableOrg,
			EnableSkillCenter: req.Feature.EnableSkillCenter,
		})
		if err != nil {
			return nil, err
		}
		return &user_api.UpdateFeatureResponse{
			Code: user_api.UpdateFeatureResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*user_api.UpdateFeatureResponse), nil
}

func (apiImpl *UserApiImpl) ChangePasswd(ctx context.Context, req *user_api.ChangePasswdRequest) (*user_api.ChangePasswdResponse, error) {
	sessItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_api.ChangePasswdResponse{
			Code:   user_api.ChangePasswdResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	if sessItem.TestAccount {
		return &user_api.ChangePasswdResponse{
			Code:   user_api.ChangePasswdResponse_CODE_WRONG_OLD_PASSWD,
			ErrMsg: "体验账号无法修改密码",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := user_dao.UserPasswdDao.ChangePasswd(sessCtx, sessItem.UserId, req.OldPasswd, req.NewPasswd)
		if err != nil {
			return &user_api.ChangePasswdResponse{
				Code:   user_api.ChangePasswdResponse_CODE_WRONG_OLD_PASSWD,
				ErrMsg: "原密码错误",
			}, nil
		}
		return &user_api.ChangePasswdResponse{
			Code: user_api.ChangePasswdResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_api.ChangePasswdResponse), nil
}

func (apiImpl *UserApiImpl) PreResetPassword(ctx context.Context, req *user_api.PreResetPasswordRequest) (*user_api.PreResetPasswordResponse, error) {
	captchaValue, err := dao.CacheDao.GetCaptcha(ctx, req.CaptchaId)
	if err != nil {
		return &user_api.PreResetPasswordResponse{
			Code:   user_api.PreResetPasswordResponse_CODE_WRONG_CAPTCHA,
			ErrMsg: "错误的验证码",
		}, nil
	}
	defer dao.CacheDao.RemoveCaptcha(ctx, req.CaptchaId)
	if captchaValue != req.CaptchaValue {
		return &user_api.PreResetPasswordResponse{
			Code:   user_api.PreResetPasswordResponse_CODE_WRONG_CAPTCHA,
			ErrMsg: "错误的验证码",
		}, nil
	}
	exist, err := user_dao.UserInfoDao.ExistByName(ctx, req.UserName)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_api.PreResetPasswordResponse{
			Code:   user_api.PreResetPasswordResponse_CODE_WRONG_USERNAME,
			ErrMsg: "错误的用户",
		}, nil
	}
	lastTime := dao.CacheDao.GetAuthCodeTime(ctx, req.UserName)
	if (time.Now().Unix() - lastTime) < 60 {
		return &user_api.PreResetPasswordResponse{
			Code:   user_api.PreResetPasswordResponse_CODE_TOO_FREQUENCY,
			ErrMsg: "请求过于频繁",
		}, nil
	}
	authCode := uniuri.NewLenChars(6, []byte("0123456789"))

	err = dao.CacheDao.SetAuthCode(ctx, req.UserName, authCode)
	if err != nil {
		return nil, err
	}
	dao.CacheDao.SetAuthCodeTime(ctx, req.UserName, time.Now().Unix())

	accountType := getAccountType(req.UserName)
	if accountType == ACCOUNT_EMAIL {
		if apiImpl.mailAddr == "" {
			return &user_api.PreResetPasswordResponse{
				Code:   user_api.PreResetPasswordResponse_CODE_NO_MAIL_SERVER,
				ErrMsg: "未配置邮件发送服务",
			}, nil
		}
		err = utils.SendResetMail(ctx, apiImpl.mailAddr, req.UserName, authCode)
		if err != nil {
			return nil, err
		}
	} else if accountType == ACCOUNT_PHONE {
		if apiImpl.smsAddr == "" {
			return &user_api.PreResetPasswordResponse{
				Code:   user_api.PreResetPasswordResponse_CODE_NO_SMS_SERVER,
				ErrMsg: "未配置短信发送服务",
			}, nil
		}
		err = utils.SendResetSms(ctx, apiImpl.smsAddr, req.UserName, authCode)
		if err != nil {
			return nil, err
		}
	}
	return &user_api.PreResetPasswordResponse{
		Code: user_api.PreResetPasswordResponse_CODE_OK,
	}, nil
}

func (apiImpl *UserApiImpl) ResetPassword(ctx context.Context, req *user_api.ResetPasswordRequest) (*user_api.ResetPasswordResponse, error) {
	authCode, err := dao.CacheDao.GetAuthCode(ctx, req.UserName)
	if err != nil {
		return &user_api.ResetPasswordResponse{
			Code:   user_api.ResetPasswordResponse_CODE_INVALID_AUTHCODE,
			ErrMsg: "错误的验证码",
		}, nil
	}
	if req.AuthCode != authCode {
		return &user_api.ResetPasswordResponse{
			Code:   user_api.ResetPasswordResponse_CODE_INVALID_AUTHCODE,
			ErrMsg: "错误的验证码",
		}, nil
	}
	userInfo, err := user_dao.UserInfoDao.GetByName(ctx, req.UserName)
	if err != nil {
		return &user_api.ResetPasswordResponse{
			Code:   user_api.ResetPasswordResponse_CODE_WRONG_USERNAME,
			ErrMsg: "错误的用户名",
		}, nil
	}

	if userInfo.TestAccount {
		return &user_api.ResetPasswordResponse{
			Code:   user_api.ResetPasswordResponse_CODE_WRONG_USERNAME,
			ErrMsg: "体验账号无法重置密码",
		}, nil
	}

	passwd := strings.Trim(req.Passwd, " \t\r\n")
	if len(passwd) < 6 || len(passwd) > 12 {
		return &user_api.ResetPasswordResponse{
			Code:   user_api.ResetPasswordResponse_CODE_WRONG_PASSWD,
			ErrMsg: "密码必须在6位至12位",
		}, nil
	}
	err = user_dao.UserPasswdDao.Set(ctx, userInfo.UserId, passwd)
	if err != nil {
		return nil, err
	}
	return &user_api.ResetPasswordResponse{
		Code: user_api.ResetPasswordResponse_CODE_OK,
	}, nil
}

func (apiImpl *UserApiImpl) KeepAlive(ctx context.Context, req *user_api.KeepAliveRequest) (*user_api.KeepAliveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_api.KeepAliveResponse{
			Code:   user_api.KeepAliveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	newExtraToken := ""
	//atomgit用户token两个小时未刷新
	if sessionItem.UserType == uint32(user_api.USER_TYPE_USER_TYPE_ATOM_GIT) && (time.Now().Unix()-sessionItem.AtomGitLastRefresh) > 7200 {
		accessToken, refreshToken, err := refreshAtomGitAccessToken(apiImpl.atomGitCfg.ClientId, apiImpl.atomGitCfg.ClientSecret, sessionItem.AtomGitRefreshToken)
		if err != nil {
			return nil, err
		}
		sessionItem.AtomGitAccessToken = accessToken
		sessionItem.AtomGitRefreshToken = refreshToken
		sessionItem.AtomGitLastRefresh = time.Now().Unix()
		dao.CacheDao.SetSession(ctx, sessionItem) //skip error check

		newExtraToken = accessToken
	}
	dao.CacheDao.KeepSessionAlive(ctx, req.SessionId)
	return &user_api.KeepAliveResponse{
		Code:          user_api.KeepAliveResponse_CODE_OK,
		NewExtraToken: newExtraToken,
	}, nil
}

func (apiImpl *UserApiImpl) CheckSession(ctx context.Context, req *user_api.CheckSessionRequest) (*user_api.CheckSessionResponse, error) {
	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	return &user_api.CheckSessionResponse{
		Code:  user_api.CheckSessionResponse_CODE_OK,
		Valid: ok,
	}, nil
}

type ProjectInfo struct {
	ProjectId   string `json:"projectId"`
	ProjectName string `json:"projectName"`
}

type AuthInfo struct {
	UserId          string       `json:"userId"`
	UserDisplayName string       `json:"userDisplayName"`
	ProjectInfo     *ProjectInfo `json:"projectInfo"`
}
