package fs_admin_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/admin-proto-gen-go/fs_admin"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/restrict_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type FsAdminApiImpl struct {
	fs_admin.UnimplementedFsAdminApiServer
	adminSecret string
}

func NewFsAdminApiImpl(secret string) *FsAdminApiImpl {
	return &FsAdminApiImpl{adminSecret: secret}
}

func (apiImpl *FsAdminApiImpl) ListRestrictById(ctx context.Context, req *fs_admin.ListRestrictByIdRequest) (*fs_admin.ListRestrictByIdResponse, error) {
	emptyList := []*fs_admin.FsRestrict{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &fs_admin.ListRestrictByIdResponse{
			Code:         fs_admin.ListRestrictByIdResponse_CODE_AUTH_ERROR,
			ErrMsg:       "请求时间戳偏差过大",
			RestrictList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &fs_admin.ListRestrictByIdResponse{
			Code:         fs_admin.ListRestrictByIdResponse_CODE_AUTH_ERROR,
			ErrMsg:       "签名错误",
			RestrictList: emptyList,
		}, nil
	}
	restrictItemList, err := restrict_dao.FsRestrictDao.ListById(ctx, req.FsIdList)
	if err != nil {
		return nil, err
	}
	restrictList := []*fs_admin.FsRestrict{}
	for _, restrictItem := range restrictItemList {
		restrictList = append(restrictList, restrictItem.ToFsRestrict())
	}
	return &fs_admin.ListRestrictByIdResponse{
		Code:         fs_admin.ListRestrictByIdResponse_CODE_OK,
		RestrictList: restrictList,
	}, nil
}

func (apiImpl *FsAdminApiImpl) SetRestrict(ctx context.Context, req *fs_admin.SetRestrictRequest) (*fs_admin.SetRestrictResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &fs_admin.SetRestrictResponse{
			Code:   fs_admin.SetRestrictResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &fs_admin.SetRestrictResponse{
			Code:   fs_admin.SetRestrictResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}

	//检查文件系统是否存在
	exist, err := fs_dao.FsInfoDao.Exist(ctx, req.Restrict.FsId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &fs_admin.SetRestrictResponse{
			Code:   fs_admin.SetRestrictResponse_CODE_NO_FS,
			ErrMsg: "文件系统不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = restrict_dao.FsRestrictDao.Set(sessCtx, &restrict_dao.FsRestrictDbItem{
			FsId:              req.Restrict.FsId,
			HasTtl:            req.Restrict.HasTtl,
			Ttl:               req.Restrict.Ttl,
			MaxFileSize:       req.Restrict.MaxFileSize,
			TotalSize:         req.Restrict.TotalSize,
			AutoRemoveOldFile: req.Restrict.AutoRemoveOldFile,
		})
		if err != nil {
			return nil, err
		}
		return &fs_admin.SetRestrictResponse{
			Code: fs_admin.SetRestrictResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*fs_admin.SetRestrictResponse), nil
}

func (apiImpl *FsAdminApiImpl) RemoveRestrict(ctx context.Context, req *fs_admin.RemoveRestrictRequest) (*fs_admin.RemoveRestrictResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &fs_admin.RemoveRestrictResponse{
			Code:   fs_admin.RemoveRestrictResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &fs_admin.RemoveRestrictResponse{
			Code:   fs_admin.RemoveRestrictResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}
	//检查文件系统是否存在
	exist, err := fs_dao.FsInfoDao.Exist(ctx, req.FsId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &fs_admin.RemoveRestrictResponse{
			Code:   fs_admin.RemoveRestrictResponse_CODE_NO_FS,
			ErrMsg: "文件系统不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = restrict_dao.FsRestrictDao.Remove(sessCtx, req.FsId)
		if err != nil {
			return nil, err
		}
		return &fs_admin.RemoveRestrictResponse{
			Code: fs_admin.RemoveRestrictResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*fs_admin.RemoveRestrictResponse), nil
}
