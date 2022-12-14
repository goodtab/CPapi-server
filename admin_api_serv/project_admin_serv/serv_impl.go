package project_admin_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/server/admin-proto-gen-go/project_admin"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/config"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectAdminApiImpl struct {
	project_admin.UnimplementedProjectAdminApiServer
	adminSecret string
	restrictCfg *config.RestrictCfg
}

func NewProjectAdminApiImpl(secret string, restrictCfg *config.RestrictCfg) *ProjectAdminApiImpl {
	return &ProjectAdminApiImpl{adminSecret: secret, restrictCfg: restrictCfg}
}

func (apiImpl *ProjectAdminApiImpl) List(ctx context.Context, req *project_admin.ListRequest) (*project_admin.ListResponse, error) {
	emptyList := []*project_admin.ProjectInfo{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &project_admin.ListResponse{
			Code:     project_admin.ListResponse_CODE_AUTH_ERROR,
			ErrMsg:   "请求时间戳偏差过大",
			InfoList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &project_admin.ListResponse{
			Code:     project_admin.ListResponse_CODE_AUTH_ERROR,
			ErrMsg:   "签名错误",
			InfoList: emptyList,
		}, nil
	}

	count := uint32(0)
	projectItemList := []*project_dao.ProjectInfoDbItem{}

	if req.FilterByMemberUserId {
		projectIdList, err := project_dao.MemberInfoDao.ListProjectByMember(ctx, req.MemberUserId)
		if err != nil {
			return nil, err
		}
		count = uint32(len(projectIdList))
		if count > 0 {
			start := req.Offset
			if start >= count {
				start = count - 1
			}
			end := start + req.Limit
			if end > count {
				end = count
			}
			projectIdList = projectIdList[start:end]
			projectItemList, err = project_dao.ProjectInfoDao.ListById(ctx, projectIdList, false, false)
			if err != nil {
				return nil, err
			}
		}
	} else {
		count, err = project_dao.ProjectInfoDao.CountAll(ctx)
		if err != nil {
			return nil, err
		}
		projectItemList, err = project_dao.ProjectInfoDao.ListAll(ctx, int64(req.Offset), int64(req.Limit))
		if err != nil {
			return nil, err
		}
	}
	userIdList := []string{}
	for _, projectItem := range projectItemList {
		userIdList = append(userIdList, projectItem.OwnerUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	infoList := []*project_admin.ProjectInfo{}
	for _, projectItem := range projectItemList {
		displayName := ""
		logoUri := ""
		userItem, ok := userItemMap[projectItem.OwnerUserId]
		if ok {
			displayName = userItem.BasicInfo.DisplayName
			logoUri = userItem.BasicInfo.LogoUri
		}
		infoList = append(infoList, projectItem.ToProjectAdminInfo(displayName, logoUri))
	}
	return &project_admin.ListResponse{
		Code:       project_admin.ListResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *ProjectAdminApiImpl) ListById(ctx context.Context, req *project_admin.ListByIdRequest) (*project_admin.ListByIdResponse, error) {
	emptyList := []*project_admin.ProjectInfo{}
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &project_admin.ListByIdResponse{
			Code:     project_admin.ListByIdResponse_CODE_AUTH_ERROR,
			ErrMsg:   "请求时间戳偏差过大",
			InfoList: emptyList,
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &project_admin.ListByIdResponse{
			Code:     project_admin.ListByIdResponse_CODE_AUTH_ERROR,
			ErrMsg:   "签名错误",
			InfoList: emptyList,
		}, nil
	}

	projectItemList, err := project_dao.ProjectInfoDao.ListById(ctx, req.ProjectIdList, false, false)
	if err != nil {
		return nil, err
	}
	userIdList := []string{}
	for _, projectItem := range projectItemList {
		userIdList = append(userIdList, projectItem.OwnerUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	infoList := []*project_admin.ProjectInfo{}
	for _, projectItem := range projectItemList {
		displayName := ""
		logoUri := ""
		userItem, ok := userItemMap[projectItem.OwnerUserId]
		if ok {
			displayName = userItem.BasicInfo.DisplayName
			logoUri = userItem.BasicInfo.LogoUri
		}
		infoList = append(infoList, projectItem.ToProjectAdminInfo(displayName, logoUri))
	}
	return &project_admin.ListByIdResponse{
		Code:     project_admin.ListByIdResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *ProjectAdminApiImpl) Create(ctx context.Context, req *project_admin.CreateRequest) (*project_admin.CreateResponse, error) {
	timeDiff := utils.DiffAdminAuthTime(req.AuthInfo.TimeStamp)
	if timeDiff > 60 {
		return &project_admin.CreateResponse{
			Code:   project_admin.CreateResponse_CODE_AUTH_ERROR,
			ErrMsg: "请求时间戳偏差过大",
		}, nil
	}
	signCode, err := utils.GenAdminAuthSignCode(req.AuthInfo.TimeStamp, req.AuthInfo.RandomStr, apiImpl.adminSecret)
	if err != nil {
		return nil, err
	}
	if signCode != req.AuthInfo.SignCode {
		return &project_admin.CreateResponse{
			Code:   project_admin.CreateResponse_CODE_AUTH_ERROR,
			ErrMsg: "签名错误",
		}, nil
	}
	//检查用户是否存在
	userInfoItem, err := user_dao.UserInfoDao.Get(ctx, req.CreateUserId)
	if err != nil {
		return &project_admin.CreateResponse{
			Code:   project_admin.CreateResponse_CODE_NO_CREATE_USER,
			ErrMsg: "用户不存在",
		}, nil
	}

	projectId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = api_common.AddProject(sessCtx, projectId, req.ProjectName, req.ProjectDesc, userInfoItem.UserId, nowTime, apiImpl.restrictCfg)
		if err != nil {
			return nil, err
		}
		return &project_admin.CreateResponse{
			Code:      project_admin.CreateResponse_CODE_OK,
			ProjectId: projectId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToProjectScope(ctx, projectId, &notices_project.AddMemberNotice{
		ProjectId:    projectId,
		MemberUserId: req.CreateUserId,
	})
	return ret.(*project_admin.CreateResponse), nil
}
