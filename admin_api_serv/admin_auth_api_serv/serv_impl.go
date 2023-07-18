package admin_auth_api_serv

import (
	"context"

	"github.com/dchest/uniuri"
	"golang.org/x/crypto/ssh"
	"jihulab.com/linksaas/proto-gen-go/admin_auth_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/config"
	"jihulab.com/linksaas/server/api-server/dao"
)

type AdminAuthApiImpl struct {
	admin_auth_api.UnimplementedAdminAuthApiServer
	adminCfgPath string
}

func NewAdminAuthApiImpl(adminCfgPath string) *AdminAuthApiImpl {
	return &AdminAuthApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *AdminAuthApiImpl) PreAuth(ctx context.Context, req *admin_auth_api.PreAuthRequest) (*admin_auth_api.PreAuthResponse, error) {
	//加载admin user配置
	adminUserCfgList, err := config.LoadAdminUserConfig(apiImpl.adminCfgPath)
	if err != nil {
		return nil, err
	}
	match := false
	for _, adminUserCfg := range adminUserCfgList {
		if req.UserName == adminUserCfg.UserName {
			match = true
			break
		}
	}
	if !match {
		return &admin_auth_api.PreAuthResponse{
			Code: admin_auth_api.PreAuthResponse_CODE_NO_USER,
		}, nil
	}

	chars := []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	adminSessionId := ""
	for {
		tmpId := uniuri.NewLenChars(64, chars)
		_, ok := dao.CacheDao.GetAdminSession(ctx, tmpId)
		if !ok {
			adminSessionId = tmpId
			break
		}
	}
	toSignStr := uniuri.NewLenChars(256, chars)

	err = dao.CacheDao.SetAdminSession(ctx, &dao.AdminSessionDbItem{
		AdminSessionId: adminSessionId,
		UserName:       req.UserName,
		ToSignStr:      toSignStr,
		AuthOk:         false,
	})
	if err != nil {
		return nil, err
	}

	return &admin_auth_api.PreAuthResponse{
		Code:           admin_auth_api.PreAuthResponse_CODE_OK,
		AdminSessionId: adminSessionId,
		ToSignStr:      toSignStr,
	}, nil
}

func (apiImpl *AdminAuthApiImpl) Auth(ctx context.Context, req *admin_auth_api.AuthRequest) (*admin_auth_api.AuthResponse, error) {
	emptyPermInfo := &admin_auth_api.AdminPermInfo{
		OrgPerm:            &admin_auth_api.OrgPerm{},
		UserPerm:           &admin_auth_api.UserPerm{},
		ProjectPerm:        &admin_auth_api.ProjectPerm{},
		ProjectMemberPerm:  &admin_auth_api.ProjectMemberPerm{},
		MenuPerm:           &admin_auth_api.MenuPerm{},
		AdPerm:             &admin_auth_api.AdPerm{},
		AppStorePerm:       &admin_auth_api.AppStorePerm{},
		BookStorePerm:      &admin_auth_api.BookStorePerm{},
		DockerTemplatePerm: &admin_auth_api.DockerTemplatePerm{},
	}
	//检查会话
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &admin_auth_api.AuthResponse{
			Code:          admin_auth_api.AuthResponse_CODE_WRONG_SESSION,
			ErrMsg:        "会话不存在",
			AdminPermInfo: emptyPermInfo,
		}, nil
	}
	//加载admin user配置
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}

	if sess.AuthOk {
		return &admin_auth_api.AuthResponse{
			Code:          admin_auth_api.AuthResponse_CODE_OK,
			AdminPermInfo: adminUserCfg.Perm.ToAdminPermInfo(),
		}, nil
	}

	pubKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(adminUserCfg.PubKey))
	if err != nil {
		return nil, err
	}
	err = pubKey.Verify([]byte(sess.ToSignStr), &ssh.Signature{
		Format: req.Sign.Format,
		Blob:   req.Sign.Blob,
		Rest:   req.Sign.Rest,
	})
	if err != nil {
		return &admin_auth_api.AuthResponse{
			Code:          admin_auth_api.AuthResponse_CODE_WRONG_SIGN,
			ErrMsg:        "错误的签名",
			AdminPermInfo: emptyPermInfo,
		}, nil
	}
	sess.ToSignStr = ""
	sess.AuthOk = true
	err = dao.CacheDao.SetAdminSession(ctx, sess)
	if err != nil {
		return nil, err
	}
	return &admin_auth_api.AuthResponse{
		Code:          admin_auth_api.AuthResponse_CODE_OK,
		AdminPermInfo: adminUserCfg.Perm.ToAdminPermInfo(),
	}, nil
}
