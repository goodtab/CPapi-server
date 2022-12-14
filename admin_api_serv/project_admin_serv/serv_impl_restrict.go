package project_admin_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/server/admin-proto-gen-go/project_admin"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/restrict_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectAdminApiImpl) ListRestrictById(ctx context.Context, req *project_admin.ListRestrictByIdRequest) (*project_admin.ListRestrictByIdResponse, error) {
	emptyList := []*project_admin.ProjectRestrict{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &project_admin.ListRestrictByIdResponse{
			Code:         project_admin.ListRestrictByIdResponse_CODE_AUTH_ERROR,
			ErrMsg:       "请求时间戳偏差过大",
			RestrictList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &project_admin.ListRestrictByIdResponse{
			Code:         project_admin.ListRestrictByIdResponse_CODE_AUTH_ERROR,
			ErrMsg:       "签名错误",
			RestrictList: emptyList,
		}, nil
	}

	restrictItemList, err := restrict_dao.ProjectRestrictDao.ListById(ctx, req.ProjectIdList)
	if err != nil {
		return nil, err
	}
	restrictList := []*project_admin.ProjectRestrict{}
	for _, restrictItem := range restrictItemList {
		restrictList = append(restrictList, restrictItem.ToProjectRestrict())
	}
	return &project_admin.ListRestrictByIdResponse{
		Code:         project_admin.ListRestrictByIdResponse_CODE_OK,
		RestrictList: restrictList,
	}, nil
}

func (apiImpl *ProjectAdminApiImpl) SetRestrict(ctx context.Context, req *project_admin.SetRestrictRequest) (*project_admin.SetRestrictResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &project_admin.SetRestrictResponse{
			Code:   project_admin.SetRestrictResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &project_admin.SetRestrictResponse{
			Code:   project_admin.SetRestrictResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}

	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.Restrict.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_admin.SetRestrictResponse{
			Code:   project_admin.SetRestrictResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = restrict_dao.ProjectRestrictDao.Set(sessCtx, &restrict_dao.ProjectRestrictDbItem{
			ProjectId:        req.Restrict.ProjectId,
			MaxOpenChannel:   req.Restrict.MaxOpenChannel,
			MaxMemberCount:   req.Restrict.MaxMemberCount,
			MaxDocSpaceCount: req.Restrict.MaxDocSpaceCount,
			MaxDocCount:      req.Restrict.MaxDocCount,
		})
		if err != nil {
			return nil, err
		}
		return &project_admin.SetRestrictResponse{
			Code: project_admin.SetRestrictResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_admin.SetRestrictResponse), nil
}

func (apiImpl *ProjectAdminApiImpl) RemoveRestrict(ctx context.Context, req *project_admin.RemoveRestrictRequest) (*project_admin.RemoveRestrictResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &project_admin.RemoveRestrictResponse{
			Code:   project_admin.RemoveRestrictResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &project_admin.RemoveRestrictResponse{
			Code:   project_admin.RemoveRestrictResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}

	//检查项目是否存在
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_admin.RemoveRestrictResponse{
			Code:   project_admin.RemoveRestrictResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = restrict_dao.ProjectRestrictDao.Remove(sessCtx, req.ProjectId)
		if err != nil {
			return nil, err
		}
		return &project_admin.RemoveRestrictResponse{
			Code: project_admin.RemoveRestrictResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_admin.RemoveRestrictResponse), nil
}
