//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_learn_api_serv

import (
	"context"
	"math"
	"sort"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/org_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_learn_dao"
	"atomgit.com/openlinksaas/api-server/dao/user_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_learn_api"
)

func (apiImpl *SkillLearnApiImpl) GetMyLearnSummary(ctx context.Context, req *skill_learn_api.GetMyLearnSummaryRequest) (*skill_learn_api.GetMyLearnSummaryResponse, error) {
	emptyInfo := &skill_learn_api.LearnSummaryInfo{
		ItemList: []*skill_learn_api.LearnSummaryItem{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.GetMyLearnSummaryResponse{
			Code:        skill_learn_api.GetMyLearnSummaryResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			SummaryInfo: emptyInfo,
		}, nil
	}
	summaryInfo, err := apiImpl.getLearnSummaryInfo(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	return &skill_learn_api.GetMyLearnSummaryResponse{
		Code:        skill_learn_api.GetMyLearnSummaryResponse_CODE_OK,
		SummaryInfo: summaryInfo,
	}, nil
}

func (apiImpl *SkillLearnApiImpl) GetLearnSummaryInProject(ctx context.Context, req *skill_learn_api.GetLearnSummaryInProjectRequest) (*skill_learn_api.GetLearnSummaryInProjectResponse, error) {
	emptyInfo := &skill_learn_api.LearnSummaryInfo{
		ItemList: []*skill_learn_api.LearnSummaryItem{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.GetLearnSummaryInProjectResponse{
			Code:        skill_learn_api.GetLearnSummaryInProjectResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			SummaryInfo: emptyInfo,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &skill_learn_api.GetLearnSummaryInProjectResponse{
			Code:        skill_learn_api.GetLearnSummaryInProjectResponse_CODE_NO_PROJECT,
			ErrMsg:      "项目不存在",
			SummaryInfo: emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &skill_learn_api.GetLearnSummaryInProjectResponse{
			Code:        skill_learn_api.GetLearnSummaryInProjectResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			SummaryInfo: emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_learn_api.GetLearnSummaryInProjectResponse{
			Code:        skill_learn_api.GetLearnSummaryInProjectResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			SummaryInfo: emptyInfo,
		}, nil
	}
	summaryInfo, err := apiImpl.getLearnSummaryInfo(ctx, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	return &skill_learn_api.GetLearnSummaryInProjectResponse{
		Code:        skill_learn_api.GetLearnSummaryInProjectResponse_CODE_OK,
		SummaryInfo: summaryInfo,
	}, nil
}

func (apiImpl *SkillLearnApiImpl) GetLearnSummaryInOrg(ctx context.Context, req *skill_learn_api.GetLearnSummaryInOrgRequest) (*skill_learn_api.GetLearnSummaryInOrgResponse, error) {
	emptyInfo := &skill_learn_api.LearnSummaryInfo{
		ItemList: []*skill_learn_api.LearnSummaryItem{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.GetLearnSummaryInOrgResponse{
			Code:        skill_learn_api.GetLearnSummaryInOrgResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			SummaryInfo: emptyInfo,
		}, nil
	}
	orgItem, err := org_dao.OrgInfoDao.Get(ctx, req.OrgId)
	if err != nil {
		return &skill_learn_api.GetLearnSummaryInOrgResponse{
			Code:        skill_learn_api.GetLearnSummaryInOrgResponse_CODE_NO_ORG,
			ErrMsg:      "组织不存在",
			SummaryInfo: emptyInfo,
		}, nil
	}
	curMemberItem, err := org_dao.MemberDao.Get(ctx, req.OrgId, sessionItem.UserId)
	if err != nil {
		return &skill_learn_api.GetLearnSummaryInOrgResponse{
			Code:        skill_learn_api.GetLearnSummaryInOrgResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			SummaryInfo: emptyInfo,
		}, nil
	}
	targetMemberItem, err := org_dao.MemberDao.Get(ctx, req.OrgId, req.MemberUserId)
	if err != nil {
		return &skill_learn_api.GetLearnSummaryInOrgResponse{
			Code:        skill_learn_api.GetLearnSummaryInOrgResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			SummaryInfo: emptyInfo,
		}, nil
	}
	//检查部门层级关系
	if !(orgItem.OwnerUserId == sessionItem.UserId || req.MemberUserId == sessionItem.UserId || curMemberItem.ParentDepartMentId == "") {
		include, err := utils.CheckIncludeDepartMent(ctx, req.OrgId, targetMemberItem.ParentDepartMentId, curMemberItem.ParentDepartMentId)
		if err != nil {
			return nil, err
		}
		if !include {
			return &skill_learn_api.GetLearnSummaryInOrgResponse{
				Code:        skill_learn_api.GetLearnSummaryInOrgResponse_CODE_NO_PERMISSION,
				ErrMsg:      "没有权限",
				SummaryInfo: emptyInfo,
			}, nil
		}
	}
	summaryInfo, err := apiImpl.getLearnSummaryInfo(ctx, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	return &skill_learn_api.GetLearnSummaryInOrgResponse{
		Code:        skill_learn_api.GetLearnSummaryInOrgResponse_CODE_OK,
		SummaryInfo: summaryInfo,
	}, nil
}

func (apiImpl *SkillLearnApiImpl) getLearnSummaryInfo(ctx context.Context, userId string) (*skill_learn_api.LearnSummaryInfo, error) {
	summaryItem, err := skill_learn_dao.LearnSummaryDao.Get(ctx, userId)
	if err != nil {
		return nil, err
	}
	if summaryItem.Dirty {
		indexItemList, err := skill_learn_dao.UserLearnIndexDao.List(ctx, userId, 0, math.MaxInt64)
		if err != nil {
			return nil, err
		}
		countMap := map[string]uint32{}
		for _, indexItem := range indexItemList {
			oldValue := countMap[indexItem.CateId]
			countMap[indexItem.CateId] = oldValue + 1
		}
		itemList := []skill_learn_dao.LearnSummaryItemDbItem{}
		for cateId, count := range countMap {
			itemList = append(itemList, skill_learn_dao.LearnSummaryItemDbItem{
				CateId:          cateId,
				LearnPointCount: count,
			})
		}
		err = skill_learn_dao.LearnSummaryDao.UpdateItemList(ctx, userId, itemList)
		if err != nil {
			return nil, err
		}
		summaryItem, err = skill_learn_dao.LearnSummaryDao.Get(ctx, userId)
		if err != nil {
			return nil, err
		}
	}
	//列出技能列表
	cateIdList := []string{}
	for _, item := range summaryItem.ItemList {
		cateIdList = append(cateIdList, item.CateId)
	}
	cateItemList, err := skill_center_dao.CateDao.ListById(ctx, cateIdList)
	if err != nil {
		return nil, err
	}
	cateItemMap := map[string]*skill_center_dao.SkillCateInfoDbItem{}
	for _, cateItem := range cateItemList {
		cateItemMap[cateItem.CateId] = cateItem
	}
	//获取用户信息
	userItem, err := user_dao.UserInfoDao.Get(ctx, userId)
	if err != nil {
		return nil, err
	}
	//生成结果
	itemList := []*skill_learn_api.LearnSummaryItem{}
	for _, oldItem := range summaryItem.ItemList {
		newItem := &skill_learn_api.LearnSummaryItem{
			CateId:          oldItem.CateId,
			LearnPointCount: oldItem.LearnPointCount,
		}
		cateItem, ok := cateItemMap[oldItem.CateId]
		if ok {
			newItem.CateName = cateItem.CateName
			newItem.TotalPointCount = cateItem.PointCount
		}
		itemList = append(itemList, newItem)
	}
	//排序
	sort.SliceStable(itemList, func(i, j int) bool {
		iv := 0.0
		jv := 0.0
		if itemList[i].TotalPointCount > 0 {
			iv = float64(itemList[i].LearnPointCount) / float64(itemList[i].TotalPointCount)
		}
		if itemList[j].TotalPointCount > 0 {
			jv = float64(itemList[j].LearnPointCount) / float64(itemList[j].TotalPointCount)
		}
		return jv < iv //倒序
	})
	return &skill_learn_api.LearnSummaryInfo{
		UserId:          userId,
		UserDisplayName: userItem.BasicInfo.DisplayName,
		UserLogoUri:     userItem.BasicInfo.LogoUri,
		ItemList:        itemList,
	}, nil
}
