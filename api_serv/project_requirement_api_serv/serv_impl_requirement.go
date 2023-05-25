package project_requirement_api_serv

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/events/events_requirement"
	"jihulab.com/linksaas/proto-gen-go/project_api"
	"jihulab.com/linksaas/proto-gen-go/project_requirement_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/requirement_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectRequirementApiImpl) CreateRequirement(ctx context.Context, req *project_requirement_api.CreateRequirementRequest) (*project_requirement_api.CreateRequirementResponse, error) {
	if req.BaseInfo.TagIdList == nil {
		req.BaseInfo.TagIdList = []string{}
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.CreateRequirementResponse{
			Code:   project_requirement_api.CreateRequirementResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.CreateRequirementResponse{
			Code:   project_requirement_api.CreateRequirementResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.CreateRequirementResponse{
			Code:   project_requirement_api.CreateRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	req.BaseInfo.Title = strings.Trim(req.BaseInfo.Title, " \t\r\n")
	if req.BaseInfo.Title == "" {
		return &project_requirement_api.CreateRequirementResponse{
			Code:   project_requirement_api.CreateRequirementResponse_CODE_EMPTY_TITLE,
			ErrMsg: "需求标题为空",
		}, nil
	}

	cateItem := &requirement_dao.CateInfoDbItem{
		CateId:    "",
		ProjectId: req.ProjectId,
		CateName:  "未分类需求",
	}
	if req.CateId != "" {
		cateItem, err = requirement_dao.CateInfoDao.Get(ctx, req.ProjectId, req.CateId)
		if err != nil {
			return &project_requirement_api.CreateRequirementResponse{
				Code:   project_requirement_api.CreateRequirementResponse_CODE_NO_CATE,
				ErrMsg: "需求分类不存在",
			}, nil
		}
	}

	//检查标签
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_REQ)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	for _, tagId := range req.BaseInfo.TagIdList {
		_, ok = tagItemMap[tagId]
		if !ok {
			return &project_requirement_api.CreateRequirementResponse{
				Code:   project_requirement_api.CreateRequirementResponse_CODE_NO_TAG,
				ErrMsg: "标签不存在",
			}, nil
		}
	}

	requireId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.RequirementInfoDao.Insert(sessCtx, &requirement_dao.RequirementInfoDbItem{
			RequirementId: requireId,
			CateId:        req.CateId,
			ProjectId:     req.ProjectId,
			BaseInfo: requirement_dao.BaseRequirementInfoDbItem{
				Title:     req.BaseInfo.Title,
				Content:   req.BaseInfo.Content,
				TagIdList: req.BaseInfo.TagIdList,
			},
			IssueLinkCount:      0,
			CommentCount:        0,
			CreateUserId:        sessionItem.UserId,
			CreateTime:          nowTime,
			UpdateUserId:        sessionItem.UserId,
			UpdateTime:          nowTime,
			Closed:              false,
			FourQUrgencyValue:   0.0,
			FourQImportantValue: 0.0,
			KanoStat:            requirement_dao.KanoStatDbItem{},
			KanoBetter:          0.0,
		})
		if err != nil {
			return nil, err
		}
		if req.CateId != "" {
			count, err := requirement_dao.RequirementInfoDao.Count(sessCtx, &requirement_dao.LinkRequirementParam{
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
			err = requirement_dao.CateInfoDao.UpdateRequirementCount(sessCtx, req.ProjectId, req.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		return &project_requirement_api.CreateRequirementResponse{
			Code:          project_requirement_api.CreateRequirementResponse_CODE_OK,
			RequirementId: requireId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateRequirementEvent(sessionItem, req, projectItem, cateItem, requireId, nowTime)
	return ret.(*project_requirement_api.CreateRequirementResponse), nil
}

func (apiImpl *ProjectRequirementApiImpl) ListRequirement(ctx context.Context, req *project_requirement_api.ListRequirementRequest) (*project_requirement_api.ListRequirementResponse, error) {
	emptyList := []*project_requirement_api.RequirementInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.ListRequirementResponse{
			Code:            project_requirement_api.ListRequirementResponse_CODE_WRONG_SESSION,
			ErrMsg:          "会话不存在",
			RequirementList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.ListRequirementResponse{
			Code:            project_requirement_api.ListRequirementResponse_CODE_NO_PROJECT,
			ErrMsg:          "项目不存在",
			RequirementList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.ListRequirementResponse{
			Code:            project_requirement_api.ListRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg:          "没有权限",
			RequirementList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	if req.FilterByCateId && req.CateId != "" {
		exist, err := requirement_dao.CateInfoDao.Exist(ctx, req.ProjectId, req.CateId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_requirement_api.ListRequirementResponse{
				Code:            project_requirement_api.ListRequirementResponse_CODE_NO_CATE,
				ErrMsg:          "需求分类不存在",
				RequirementList: emptyList,
			}, nil
		}
	}
	listParam := &requirement_dao.LinkRequirementParam{
		ProjectId:            req.ProjectId,
		FilterByCateId:       req.FilterByCateId,
		CateId:               req.CateId,
		FilterByKeyword:      req.FilterByKeyword,
		Keyword:              req.Keyword,
		FilterByHasLinkIssue: req.FilterByHasLinkIssue,
		HasLinkIssue:         req.HasLinkIssue,
		FilterByClosed:       req.FilterByClosed,
		Closed:               req.Closed,
		FilterByTagIdList:    req.FilterByTagIdList,
		TagIdList:            req.TagIdList,
	}

	count, err := requirement_dao.RequirementInfoDao.Count(ctx, listParam)
	if err != nil {
		return nil, err
	}
	reqItemList, err := requirement_dao.RequirementInfoDao.List(ctx, listParam, int64(req.Offset), int64(req.Limit), req.SortType)
	if err != nil {
		return nil, err
	}
	//补全用户信息
	memberUserIdList := []string{}
	for _, reqItem := range reqItemList {
		memberUserIdList = append(memberUserIdList, reqItem.CreateUserId)
		memberUserIdList = append(memberUserIdList, reqItem.UpdateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//获取标签
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_REQ)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	//生成结果
	infoList := []*project_requirement_api.RequirementInfo{}
	for _, reqItem := range reqItemList {
		info := reqItem.ToRequirementInfo()
		createMember, ok := memberInfoMap[reqItem.CreateUserId]
		if ok {
			info.CreateDisplayName = createMember.DisplayName
			info.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[reqItem.UpdateUserId]
		if ok {
			info.UpdateDisplayName = updateMember.DisplayName
			info.UpdateLogoUri = updateMember.LogoUri
		}
		tagInfoList := []*project_requirement_api.RequirementTag{}
		for _, tagId := range reqItem.BaseInfo.TagIdList {
			tagItem, ok := tagItemMap[tagId]
			if ok {
				tagInfoList = append(tagInfoList, &project_requirement_api.RequirementTag{
					TagId:   tagId,
					TagName: tagItem.TagName,
					BgColor: tagItem.BgColor,
				})
			}
		}
		info.TagInfoList = tagInfoList
		infoList = append(infoList, info)
	}
	return &project_requirement_api.ListRequirementResponse{
		Code:            project_requirement_api.ListRequirementResponse_CODE_OK,
		TotalCount:      count,
		RequirementList: infoList,
	}, nil
}

func (apiImpl *ProjectRequirementApiImpl) ListRequirementById(ctx context.Context, req *project_requirement_api.ListRequirementByIdRequest) (*project_requirement_api.ListRequirementByIdResponse, error) {
	emptyList := []*project_requirement_api.RequirementInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.ListRequirementByIdResponse{
			Code:            project_requirement_api.ListRequirementByIdResponse_CODE_WRONG_SESSION,
			ErrMsg:          "会话不存在",
			RequirementList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.ListRequirementByIdResponse{
			Code:            project_requirement_api.ListRequirementByIdResponse_CODE_NO_PROJECT,
			ErrMsg:          "项目不存在",
			RequirementList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.ListRequirementByIdResponse{
			Code:            project_requirement_api.ListRequirementByIdResponse_CODE_NO_PERMISSION,
			ErrMsg:          "没有权限",
			RequirementList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	reqItemList, err := requirement_dao.RequirementInfoDao.ListById(ctx, req.ProjectId, req.RequirementIdList)
	if err != nil {
		return nil, err
	}
	//补全用户信息
	memberUserIdList := []string{}
	for _, reqItem := range reqItemList {
		memberUserIdList = append(memberUserIdList, reqItem.CreateUserId)
		memberUserIdList = append(memberUserIdList, reqItem.UpdateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//获取标签
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_REQ)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	//生成结果
	infoList := []*project_requirement_api.RequirementInfo{}
	for _, reqItem := range reqItemList {
		info := reqItem.ToRequirementInfo()
		createMember, ok := memberInfoMap[reqItem.CreateUserId]
		if ok {
			info.CreateDisplayName = createMember.DisplayName
			info.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[reqItem.UpdateUserId]
		if ok {
			info.UpdateDisplayName = updateMember.DisplayName
			info.UpdateLogoUri = updateMember.LogoUri
		}
		tagInfoList := []*project_requirement_api.RequirementTag{}
		for _, tagId := range reqItem.BaseInfo.TagIdList {
			tagItem, ok := tagItemMap[tagId]
			if ok {
				tagInfoList = append(tagInfoList, &project_requirement_api.RequirementTag{
					TagId:   tagId,
					TagName: tagItem.TagName,
					BgColor: tagItem.BgColor,
				})
			}
		}
		info.TagInfoList = tagInfoList
		infoList = append(infoList, info)
	}
	return &project_requirement_api.ListRequirementByIdResponse{
		Code:            project_requirement_api.ListRequirementByIdResponse_CODE_OK,
		RequirementList: infoList,
	}, nil
}

func (apiImpl *ProjectRequirementApiImpl) GetRequirement(ctx context.Context, req *project_requirement_api.GetRequirementRequest) (*project_requirement_api.GetRequirementResponse, error) {
	emptyInfo := &project_requirement_api.RequirementInfo{
		BaseInfo: &project_requirement_api.BaseRequirementInfo{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.GetRequirementResponse{
			Code:        project_requirement_api.GetRequirementResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			Requirement: emptyInfo,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.GetRequirementResponse{
			Code:        project_requirement_api.GetRequirementResponse_CODE_NO_PROJECT,
			ErrMsg:      "项目不存在",
			Requirement: emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.GetRequirementResponse{
			Code:        project_requirement_api.GetRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			Requirement: emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	reqItem, err := requirement_dao.RequirementInfoDao.Get(ctx, req.ProjectId, req.RequirementId)
	if err != nil {
		return &project_requirement_api.GetRequirementResponse{
			Code:        project_requirement_api.GetRequirementResponse_CODE_NO_REQUIRE_MENT,
			ErrMsg:      "需求不存在",
			Requirement: emptyInfo,
		}, nil
	}
	//补充用户信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{reqItem.CreateUserId, reqItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//获取标签
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_REQ)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	//生成结果
	info := reqItem.ToRequirementInfo()
	createMember, ok := memberInfoMap[reqItem.CreateUserId]
	if ok {
		info.CreateDisplayName = createMember.DisplayName
		info.CreateLogoUri = createMember.LogoUri
	}
	updateMember, ok := memberInfoMap[reqItem.UpdateUserId]
	if ok {
		info.UpdateDisplayName = updateMember.DisplayName
		info.UpdateLogoUri = updateMember.LogoUri
	}
	tagInfoList := []*project_requirement_api.RequirementTag{}
	for _, tagId := range reqItem.BaseInfo.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			tagInfoList = append(tagInfoList, &project_requirement_api.RequirementTag{
				TagId:   tagId,
				TagName: tagItem.TagName,
				BgColor: tagItem.BgColor,
			})
		}
	}
	info.TagInfoList = tagInfoList

	return &project_requirement_api.GetRequirementResponse{
		Code:        project_requirement_api.GetRequirementResponse_CODE_OK,
		Requirement: info,
	}, nil
}

func (apiImpl *ProjectRequirementApiImpl) UpdateRequirement(ctx context.Context, req *project_requirement_api.UpdateRequirementRequest) (*project_requirement_api.UpdateRequirementResponse, error) {
	if req.BaseInfo.TagIdList == nil {
		req.BaseInfo.TagIdList = []string{}
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.UpdateRequirementResponse{
			Code:   project_requirement_api.UpdateRequirementResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.UpdateRequirementResponse{
			Code:   project_requirement_api.UpdateRequirementResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.UpdateRequirementResponse{
			Code:   project_requirement_api.UpdateRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	req.BaseInfo.Title = strings.Trim(req.BaseInfo.Title, " \t\r\n")
	if req.BaseInfo.Title == "" {
		return &project_requirement_api.UpdateRequirementResponse{
			Code:   project_requirement_api.UpdateRequirementResponse_CODE_EMPTY_TITLE,
			ErrMsg: "需求标题为空",
		}, nil
	}

	reqItem, err := requirement_dao.RequirementInfoDao.Get(ctx, req.ProjectId, req.RequirementId)
	if err != nil {
		return &project_requirement_api.UpdateRequirementResponse{
			Code:   project_requirement_api.UpdateRequirementResponse_CODE_NO_REQUIRE_MENT,
			ErrMsg: "需求不存在",
		}, nil
	}

	cateItem := &requirement_dao.CateInfoDbItem{
		CateId:    "",
		ProjectId: req.ProjectId,
		CateName:  "未分类需求",
	}
	if reqItem.CateId != "" {
		cateItem, err = requirement_dao.CateInfoDao.Get(ctx, req.ProjectId, reqItem.CateId)
		if err != nil {
			return nil, err
		}
	}
	//获取标签
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_REQ)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	for _, tagId := range req.BaseInfo.TagIdList {
		_, ok = tagItemMap[tagId]
		if !ok {
			return &project_requirement_api.UpdateRequirementResponse{
				Code:   project_requirement_api.UpdateRequirementResponse_CODE_NO_TAG,
				ErrMsg: "标签不存在",
			}, nil
		}
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.RequirementInfoDao.UpdateBaseInfo(sessCtx, req.ProjectId,
			req.RequirementId, &requirement_dao.BaseRequirementInfoDbItem{
				Title:     req.BaseInfo.Title,
				Content:   req.BaseInfo.Content,
				TagIdList: req.BaseInfo.TagIdList,
			}, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_requirement_api.UpdateRequirementResponse{
			Code: project_requirement_api.UpdateRequirementResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateRequirementEvent(sessionItem, req, projectItem, cateItem, reqItem, nowTime)
	return ret.(*project_requirement_api.UpdateRequirementResponse), nil
}

func (apiImpl *ProjectRequirementApiImpl) UpdateTagIdList(ctx context.Context, req *project_requirement_api.UpdateTagIdListRequest) (*project_requirement_api.UpdateTagIdListResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.UpdateTagIdListResponse{
			Code:   project_requirement_api.UpdateTagIdListResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.UpdateTagIdListResponse{
			Code:   project_requirement_api.UpdateTagIdListResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.UpdateTagIdListResponse{
			Code:   project_requirement_api.UpdateTagIdListResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	reqItem, err := requirement_dao.RequirementInfoDao.Get(ctx, req.ProjectId, req.RequirementId)
	if err != nil {
		return &project_requirement_api.UpdateTagIdListResponse{
			Code:   project_requirement_api.UpdateTagIdListResponse_CODE_NO_REQUIRE_MENT,
			ErrMsg: "需求不存在",
		}, nil
	}

	cateItem := &requirement_dao.CateInfoDbItem{
		CateId:    "",
		ProjectId: req.ProjectId,
		CateName:  "未分类需求",
	}
	if reqItem.CateId != "" {
		cateItem, err = requirement_dao.CateInfoDao.Get(ctx, req.ProjectId, reqItem.CateId)
		if err != nil {
			return nil, err
		}
	}

	//检查标签
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_REQ)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	for _, tagId := range req.TagIdList {
		_, ok = tagItemMap[tagId]
		if !ok {
			return &project_requirement_api.UpdateTagIdListResponse{
				Code:   project_requirement_api.UpdateTagIdListResponse_CODE_NO_TAG,
				ErrMsg: "标签不存在",
			}, nil
		}
	}

	oldTagList := []*events_requirement.TagInfo{}
	newTagList := []*events_requirement.TagInfo{}

	for _, tagId := range reqItem.BaseInfo.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			oldTagList = append(oldTagList, &events_requirement.TagInfo{
				TagId:   tagId,
				TagName: tagItem.TagName,
			})
		}
	}
	for _, tagId := range req.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			newTagList = append(newTagList, &events_requirement.TagInfo{
				TagId:   tagId,
				TagName: tagItem.TagName,
			})
		}
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.RequirementInfoDao.UpdateTagIdList(sessCtx, req.ProjectId, req.RequirementId, req.TagIdList, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_requirement_api.UpdateTagIdListResponse{
			Code: project_requirement_api.UpdateTagIdListResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateTagEvent(sessionItem, projectItem, cateItem, reqItem, nowTime, oldTagList, newTagList)
	return ret.(*project_requirement_api.UpdateTagIdListResponse), nil
}

func (apiImpl *ProjectRequirementApiImpl) SetRequirementCate(ctx context.Context, req *project_requirement_api.SetRequirementCateRequest) (*project_requirement_api.SetRequirementCateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.SetRequirementCateResponse{
			Code:   project_requirement_api.SetRequirementCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.SetRequirementCateResponse{
			Code:   project_requirement_api.SetRequirementCateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.SetRequirementCateResponse{
			Code:   project_requirement_api.SetRequirementCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	reqItem, err := requirement_dao.RequirementInfoDao.Get(ctx, req.ProjectId, req.RequirementId)
	if err != nil {
		return &project_requirement_api.SetRequirementCateResponse{
			Code:   project_requirement_api.SetRequirementCateResponse_CODE_NO_REQUIRE_MENT,
			ErrMsg: "需求不存在",
		}, nil
	}

	if reqItem.CateId == req.CateId {
		return &project_requirement_api.SetRequirementCateResponse{
			Code: project_requirement_api.SetRequirementCateResponse_CODE_OK,
		}, nil
	}

	if req.CateId != "" {
		_, err = requirement_dao.CateInfoDao.Get(ctx, req.ProjectId, req.CateId)
		if err != nil {
			return &project_requirement_api.SetRequirementCateResponse{
				Code:   project_requirement_api.SetRequirementCateResponse_CODE_NO_CATE,
				ErrMsg: "需求分类不存在",
			}, nil
		}
	}

	oldCateItem := &requirement_dao.CateInfoDbItem{
		CateId:    "",
		ProjectId: req.ProjectId,
		CateName:  "未分类需求",
	}
	if reqItem.CateId != "" {
		oldCateItem, err = requirement_dao.CateInfoDao.Get(ctx, req.ProjectId, reqItem.CateId)
		if err != nil {
			return nil, err
		}
	}
	newCateItem := &requirement_dao.CateInfoDbItem{
		CateId:    "",
		ProjectId: req.ProjectId,
		CateName:  "未分类需求",
	}
	if req.CateId != "" {
		newCateItem, err = requirement_dao.CateInfoDao.Get(ctx, req.ProjectId, req.CateId)
		if err != nil {
			return nil, err
		}
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.RequirementInfoDao.UpdateCateId(sessCtx, req.ProjectId, req.RequirementId, req.CateId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		//更新老分类需求数量
		if reqItem.CateId != "" {
			count, err := requirement_dao.RequirementInfoDao.Count(sessCtx, &requirement_dao.LinkRequirementParam{
				ProjectId:            req.ProjectId,
				FilterByCateId:       true,
				CateId:               reqItem.CateId,
				FilterByKeyword:      false,
				Keyword:              "",
				FilterByHasLinkIssue: false,
				HasLinkIssue:         false,
			})
			if err != nil {
				return nil, err
			}
			requirement_dao.CateInfoDao.UpdateRequirementCount(sessCtx, req.ProjectId, reqItem.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		//更新新分类需求数量
		if req.CateId != "" {
			count, err := requirement_dao.RequirementInfoDao.Count(sessCtx, &requirement_dao.LinkRequirementParam{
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
			requirement_dao.CateInfoDao.UpdateRequirementCount(sessCtx, req.ProjectId, req.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		return &project_requirement_api.SetRequirementCateResponse{
			Code: project_requirement_api.SetRequirementCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addSetRequirementCateEvent(sessionItem, req, projectItem, oldCateItem, newCateItem, reqItem, nowTime)
	return ret.(*project_requirement_api.SetRequirementCateResponse), nil
}

func (apiImpl *ProjectRequirementApiImpl) RemoveRequirement(ctx context.Context, req *project_requirement_api.RemoveRequirementRequest) (*project_requirement_api.RemoveRequirementResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.RemoveRequirementResponse{
			Code:   project_requirement_api.RemoveRequirementResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.RemoveRequirementResponse{
			Code:   project_requirement_api.RemoveRequirementResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.RemoveRequirementResponse{
			Code:   project_requirement_api.RemoveRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	reqItem, err := requirement_dao.RequirementInfoDao.Get(ctx, req.ProjectId, req.RequirementId)
	if err != nil {
		return &project_requirement_api.RemoveRequirementResponse{
			Code:   project_requirement_api.RemoveRequirementResponse_CODE_NO_REQUIRE_MENT,
			ErrMsg: "需求不存在",
		}, nil
	}
	if !(sessionItem.UserId == reqItem.CreateUserId || projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_requirement_api.RemoveRequirementResponse{
			Code:   project_requirement_api.RemoveRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	cateItem := &requirement_dao.CateInfoDbItem{
		CateId:    "",
		ProjectId: req.ProjectId,
		CateName:  "未分类需求",
	}
	if reqItem.CateId != "" {
		cateItem, err = requirement_dao.CateInfoDao.Get(ctx, req.ProjectId, reqItem.CateId)
		if err != nil {
			return nil, err
		}
	}

	count, err := requirement_dao.LinkIssueInfoDao.Count(ctx, req.ProjectId, req.RequirementId)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return &project_requirement_api.RemoveRequirementResponse{
			Code:   project_requirement_api.RemoveRequirementResponse_CODE_HAS_ISSUE_LINK,
			ErrMsg: "存在工单关联",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.RequirementInfoDao.Remove(sessCtx, req.ProjectId, reqItem.CateId, req.RequirementId)
		if err != nil {
			return nil, err
		}
		//更新需求分类信息里面的需求数量
		if reqItem.CateId != "" {
			count, err := requirement_dao.RequirementInfoDao.Count(sessCtx, &requirement_dao.LinkRequirementParam{
				ProjectId:            req.ProjectId,
				FilterByCateId:       true,
				CateId:               reqItem.CateId,
				FilterByKeyword:      false,
				Keyword:              "",
				FilterByHasLinkIssue: false,
				HasLinkIssue:         false,
			})
			if err != nil {
				return nil, err
			}
			requirement_dao.CateInfoDao.UpdateRequirementCount(sessCtx, req.ProjectId, reqItem.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		err = requirement_dao.KanoInfoDao.Remove(sessCtx, req.RequirementId)
		if err != nil {
			return nil, err
		}
		err = requirement_dao.FourQInfoDao.Remove(sessCtx, req.RequirementId)
		if err != nil {
			return nil, err
		}
		return &project_requirement_api.RemoveRequirementResponse{
			Code: project_requirement_api.RemoveRequirementResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录时事件
	apiImpl.addRemoveRequirementEvent(sessionItem, projectItem, cateItem, reqItem, nowTime)
	return ret.(*project_requirement_api.RemoveRequirementResponse), nil
}

func (apiImpl *ProjectRequirementApiImpl) CloseRequirement(ctx context.Context, req *project_requirement_api.CloseRequirementRequest) (*project_requirement_api.CloseRequirementResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.CloseRequirementResponse{
			Code:   project_requirement_api.CloseRequirementResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.CloseRequirementResponse{
			Code:   project_requirement_api.CloseRequirementResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.CloseRequirementResponse{
			Code:   project_requirement_api.CloseRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查需求是否存在
	reqItem, err := requirement_dao.RequirementInfoDao.Get(ctx, req.ProjectId, req.RequirementId)
	if err != nil {
		return &project_requirement_api.CloseRequirementResponse{
			Code:   project_requirement_api.CloseRequirementResponse_CODE_NO_REQUIRE_MENT,
			ErrMsg: "需求不存在",
		}, nil
	}
	if reqItem.Closed {
		return &project_requirement_api.CloseRequirementResponse{
			Code: project_requirement_api.CloseRequirementResponse_CODE_OK,
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_requirement_api.CloseRequirementResponse{
			Code:   project_requirement_api.CloseRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.RequirementInfoDao.UpdateClosed(sessCtx, req.ProjectId, req.RequirementId, true, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_requirement_api.CloseRequirementResponse{
			Code: project_requirement_api.CloseRequirementResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCloseRequirementEvent(sessionItem, projectItem, reqItem, nowTime)
	return ret.(*project_requirement_api.CloseRequirementResponse), nil
}

func (apiImpl *ProjectRequirementApiImpl) OpenRequirement(ctx context.Context, req *project_requirement_api.OpenRequirementRequest) (*project_requirement_api.OpenRequirementResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_requirement_api.OpenRequirementResponse{
			Code:   project_requirement_api.OpenRequirementResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_requirement_api.OpenRequirementResponse{
			Code:   project_requirement_api.OpenRequirementResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_requirement_api.OpenRequirementResponse{
			Code:   project_requirement_api.OpenRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查需求是否存在
	reqItem, err := requirement_dao.RequirementInfoDao.Get(ctx, req.ProjectId, req.RequirementId)
	if err != nil {
		return &project_requirement_api.OpenRequirementResponse{
			Code:   project_requirement_api.OpenRequirementResponse_CODE_NO_REQUIRE_MENT,
			ErrMsg: "需求不存在",
		}, nil
	}
	if !reqItem.Closed {
		return &project_requirement_api.OpenRequirementResponse{
			Code: project_requirement_api.OpenRequirementResponse_CODE_OK,
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_requirement_api.OpenRequirementResponse{
			Code:   project_requirement_api.OpenRequirementResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = requirement_dao.RequirementInfoDao.UpdateClosed(sessCtx, req.ProjectId, req.RequirementId, false, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_requirement_api.OpenRequirementResponse{
			Code: project_requirement_api.OpenRequirementResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addOpenRequirementEvent(sessionItem, projectItem, reqItem, nowTime)
	return ret.(*project_requirement_api.OpenRequirementResponse), nil
}
