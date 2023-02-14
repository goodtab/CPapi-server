package project_requirement_api_serv

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_requirement_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/requirement_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectRequirementApiImpl) CreateCate(ctx context.Context, req *project_requirement_api.CreateCateRequest) (*project_requirement_api.CreateCateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.CreateCateResponse{
			Code:   project_requirement_api.CreateCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.CreateCateResponse{
			Code:   project_requirement_api.CreateCateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.CreateCateResponse{
			Code:   project_requirement_api.CreateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_requirement_api.CreateCateResponse{
			Code:   project_requirement_api.CreateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	req.CateName = strings.Trim(req.CateName, " \t\r\n")
	if req.CateName == "" {
		return &project_requirement_api.CreateCateResponse{
			Code:   project_requirement_api.CreateCateResponse_CODE_WRONG_CATE_NAME,
			ErrMsg: "错误的类别名称",
		}, nil
	}

	cateId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.CateInfoDao.Insert(sessCtx, &requirement_dao.CateInfoDbItem{
			CateId:           cateId,
			ProjectId:        req.ProjectId,
			CateName:         req.CateName,
			RequirementCount: 0,
			CreateUserId:     sessionItem.UserId,
			CreateTime:       nowTime,
			UpdateUserId:     sessionItem.UserId,
			UpdateTime:       nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_requirement_api.CreateCateResponse{
			Code:   project_requirement_api.CreateCateResponse_CODE_OK,
			CateId: cateId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateCateEvent(sessionItem, req, projectItem, cateId, nowTime)
	return ret.(*project_requirement_api.CreateCateResponse), nil
}

func (apiImpl *ProjectRequirementApiImpl) ListCate(ctx context.Context, req *project_requirement_api.ListCateRequest) (*project_requirement_api.ListCateResponse, error) {
	emptyList := []*project_requirement_api.CateInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.ListCateResponse{
			Code:         project_requirement_api.ListCateResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			CateInfoList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.ListCateResponse{
			Code:         project_requirement_api.ListCateResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			CateInfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.ListCateResponse{
			Code:         project_requirement_api.ListCateResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			CateInfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	cateItemList, err := requirement_dao.CateInfoDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, cateItem := range cateItemList {
		memberUserIdList = append(memberUserIdList, cateItem.CreateUserId)
		memberUserIdList = append(memberUserIdList, cateItem.UpdateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//生成结果
	cateInfoList := []*project_requirement_api.CateInfo{}
	for _, cateItem := range cateItemList {
		cateInfo := cateItem.ToCateInfo()
		createMember, ok := memberInfoMap[cateItem.CreateUserId]
		if ok {
			cateInfo.CreateDisplayName = createMember.DisplayName
			cateInfo.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[cateItem.UpdateUserId]
		if ok {
			cateInfo.UpdateDisplayName = updateMember.DisplayName
			cateInfo.UpdateLogoUri = updateMember.LogoUri
		}
		cateInfoList = append(cateInfoList, cateInfo)
	}

	return &project_requirement_api.ListCateResponse{
		Code:         project_requirement_api.ListCateResponse_CODE_OK,
		CateInfoList: cateInfoList,
	}, nil
}

func (apiImpl *ProjectRequirementApiImpl) UpdateCate(ctx context.Context, req *project_requirement_api.UpdateCateRequest) (*project_requirement_api.UpdateCateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.UpdateCateResponse{
			Code:   project_requirement_api.UpdateCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.UpdateCateResponse{
			Code:   project_requirement_api.UpdateCateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.UpdateCateResponse{
			Code:   project_requirement_api.UpdateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_requirement_api.UpdateCateResponse{
			Code:   project_requirement_api.UpdateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	cateItem, err := requirement_dao.CateInfoDao.Get(ctx, req.ProjectId, req.CateId)
	if err != nil {
		return &project_requirement_api.UpdateCateResponse{
			Code:   project_requirement_api.UpdateCateResponse_CODE_NO_CATE,
			ErrMsg: "需求分类不存在",
		}, nil
	}
	req.CateName = strings.Trim(req.CateName, " \t\r\n")
	if req.CateName == "" {
		return &project_requirement_api.UpdateCateResponse{
			Code:   project_requirement_api.UpdateCateResponse_CODE_WRONG_CATE_NAME,
			ErrMsg: "错误的类别名称",
		}, nil
	}
	if cateItem.CateName == req.CateName {
		return &project_requirement_api.UpdateCateResponse{
			Code: project_requirement_api.UpdateCateResponse_CODE_OK,
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.CateInfoDao.UpdateCateName(sessCtx, req.ProjectId, req.CateId, req.CateName, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_requirement_api.UpdateCateResponse{
			Code: project_requirement_api.UpdateCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateCateEvent(sessionItem, req, projectItem, cateItem, nowTime)
	return ret.(*project_requirement_api.UpdateCateResponse), nil
}
func (apiImpl *ProjectRequirementApiImpl) RemoveCate(ctx context.Context, req *project_requirement_api.RemoveCateRequest) (*project_requirement_api.RemoveCateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.RemoveCateResponse{
			Code:   project_requirement_api.RemoveCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.RemoveCateResponse{
			Code:   project_requirement_api.RemoveCateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.RemoveCateResponse{
			Code:   project_requirement_api.RemoveCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_requirement_api.RemoveCateResponse{
			Code:   project_requirement_api.RemoveCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	cateItem, err := requirement_dao.CateInfoDao.Get(ctx, req.ProjectId, req.CateId)
	if err != nil {
		return &project_requirement_api.RemoveCateResponse{
			Code:   project_requirement_api.RemoveCateResponse_CODE_NO_CATE,
			ErrMsg: "需求分类不存在",
		}, nil
	}
	count, err := requirement_dao.RequirementInfoDao.Count(ctx, &requirement_dao.LinkRequirementParam{
		ProjectId:            req.ProjectId,
		FilterByCateId:       true,
		CateId:               req.CateId,
		FilterByKeyword:      false,
		Keyword:              "",
		FilterByHasLinkIssue: false,
		HasLinkIssue:         false,
	})
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return &project_requirement_api.RemoveCateResponse{
			Code:   project_requirement_api.RemoveCateResponse_CODE_HAS_REQUIRE_MENT,
			ErrMsg: "非空需求分类",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.CateInfoDao.Remove(sessCtx, req.ProjectId, req.CateId)
		if err != nil {
			return nil, err
		}
		return &project_requirement_api.RemoveCateResponse{
			Code: project_requirement_api.RemoveCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveCateEvent(sessionItem, projectItem, cateItem, nowTime)
	return ret.(*project_requirement_api.RemoveCateResponse), nil
}
