package project_idea_api_serv

import (
	"context"
	"strings"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/idea_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/api-server/dao/user_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/notices/notices_idea"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_idea_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *ProjectIdeaApiImpl) adjustKeyword(keywordList []string) []string {
	retList := []string{}
	tmpMap := map[string]bool{}
	for _, keyword := range keywordList {
		keyword = strings.ToLower(keyword)
		if tmpMap[keyword] {
			continue
		}
		retList = append(retList, keyword)
		tmpMap[keyword] = true
	}
	return retList
}

func (apiImpl *ProjectIdeaApiImpl) CreateIdea(ctx context.Context, req *project_idea_api.CreateIdeaRequest) (*project_idea_api.CreateIdeaResponse, error) {
	req.BasicInfo.KeywordList = apiImpl.adjustKeyword(req.BasicInfo.KeywordList)
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.CreateIdeaResponse{
			Code:   project_idea_api.CreateIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.CreateIdeaResponse{
			Code:   project_idea_api.CreateIdeaResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.CreateIdeaResponse{
			Code:   project_idea_api.CreateIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.CreateIdeaResponse{
			Code:   project_idea_api.CreateIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查标签是否存在
	tagMap, err := apiImpl.getTagInfoMap(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	tagInfoList := []*project_idea_api.IdeaTag{}
	for _, tagId := range req.BasicInfo.TagIdList {
		tagInfo, ok := tagMap[tagId]
		if !ok {
			return &project_idea_api.CreateIdeaResponse{
				Code:   project_idea_api.CreateIdeaResponse_CODE_NO_TAG,
				ErrMsg: "部分标签不存在",
			}, nil
		}
		tagInfoList = append(tagInfoList, tagInfo)
	}

	//计算keyword变化
	existKeywordList, err := idea_dao.IdeaDao.ListExistKeyword(ctx, req.ProjectId, req.BasicInfo.KeywordList)
	if err != nil {
		return nil, err
	}
	newKeywordList := []string{}
	for _, keyword := range req.BasicInfo.KeywordList {
		exist := false
		for _, cmpKeyword := range existKeywordList {
			if keyword == cmpKeyword {
				exist = true
				break
			}
		}
		if !exist {
			newKeywordList = append(newKeywordList, keyword)
		}
	}

	ideaId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaDao.Insert(sessCtx, &idea_dao.IdeaDbItem{
			IdeaId:    ideaId,
			ProjectId: req.ProjectId,
			BasicInfo: idea_dao.BasicIdeaDbItem{
				Title:       req.BasicInfo.Title,
				Content:     req.BasicInfo.Content,
				TagIdList:   req.BasicInfo.TagIdList,
				KeywordList: req.BasicInfo.KeywordList,
			},
			AgreeValue:    0,
			AgreeCount:    0,
			DisagreeCount: 0,
			Locked:        false,
			CreateUserId:  sessionItem.UserId,
			UpdateUserId:  sessionItem.UserId,
			CreateTime:    nowTime,
			UpdateTime:    nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_idea_api.CreateIdeaResponse{
			Code:   project_idea_api.CreateIdeaResponse_CODE_OK,
			IdeaId: ideaId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	go apiImpl.addCreateIdeaEvent(sessionItem, req, projectItem, tagInfoList, ideaId, nowTime)
	if len(newKeywordList) != 0 {
		//发送keyword变化的通知
		go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_idea.KeywordChangeNotice{
			ProjectId:         req.ProjectId,
			AddKeywordList:    newKeywordList,
			RemoveKeywordList: []string{},
		})
	}
	return ret.(*project_idea_api.CreateIdeaResponse), nil
}

func (apiImpl *ProjectIdeaApiImpl) UpdateIdeaContent(ctx context.Context, req *project_idea_api.UpdateIdeaContentRequest) (*project_idea_api.UpdateIdeaContentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.UpdateIdeaContentResponse{
			Code:   project_idea_api.UpdateIdeaContentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.UpdateIdeaContentResponse{
			Code:   project_idea_api.UpdateIdeaContentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.UpdateIdeaContentResponse{
			Code:   project_idea_api.UpdateIdeaContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.UpdateIdeaContentResponse{
			Code:   project_idea_api.UpdateIdeaContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查idea是否存在
	ideaItem, err := idea_dao.IdeaDao.Get(ctx, req.ProjectId, req.IdeaId)
	if err != nil {
		return &project_idea_api.UpdateIdeaContentResponse{
			Code:   project_idea_api.UpdateIdeaContentResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
		}, nil
	}
	//检查idea是否是锁定状态
	if ideaItem.Locked {
		return &project_idea_api.UpdateIdeaContentResponse{
			Code:   project_idea_api.UpdateIdeaContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "知识点处于锁定状态",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaDao.UpdateContent(sessCtx, req.ProjectId, req.IdeaId, req.Title, req.Content, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.UpdateIdeaContentResponse{
			Code: project_idea_api.UpdateIdeaContentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	go apiImpl.addUpateIdeaContentEvent(sessionItem, req, projectItem, ideaItem, nowTime)
	return ret.(*project_idea_api.UpdateIdeaContentResponse), nil
}

func (apiImpl *ProjectIdeaApiImpl) UpdateIdeaTag(ctx context.Context, req *project_idea_api.UpdateIdeaTagRequest) (*project_idea_api.UpdateIdeaTagResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.UpdateIdeaTagResponse{
			Code:   project_idea_api.UpdateIdeaTagResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.UpdateIdeaTagResponse{
			Code:   project_idea_api.UpdateIdeaTagResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.UpdateIdeaTagResponse{
			Code:   project_idea_api.UpdateIdeaTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.UpdateIdeaTagResponse{
			Code:   project_idea_api.UpdateIdeaTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查idea是否存在
	ideaItem, err := idea_dao.IdeaDao.Get(ctx, req.ProjectId, req.IdeaId)
	if err != nil {
		return &project_idea_api.UpdateIdeaTagResponse{
			Code:   project_idea_api.UpdateIdeaTagResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
		}, nil
	}
	//检查idea是否是锁定状态
	if ideaItem.Locked {
		return &project_idea_api.UpdateIdeaTagResponse{
			Code:   project_idea_api.UpdateIdeaTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "知识点处于锁定状态",
		}, nil
	}
	//检查标签是否存在
	tagMap, err := apiImpl.getTagInfoMap(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	oldTagInfoList := []*project_idea_api.IdeaTag{}
	for _, tagId := range ideaItem.BasicInfo.TagIdList {
		tagInfo, ok := tagMap[tagId]
		if ok {
			oldTagInfoList = append(oldTagInfoList, tagInfo)
		}

	}
	newTagInfoList := []*project_idea_api.IdeaTag{}
	for _, tagId := range req.TagIdList {
		tagInfo, ok := tagMap[tagId]
		if !ok {
			return &project_idea_api.UpdateIdeaTagResponse{
				Code:   project_idea_api.UpdateIdeaTagResponse_CODE_NO_TAG,
				ErrMsg: "部分标签不存在",
			}, nil
		}
		newTagInfoList = append(newTagInfoList, tagInfo)
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaDao.UpdateTagIdList(sessCtx, req.ProjectId, req.IdeaId, req.TagIdList, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.UpdateIdeaTagResponse{
			Code: project_idea_api.UpdateIdeaTagResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	go apiImpl.addUpdateIdeaTagEvent(sessionItem, projectItem, oldTagInfoList, newTagInfoList, ideaItem, nowTime)
	return ret.(*project_idea_api.UpdateIdeaTagResponse), nil

}

func (apiImpl *ProjectIdeaApiImpl) UpdateIdeaKeyword(ctx context.Context, req *project_idea_api.UpdateIdeaKeywordRequest) (*project_idea_api.UpdateIdeaKeywordResponse, error) {
	req.KeywordList = apiImpl.adjustKeyword(req.KeywordList)

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.UpdateIdeaKeywordResponse{
			Code:   project_idea_api.UpdateIdeaKeywordResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.UpdateIdeaKeywordResponse{
			Code:   project_idea_api.UpdateIdeaKeywordResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.UpdateIdeaKeywordResponse{
			Code:   project_idea_api.UpdateIdeaKeywordResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.UpdateIdeaKeywordResponse{
			Code:   project_idea_api.UpdateIdeaKeywordResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查idea是否存在
	ideaItem, err := idea_dao.IdeaDao.Get(ctx, req.ProjectId, req.IdeaId)
	if err != nil {
		return &project_idea_api.UpdateIdeaKeywordResponse{
			Code:   project_idea_api.UpdateIdeaKeywordResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
		}, nil
	}
	//检查idea是否是锁定状态
	if ideaItem.Locked {
		return &project_idea_api.UpdateIdeaKeywordResponse{
			Code:   project_idea_api.UpdateIdeaKeywordResponse_CODE_NO_PERMISSION,
			ErrMsg: "知识点处于锁定状态",
		}, nil
	}
	//计算新增keyword
	existKeywordList, err := idea_dao.IdeaDao.ListExistKeyword(ctx, req.ProjectId, req.KeywordList)
	if err != nil {
		return nil, err
	}
	newKeywordList := []string{}
	for _, keyword := range req.KeywordList {
		exist := false
		for _, cmpKeyword := range existKeywordList {
			if keyword == cmpKeyword {
				exist = true
				break
			}
		}
		if !exist {
			newKeywordList = append(newKeywordList, keyword)
		}
	}

	nowTime := time.Now().UnixNano() / 1e6
	removeKeywordList := []string{}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaDao.UpdateKeywordList(sessCtx, req.ProjectId, req.IdeaId, req.KeywordList, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		//计算移除的keyword
		existKeywordList, err = idea_dao.IdeaDao.ListExistKeyword(sessCtx, req.ProjectId, ideaItem.BasicInfo.KeywordList)
		if err != nil {
			return nil, err
		}
		for _, keyword := range ideaItem.BasicInfo.KeywordList {
			exist := false
			for _, cmpKeyword := range existKeywordList {
				if keyword == cmpKeyword {
					exist = true
					break
				}
			}
			if !exist {
				removeKeywordList = append(removeKeywordList, keyword)
			}
		}
		return &project_idea_api.UpdateIdeaKeywordResponse{
			Code: project_idea_api.UpdateIdeaKeywordResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	go apiImpl.addUpdateIdeaKeywordEvent(sessionItem, req, projectItem, ideaItem, nowTime)
	if len(newKeywordList) != 0 || len(removeKeywordList) != 0 {
		//发送keyword变化的通知
		go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_idea.KeywordChangeNotice{
			ProjectId:         req.ProjectId,
			AddKeywordList:    newKeywordList,
			RemoveKeywordList: removeKeywordList,
		})
	}
	return ret.(*project_idea_api.UpdateIdeaKeywordResponse), nil
}

func (apiImpl *ProjectIdeaApiImpl) GetIdea(ctx context.Context, req *project_idea_api.GetIdeaRequest) (*project_idea_api.GetIdeaResponse, error) {
	emptyIdea := &project_idea_api.Idea{
		BasicInfo: &project_idea_api.BasicIdea{
			TagIdList:   []string{},
			KeywordList: []string{},
		},
		TagInfoList: []*project_idea_api.IdeaTag{},
		UserPerm:    &project_idea_api.UserPerm{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.GetIdeaResponse{
			Code:   project_idea_api.GetIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Idea:   emptyIdea,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.GetIdeaResponse{
			Code:   project_idea_api.GetIdeaResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Idea:   emptyIdea,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.GetIdeaResponse{
			Code:   project_idea_api.GetIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Idea:   emptyIdea,
		}, nil
	} else if err != nil {
		return nil, err
	}

	ideaItem, err := idea_dao.IdeaDao.Get(ctx, req.ProjectId, req.IdeaId)
	if err != nil {
		return &project_idea_api.GetIdeaResponse{
			Code:   project_idea_api.GetIdeaResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
			Idea:   emptyIdea,
		}, nil
	}
	//补充用户信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{ideaItem.CreateUserId, ideaItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//补充tag信息
	tagMap, err := apiImpl.getTagInfoMap(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	//获取我的点赞信息
	hasMyAppraise := false
	myAppraiseType := project_idea_api.APPRAISE_TYPE_APPRAISE_AGREE
	appraiseItem, err := idea_dao.AppraiseDao.Get(ctx, req.IdeaId, sessionItem.UserId)
	if err == nil {
		hasMyAppraise = true
		myAppraiseType = project_idea_api.APPRAISE_TYPE(appraiseItem.AppraiseType)
	}
	//生成结果
	ideaInfo := ideaItem.ToIdea()
	ideaInfo.TagInfoList = []*project_idea_api.IdeaTag{}
	for _, tagId := range ideaItem.BasicInfo.TagIdList {
		tagInfo, ok := tagMap[tagId]
		if ok {
			ideaInfo.TagInfoList = append(ideaInfo.TagInfoList, tagInfo)
		}
	}
	ideaInfo.HasMyAppraise = hasMyAppraise
	ideaInfo.MyAppraiseType = myAppraiseType
	ideaInfo.UserPerm = apiImpl.calcUserPerm(projectItem, roleItem, sessionItem.UserId, ideaItem)
	createUser, ok := userItemMap[ideaItem.CreateUserId]
	if ok {
		ideaInfo.CreateDisplayName = createUser.BasicInfo.DisplayName
		ideaInfo.CreateLogoUri = createUser.BasicInfo.LogoUri
	}
	updateUser, ok := userItemMap[ideaItem.UpdateUserId]
	if ok {
		ideaInfo.UpdateDisplayName = updateUser.BasicInfo.DisplayName
		ideaInfo.UpdateLogoUri = updateUser.BasicInfo.LogoUri
	}
	return &project_idea_api.GetIdeaResponse{
		Code: project_idea_api.GetIdeaResponse_CODE_OK,
		Idea: ideaInfo,
	}, nil
}

func (apiImpl *ProjectIdeaApiImpl) calcUserPerm(projectItem *project_dao.ProjectInfoDbItem, roleItem *project_dao.RoleInfoDbItem, memberUserId string, ideaItem *idea_dao.IdeaDbItem) *project_idea_api.UserPerm {
	retPerm := &project_idea_api.UserPerm{}
	if projectItem.Closed {
		return retPerm
	}
	if ideaItem.Locked {
		if projectItem.OwnerUserId == memberUserId || roleItem.BasicInfo.Admin {
			retPerm.CanChangeLock = true
		}
		return retPerm
	}
	if projectItem.OwnerUserId == memberUserId || roleItem.BasicInfo.Admin {
		retPerm.CanChangeLock = true
	}
	if projectItem.OwnerUserId == memberUserId || roleItem.BasicInfo.Admin || ideaItem.CreateUserId == memberUserId {
		retPerm.CanRemove = true
	}
	retPerm.CanUpdate = true
	retPerm.CanAppraise = true
	return retPerm
}

func (apiImpl *ProjectIdeaApiImpl) getTagInfoMap(ctx context.Context, projectId string) (map[string]*project_idea_api.IdeaTag, error) {
	tagItemList, err := project_dao.TagInfoDao.List(ctx, projectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_IDEA)
	if err != nil {
		return nil, err
	}
	retMap := map[string]*project_idea_api.IdeaTag{}
	for _, tagItem := range tagItemList {
		retMap[tagItem.TagId] = &project_idea_api.IdeaTag{
			TagId:   tagItem.TagId,
			TagName: tagItem.TagName,
			BgColor: tagItem.BgColor,
		}

	}
	return retMap, nil
}

func (apiImpl *ProjectIdeaApiImpl) ListIdea(ctx context.Context, req *project_idea_api.ListIdeaRequest) (*project_idea_api.ListIdeaResponse, error) {
	emptyList := []*project_idea_api.Idea{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.ListIdeaResponse{
			Code:     project_idea_api.ListIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			IdeaList: emptyList,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.ListIdeaResponse{
			Code:     project_idea_api.ListIdeaResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			IdeaList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.ListIdeaResponse{
			Code:     project_idea_api.ListIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			IdeaList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := idea_dao.IdeaDao.Count(ctx, req.ProjectId, req.ListParam)
	if err != nil {
		return nil, err
	}
	ideaItemList, err := idea_dao.IdeaDao.List(ctx, req.ProjectId, req.ListParam, req.SortType, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充用户信息
	userIdList := []string{}
	for _, ideaItem := range ideaItemList {
		userIdList = append(userIdList, ideaItem.CreateUserId)
		userIdList = append(userIdList, ideaItem.UpdateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//补充tag信息
	tagMap, err := apiImpl.getTagInfoMap(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	//获取我的点赞信息
	ideaIdList := []string{}
	for _, ideaItem := range ideaItemList {
		ideaIdList = append(ideaIdList, ideaItem.IdeaId)
	}
	appraiseItemList, err := idea_dao.AppraiseDao.ListByMember(ctx, ideaIdList, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	appraiseMap := map[string]project_idea_api.APPRAISE_TYPE{}
	for _, appraiseItem := range appraiseItemList {
		appraiseMap[appraiseItem.IdeaId] = project_idea_api.APPRAISE_TYPE(appraiseItem.AppraiseType)
	}
	//生成结果
	ideaInfoList := []*project_idea_api.Idea{}
	for _, ideaItem := range ideaItemList {
		ideaInfo := ideaItem.ToIdea()
		ideaInfo.TagInfoList = []*project_idea_api.IdeaTag{}
		for _, tagId := range ideaItem.BasicInfo.TagIdList {
			tag, ok := tagMap[tagId]
			if ok {
				ideaInfo.TagInfoList = append(ideaInfo.TagInfoList, tag)
			}
		}
		myAppraiseType, ok := appraiseMap[ideaItem.IdeaId]
		ideaInfo.HasMyAppraise = ok
		ideaInfo.MyAppraiseType = myAppraiseType
		ideaInfo.UserPerm = apiImpl.calcUserPerm(projectItem, roleItem, sessionItem.UserId, ideaItem)
		createUser, ok := userItemMap[ideaItem.CreateUserId]
		if ok {
			ideaInfo.CreateDisplayName = createUser.BasicInfo.DisplayName
			ideaInfo.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[ideaItem.UpdateUserId]
		if ok {
			ideaInfo.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			ideaInfo.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		ideaInfoList = append(ideaInfoList, ideaInfo)
	}
	return &project_idea_api.ListIdeaResponse{
		Code:       project_idea_api.ListIdeaResponse_CODE_OK,
		TotalCount: count,
		IdeaList:   ideaInfoList,
	}, nil
}

func (apiImpl *ProjectIdeaApiImpl) LockIdea(ctx context.Context, req *project_idea_api.LockIdeaRequest) (*project_idea_api.LockIdeaResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.LockIdeaResponse{
			Code:   project_idea_api.LockIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.LockIdeaResponse{
			Code:   project_idea_api.LockIdeaResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.LockIdeaResponse{
			Code:   project_idea_api.LockIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.LockIdeaResponse{
			Code:   project_idea_api.LockIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查idea是否存在
	ideaItem, err := idea_dao.IdeaDao.Get(ctx, req.ProjectId, req.IdeaId)
	if err != nil {
		return &project_idea_api.LockIdeaResponse{
			Code:   project_idea_api.LockIdeaResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
		}, nil
	}
	//检查idea是否是锁定状态
	if ideaItem.Locked {
		return &project_idea_api.LockIdeaResponse{
			Code: project_idea_api.LockIdeaResponse_CODE_OK,
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_idea_api.LockIdeaResponse{
			Code:   project_idea_api.LockIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaDao.UpdateLock(sessCtx, req.ProjectId, req.IdeaId, true, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.LockIdeaResponse{
			Code: project_idea_api.LockIdeaResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录行为
	go apiImpl.addLockIdeaEvent(sessionItem, projectItem, ideaItem, nowTime)
	return ret.(*project_idea_api.LockIdeaResponse), nil
}

func (apiImpl *ProjectIdeaApiImpl) UnlockIdea(ctx context.Context, req *project_idea_api.UnlockIdeaRequest) (*project_idea_api.UnlockIdeaResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.UnlockIdeaResponse{
			Code:   project_idea_api.UnlockIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.UnlockIdeaResponse{
			Code:   project_idea_api.UnlockIdeaResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.UnlockIdeaResponse{
			Code:   project_idea_api.UnlockIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.UnlockIdeaResponse{
			Code:   project_idea_api.UnlockIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查idea是否存在
	ideaItem, err := idea_dao.IdeaDao.Get(ctx, req.ProjectId, req.IdeaId)
	if err != nil {
		return &project_idea_api.UnlockIdeaResponse{
			Code:   project_idea_api.UnlockIdeaResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
		}, nil
	}
	//检查idea是否是锁定状态
	if !ideaItem.Locked {
		return &project_idea_api.UnlockIdeaResponse{
			Code: project_idea_api.UnlockIdeaResponse_CODE_OK,
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_idea_api.UnlockIdeaResponse{
			Code:   project_idea_api.UnlockIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaDao.UpdateLock(sessCtx, req.ProjectId, req.IdeaId, false, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.UnlockIdeaResponse{
			Code: project_idea_api.UnlockIdeaResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录行为
	go apiImpl.addUnlockIdeaEvent(sessionItem, projectItem, ideaItem, nowTime)
	return ret.(*project_idea_api.UnlockIdeaResponse), nil
}

func (apiImpl *ProjectIdeaApiImpl) RemoveIdea(ctx context.Context, req *project_idea_api.RemoveIdeaRequest) (*project_idea_api.RemoveIdeaResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.RemoveIdeaResponse{
			Code:   project_idea_api.RemoveIdeaResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.RemoveIdeaResponse{
			Code:   project_idea_api.RemoveIdeaResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.RemoveIdeaResponse{
			Code:   project_idea_api.RemoveIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.RemoveIdeaResponse{
			Code:   project_idea_api.RemoveIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查idea是否存在
	ideaItem, err := idea_dao.IdeaDao.Get(ctx, req.ProjectId, req.IdeaId)
	if err != nil {
		return &project_idea_api.RemoveIdeaResponse{
			Code:   project_idea_api.RemoveIdeaResponse_CODE_NO_IDEA,
			ErrMsg: "知识点不存在",
		}, nil
	}
	//检查idea是否是锁定状态
	if ideaItem.Locked {
		return &project_idea_api.RemoveIdeaResponse{
			Code:   project_idea_api.RemoveIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "知识点处于锁定状态",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || ideaItem.CreateUserId == sessionItem.UserId) {
		return &project_idea_api.RemoveIdeaResponse{
			Code:   project_idea_api.RemoveIdeaResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	removeKeywordList := []string{}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaDao.Remove(sessCtx, req.ProjectId, req.IdeaId)
		if err != nil {
			return nil, err
		}
		//移除评价
		err = idea_dao.AppraiseDao.RemoveByIdea(sessCtx, req.IdeaId)
		if err != nil {
			return nil, err
		}
		//计算移除的keyword
		existKeywordList, err := idea_dao.IdeaDao.ListExistKeyword(sessCtx, req.ProjectId, ideaItem.BasicInfo.KeywordList)
		if err != nil {
			return nil, err
		}
		for _, keyword := range ideaItem.BasicInfo.KeywordList {
			exist := false
			for _, cmpKeyword := range existKeywordList {
				if keyword == cmpKeyword {
					exist = true
					break
				}
			}
			if !exist {
				removeKeywordList = append(removeKeywordList, keyword)
			}
		}
		return &project_idea_api.RemoveIdeaResponse{
			Code: project_idea_api.RemoveIdeaResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	go apiImpl.addRemoveIdeaEvent(sessionItem, projectItem, ideaItem, time.Now().UnixNano()/1e6)
	if len(removeKeywordList) != 0 {
		//发送keyword变化通知
		go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_idea.KeywordChangeNotice{
			ProjectId:         req.ProjectId,
			AddKeywordList:    []string{},
			RemoveKeywordList: removeKeywordList,
		})
	}
	return ret.(*project_idea_api.RemoveIdeaResponse), nil
}

func (apiImpl *ProjectIdeaApiImpl) ListAllKeyword(ctx context.Context, req *project_idea_api.ListAllKeywordRequest) (*project_idea_api.ListAllKeywordResponse, error) {
	emptyList := []string{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.ListAllKeywordResponse{
			Code:        project_idea_api.ListAllKeywordResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			KeywordList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.ListAllKeywordResponse{
			Code:        project_idea_api.ListAllKeywordResponse_CODE_NO_PROJECT,
			ErrMsg:      "项目不存在",
			KeywordList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.ListAllKeywordResponse{
			Code:        project_idea_api.ListAllKeywordResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			KeywordList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	keywordList, err := idea_dao.IdeaDao.ListAllKeyword(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	return &project_idea_api.ListAllKeywordResponse{
		Code:        project_idea_api.ListAllKeywordResponse_CODE_OK,
		KeywordList: keywordList,
	}, nil
}
