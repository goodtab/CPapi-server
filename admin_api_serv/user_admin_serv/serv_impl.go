package user_admin_serv

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/admin-proto-gen-go/user_admin"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type UserAdminApiImpl struct {
	user_admin.UnimplementedUserAdminApiServer
	adminSecret string
}

func NewUserAdminApiImpl(secret string) *UserAdminApiImpl {
	return &UserAdminApiImpl{adminSecret: secret}
}

func (apiImpl *UserAdminApiImpl) List(ctx context.Context, req *user_admin.ListRequest) (*user_admin.ListResponse, error) {
	emptyList := []*user_admin.UserInfo{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &user_admin.ListResponse{
			Code:     user_admin.ListResponse_CODE_AUTH_ERROR,
			ErrMsg:   "请求时间戳偏差过大",
			UserList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &user_admin.ListResponse{
			Code:     user_admin.ListResponse_CODE_AUTH_ERROR,
			ErrMsg:   "签名错误",
			UserList: emptyList,
		}, nil
	}

	count, err := user_dao.UserInfoDao.CountAll(ctx, req.FilterByState, uint32(req.State))
	if err != nil {
		return nil, err
	}
	userItemList, err := user_dao.UserInfoDao.ListAll(ctx, req.FilterByState, uint32(req.State), int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	userList := []*user_admin.UserInfo{}
	for _, userItem := range userItemList {
		userList = append(userList, userItem.ToUserAdminInfo())
	}
	return &user_admin.ListResponse{
		Code:       user_admin.ListResponse_CODE_OK,
		TotalCount: count,
		UserList:   userList,
	}, nil
}

func (apiImpl *UserAdminApiImpl) ListById(ctx context.Context, req *user_admin.ListByIdRequest) (*user_admin.ListByIdResponse, error) {
	emptyList := []*user_admin.UserInfo{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &user_admin.ListByIdResponse{
			Code:     user_admin.ListByIdResponse_CODE_AUTH_ERROR,
			ErrMsg:   "请求时间戳偏差过大",
			UserList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &user_admin.ListByIdResponse{
			Code:     user_admin.ListByIdResponse_CODE_AUTH_ERROR,
			ErrMsg:   "签名错误",
			UserList: emptyList,
		}, nil
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, req.UserIdList)
	if err != nil {
		return nil, err
	}
	userList := []*user_admin.UserInfo{}
	for _, userItem := range userItemList {
		userList = append(userList, userItem.ToUserAdminInfo())
	}
	return &user_admin.ListByIdResponse{
		Code:     user_admin.ListByIdResponse_CODE_OK,
		UserList: userList,
	}, nil
}

func (apiImpl *UserAdminApiImpl) ListByUserName(ctx context.Context, req *user_admin.ListByUserNameRequest) (*user_admin.ListByUserNameResponse, error) {
	emptyList := []*user_admin.UserInfo{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &user_admin.ListByUserNameResponse{
			Code:     user_admin.ListByUserNameResponse_CODE_AUTH_ERROR,
			ErrMsg:   "请求时间戳偏差过大",
			UserList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &user_admin.ListByUserNameResponse{
			Code:     user_admin.ListByUserNameResponse_CODE_AUTH_ERROR,
			ErrMsg:   "签名错误",
			UserList: emptyList,
		}, nil
	}
	userItemList, err := user_dao.UserInfoDao.ListByName(ctx, req.UserNameList)
	if err != nil {
		return nil, err
	}
	userList := []*user_admin.UserInfo{}
	for _, userItem := range userItemList {
		userList = append(userList, userItem.ToUserAdminInfo())
	}
	return &user_admin.ListByUserNameResponse{
		Code:     user_admin.ListByUserNameResponse_CODE_OK,
		UserList: userList,
	}, nil
}

func (apiImpl *UserAdminApiImpl) SetState(ctx context.Context, req *user_admin.SetStateRequest) (*user_admin.SetStateResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &user_admin.SetStateResponse{
			Code:   user_admin.SetStateResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &user_admin.SetStateResponse{
			Code:   user_admin.SetStateResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}
	exist, err := user_dao.UserInfoDao.ExistById(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_admin.SetStateResponse{
			Code:   user_admin.SetStateResponse_CODE_NO_USER,
			ErrMsg: "用户不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_dao.UserInfoDao.UpdateUserState(sessCtx, req.UserId, uint32(req.UserState))
		if err != nil {
			return nil, err
		}
		return &user_admin.SetStateResponse{
			Code: user_admin.SetStateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_admin.SetStateResponse), nil
}

func (apiImpl *UserAdminApiImpl) Create(ctx context.Context, req *user_admin.CreateRequest) (*user_admin.CreateResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &user_admin.CreateResponse{
			Code:   user_admin.CreateResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &user_admin.CreateResponse{
			Code:   user_admin.CreateResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}
	if len(strings.Trim(req.Password, " \r\n\t")) < 6 {
		return &user_admin.CreateResponse{
			Code:   user_admin.CreateResponse_CODE_SIMPLE_PASSWORD,
			ErrMsg: "密码过于简单",
		}, nil
	}

	exist, err := user_dao.UserInfoDao.ExistByName(ctx, req.UserName)
	if err != nil {
		return nil, err
	}
	if exist {
		return &user_admin.CreateResponse{
			Code:   user_admin.CreateResponse_CODE_USER_EXIST,
			ErrMsg: "用户已经存在",
		}, nil
	}

	userId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = api_common.CreateUser(sessCtx, userId, req.UserName, req.DisplayName, "", req.Password)
		if err != nil {
			return nil, err
		}
		return &user_admin.CreateResponse{
			Code:   user_admin.CreateResponse_CODE_OK,
			UserId: userId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_admin.CreateResponse), nil
}

func (apiImpl *UserAdminApiImpl) ResetPassword(ctx context.Context, req *user_admin.ResetPasswordRequest) (*user_admin.ResetPasswordResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &user_admin.ResetPasswordResponse{
			Code:   user_admin.ResetPasswordResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &user_admin.ResetPasswordResponse{
			Code:   user_admin.ResetPasswordResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}

	exist, err := user_dao.UserInfoDao.ExistById(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_admin.ResetPasswordResponse{
			Code:   user_admin.ResetPasswordResponse_CODE_NO_USER,
			ErrMsg: "用户不存在",
		}, nil
	}
	if len(strings.Trim(req.Password, " \r\n\t")) < 6 {
		return &user_admin.ResetPasswordResponse{
			Code:   user_admin.ResetPasswordResponse_CODE_SIMPLE_PASSWORD,
			ErrMsg: "密码过于简单",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_dao.UserPasswdDao.Set(sessCtx, req.UserId, req.Password)
		if err != nil {
			return nil, err
		}
		return &user_admin.ResetPasswordResponse{
			Code: user_admin.ResetPasswordResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_admin.ResetPasswordResponse), nil
}
