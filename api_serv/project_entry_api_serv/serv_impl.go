package project_entry_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_api"
	"jihulab.com/linksaas/proto-gen-go/project_entry_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectEntryApiImpl struct {
	project_entry_api.UnimplementedProjectEntryApiServer
}

func (apiImpl *ProjectEntryApiImpl) Create(ctx context.Context, req *project_entry_api.CreateRequest) (*project_entry_api.CreateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.CreateResponse{
			Code:   project_entry_api.CreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.CreateResponse{
			Code:   project_entry_api.CreateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.CreateResponse{
			Code:   project_entry_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查是否存在入口
	exist, err := project_entry_dao.EntryDao.Exist(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_entry_api.CreateResponse{
			Code:   project_entry_api.CreateResponse_CODE_EXIST_ENTRY,
			ErrMsg: "入口记录已存在",
		}, nil
	}
	//检查类型
	if req.EntryType == project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC {
		exist, err = project_doc_dao.DocContentDao.Exist(ctx, req.EntryId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_entry_api.CreateResponse{
				Code:   project_entry_api.CreateResponse_CODE_NO_CONTENT,
				ErrMsg: "对应内容不存在",
			}, nil
		}
	} else if req.EntryType == project_entry_api.ENTRY_TYPE_ENTRY_TYPE_SPRIT {
		exist, err := issue_dao.SpritDao.Exist(ctx, req.ProjectId, req.EntryId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_entry_api.CreateResponse{
				Code:   project_entry_api.CreateResponse_CODE_NO_CONTENT,
				ErrMsg: "对应内容不存在",
			}, nil
		}
	} else {
		return &project_entry_api.CreateResponse{
			Code:   project_entry_api.CreateResponse_CODE_NO_CONTENT,
			ErrMsg: "对应内容不存在",
		}, nil
	}

	//检查标签
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_ENTRY)
	if err != nil {
		return nil, err
	}
	tagIdMap := map[string]bool{}
	for _, tagItem := range tagItemList {
		tagIdMap[tagItem.TagId] = true
	}
	for _, tagId := range req.TagIdList {
		_, ok := tagIdMap[tagId]
		if !ok {
			return &project_entry_api.CreateResponse{
				Code:   project_entry_api.CreateResponse_CODE_NO_TAG,
				ErrMsg: "部分标签不存在",
			}, nil
		}
	}
	//检查权限成员
	if len(req.EntryPerm.ExtraUpdateUserIdList) > 0 {
		memberUserIdList, err := project_dao.MemberInfoDao.ListMemberId(ctx, req.ProjectId, true, false)
		if err != nil {
			return nil, err
		}
		memberUserIdMap := map[string]bool{}
		for _, memberUserId := range memberUserIdList {
			memberUserIdMap[memberUserId] = true
		}
		for _, userId := range req.EntryPerm.ExtraUpdateUserIdList {
			_, ok := memberUserIdMap[userId]
			if !ok {
				return &project_entry_api.CreateResponse{
					Code:   project_entry_api.CreateResponse_CODE_NO_TARGET_MEMBER,
					ErrMsg: "项目成员不存在",
				}, nil
			}
		}
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		entryItem := &project_entry_dao.EntryInfoDbItem{
			EntryId:    req.EntryId,
			ProjectId:  req.ProjectId,
			EntryType:  uint32(req.EntryType),
			EntryTitle: req.EntryTitle,
			MarkRemove: false,
			MarkSys:    false,
			TagIdList:  req.TagIdList,
			EntryPerm: project_entry_dao.EntryPermDbItem{
				UpdateForAll:          req.EntryPerm.UpdateForAll,
				ExtraUpdateUserIdList: req.EntryPerm.ExtraUpdateUserIdList,
			},
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
		}
		if req.EntryType == project_entry_api.ENTRY_TYPE_ENTRY_TYPE_SPRIT {
			extraInfo := req.ExtraInfo.(*project_entry_api.CreateRequest_ExtraSpritInfo)
			entryItem.ExtraSpritInfo = &project_entry_dao.ExtraSpritInfoDbItem{
				StartTime:         extraInfo.ExtraSpritInfo.StartTime,
				EndTime:           extraInfo.ExtraSpritInfo.EndTime,
				NonWorkDayList:    extraInfo.ExtraSpritInfo.NonWorkDayList,
				IssueListType:     uint32(extraInfo.ExtraSpritInfo.IssueListType),
				HideGanttPanel:    extraInfo.ExtraSpritInfo.HideGanttPanel,
				HideBurndownPanel: extraInfo.ExtraSpritInfo.HideBurndownPanel,
				HideStatPanel:     extraInfo.ExtraSpritInfo.HideStatPanel,
				HideSummaryPanel:  extraInfo.ExtraSpritInfo.HideSummaryPanel,
			}
		}
		err = project_entry_dao.EntryDao.Insert(sessCtx, entryItem)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.CreateResponse{
			Code: project_entry_api.CreateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateEvent(sessionItem, req, projectItem, nowTime)
	return ret.(*project_entry_api.CreateResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) List(ctx context.Context, req *project_entry_api.ListRequest) (*project_entry_api.ListResponse, error) {
	emptyList := []*project_entry_api.EntryInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.ListResponse{
			Code:      project_entry_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			EntryList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.ListResponse{
			Code:      project_entry_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			EntryList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.ListResponse{
			Code:      project_entry_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			EntryList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	watchEntryIdList := []string{}
	if req.ListParam.FilterByWatch {
		watchItemList, err := project_entry_dao.WatchInfoDao.ListByUser(ctx, sessionItem.UserId, req.ProjectId)
		if err != nil {
			return nil, err
		}
		for _, watchItem := range watchItemList {
			watchEntryIdList = append(watchEntryIdList, watchItem.EntryId)
		}
	}

	count, err := project_entry_dao.EntryDao.Count(ctx, req.ProjectId, req.ListParam, watchEntryIdList)
	if err != nil {
		return nil, err
	}
	entryItemList, err := project_entry_dao.EntryDao.List(ctx, req.ProjectId, req.ListParam, watchEntryIdList, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充用户信息
	userIdList := []string{}
	for _, entryItem := range entryItemList {
		userIdList = append(userIdList, entryItem.CreateUserId)
		userIdList = append(userIdList, entryItem.UpdateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//获取标签信息
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_ENTRY)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	//获取关注信息
	watchItemList, err := project_entry_dao.WatchInfoDao.ListByUser(ctx, sessionItem.UserId, req.ProjectId)
	if err != nil {
		return nil, err
	}
	watchMap := map[string]bool{}
	for _, watchItem := range watchItemList {
		watchMap[watchItem.EntryId] = true
	}

	//生成结果
	entryList := []*project_entry_api.EntryInfo{}
	for _, entryItem := range entryItemList {
		tagList := []*project_entry_api.EntryTag{}
		for _, tagId := range entryItem.TagIdList {
			tagItem, ok := tagItemMap[tagId]
			if ok {
				tagList = append(tagList, &project_entry_api.EntryTag{
					TagId:   tagItem.TagId,
					TagName: tagItem.TagName,
					BgColor: tagItem.BgColor,
				})
			}
		}
		entry := entryItem.ToEntryInfo(tagList)
		createUser, ok := userItemMap[entryItem.CreateUserId]
		if ok {
			entry.CreateDisplayName = createUser.BasicInfo.DisplayName
			entry.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[entryItem.UpdateUserId]
		if ok {
			entry.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			entry.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		entry.CanUpdate = apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
		entry.MyWatch = watchMap[entryItem.EntryId]
		entryList = append(entryList, entry)
	}

	return &project_entry_api.ListResponse{
		Code:       project_entry_api.ListResponse_CODE_OK,
		TotalCount: count,
		EntryList:  entryList,
	}, nil
}

func (apiImpl *ProjectEntryApiImpl) ListSys(ctx context.Context, req *project_entry_api.ListSysRequest) (*project_entry_api.ListSysResponse, error) {
	emptyList := []*project_entry_api.EntryInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.ListSysResponse{
			Code:      project_entry_api.ListSysResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			EntryList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.ListSysResponse{
			Code:      project_entry_api.ListSysResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			EntryList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.ListSysResponse{
			Code:      project_entry_api.ListSysResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			EntryList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	entryItemList, err := project_entry_dao.EntryDao.ListSys(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	//补充用户信息
	userIdList := []string{}
	for _, entryItem := range entryItemList {
		userIdList = append(userIdList, entryItem.CreateUserId)
		userIdList = append(userIdList, entryItem.UpdateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//获取标签信息
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_ENTRY)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	//获取关注信息
	watchItemList, err := project_entry_dao.WatchInfoDao.ListByUser(ctx, sessionItem.UserId, req.ProjectId)
	if err != nil {
		return nil, err
	}
	watchMap := map[string]bool{}
	for _, watchItem := range watchItemList {
		watchMap[watchItem.EntryId] = true
	}

	//生成结果
	entryList := []*project_entry_api.EntryInfo{}
	for _, entryItem := range entryItemList {
		tagList := []*project_entry_api.EntryTag{}
		for _, tagId := range entryItem.TagIdList {
			tagItem, ok := tagItemMap[tagId]
			if ok {
				tagList = append(tagList, &project_entry_api.EntryTag{
					TagId:   tagItem.TagId,
					TagName: tagItem.TagName,
					BgColor: tagItem.BgColor,
				})
			}
		}
		entry := entryItem.ToEntryInfo(tagList)
		createUser, ok := userItemMap[entryItem.CreateUserId]
		if ok {
			entry.CreateDisplayName = createUser.BasicInfo.DisplayName
			entry.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[entryItem.UpdateUserId]
		if ok {
			entry.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			entry.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		entry.CanUpdate = apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
		entry.MyWatch = watchMap[entryItem.EntryId]
		entryList = append(entryList, entry)
	}

	return &project_entry_api.ListSysResponse{
		Code:      project_entry_api.ListSysResponse_CODE_OK,
		EntryList: entryList,
	}, nil
}

func (apiImpl *ProjectEntryApiImpl) Get(ctx context.Context, req *project_entry_api.GetRequest) (*project_entry_api.GetResponse, error) {
	emptyEntry := &project_entry_api.EntryInfo{
		TagList: []*project_entry_api.EntryTag{},
		EntryPerm: &project_entry_api.EntryPerm{
			ExtraUpdateUserIdList: []string{},
		},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.GetResponse{
			Code:   project_entry_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Entry:  emptyEntry,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.GetResponse{
			Code:   project_entry_api.GetResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Entry:  emptyEntry,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.GetResponse{
			Code:   project_entry_api.GetResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Entry:  emptyEntry,
		}, nil
	} else if err != nil {
		return nil, err
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.GetResponse{
			Code:   project_entry_api.GetResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
			Entry:  emptyEntry,
		}, nil
	}
	//补充用户信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{entryItem.CreateUserId, entryItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//获取标签信息
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_ENTRY)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}

	//获取关注信息
	myWatch, err := project_entry_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}

	//生成结果
	tagList := []*project_entry_api.EntryTag{}
	for _, tagId := range entryItem.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			tagList = append(tagList, &project_entry_api.EntryTag{
				TagId:   tagItem.TagId,
				TagName: tagItem.TagName,
				BgColor: tagItem.BgColor,
			})
		}
	}
	entry := entryItem.ToEntryInfo(tagList)
	createUser, ok := userItemMap[entryItem.CreateUserId]
	if ok {
		entry.CreateDisplayName = createUser.BasicInfo.DisplayName
		entry.CreateLogoUri = createUser.BasicInfo.LogoUri
	}
	updateUser, ok := userItemMap[entryItem.UpdateUserId]
	if ok {
		entry.UpdateDisplayName = updateUser.BasicInfo.DisplayName
		entry.UpdateLogoUri = updateUser.BasicInfo.LogoUri
	}
	entry.CanUpdate = apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	entry.MyWatch = myWatch
	return &project_entry_api.GetResponse{
		Code:  project_entry_api.GetResponse_CODE_OK,
		Entry: entry,
	}, nil
}

func (apiImpl *ProjectEntryApiImpl) checkCanUpdate(sessionItem *dao.SessionDbItem, projectItem *project_dao.ProjectInfoDbItem,
	roleItem *project_dao.RoleInfoDbItem, entryItem *project_entry_dao.EntryInfoDbItem) bool {
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		return true
	}
	if entryItem.MarkRemove {
		return false
	}
	if entryItem.CreateUserId == sessionItem.UserId {
		return true
	}
	if entryItem.EntryPerm.UpdateForAll {
		return true
	}
	for _, userId := range entryItem.EntryPerm.ExtraUpdateUserIdList {
		if userId == sessionItem.UserId {
			return true
		}
	}
	return false
}

func (apiImpl *ProjectEntryApiImpl) Watch(ctx context.Context, req *project_entry_api.WatchRequest) (*project_entry_api.WatchResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.WatchResponse{
			Code:   project_entry_api.WatchResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.WatchResponse{
			Code:   project_entry_api.WatchResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.WatchResponse{
			Code:   project_entry_api.WatchResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.WatchResponse{
			Code:   project_entry_api.WatchResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
		}, nil
	}
	//检查是否已关注
	exist, err := project_entry_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_entry_api.WatchResponse{
			Code: project_entry_api.WatchResponse_CODE_OK,
		}, nil
	}

	//更新关注
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.WatchInfoDao.Insert(sessCtx, &project_entry_dao.WatchInfoDbItem{
			UserId:    sessionItem.UserId,
			ProjectId: req.ProjectId,
			EntryId:   req.EntryId,
		})
		if err != nil {
			return nil, err
		}
		return &project_entry_api.WatchResponse{
			Code: project_entry_api.WatchResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addWatchEvent(sessionItem, req, projectItem, entryItem, time.Now().UnixNano()/1e6)
	return ret.(*project_entry_api.WatchResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) Unwatch(ctx context.Context, req *project_entry_api.UnwatchRequest) (*project_entry_api.UnwatchResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.UnwatchResponse{
			Code:   project_entry_api.UnwatchResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.UnwatchResponse{
			Code:   project_entry_api.UnwatchResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.UnwatchResponse{
			Code:   project_entry_api.UnwatchResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.UnwatchResponse{
			Code:   project_entry_api.UnwatchResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
		}, nil
	}
	//检查是否已关注
	exist, err := project_entry_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_entry_api.UnwatchResponse{
			Code: project_entry_api.UnwatchResponse_CODE_OK,
		}, nil
	}

	//更新关注
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.WatchInfoDao.Remove(sessCtx, sessionItem.UserId, req.ProjectId, req.EntryId)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.UnwatchResponse{
			Code: project_entry_api.UnwatchResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUnwatchEvent(sessionItem, req, projectItem, entryItem, time.Now().UnixNano()/1e6)
	return ret.(*project_entry_api.UnwatchResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) UpdateTag(ctx context.Context, req *project_entry_api.UpdateTagRequest) (*project_entry_api.UpdateTagResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.UpdateTagResponse{
			Code:   project_entry_api.UpdateTagResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.UpdateTagResponse{
			Code:   project_entry_api.UpdateTagResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.UpdateTagResponse{
			Code:   project_entry_api.UpdateTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.UpdateTagResponse{
			Code:   project_entry_api.UpdateTagResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
		}, nil
	}
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.UpdateTagResponse{
			Code:   project_entry_api.UpdateTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查标签是否存在
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_ENTRY)
	if err != nil {
		return nil, err
	}
	tagIdMap := map[string]bool{}
	for _, tagItem := range tagItemList {
		tagIdMap[tagItem.TagId] = true
	}
	for _, tagId := range req.TagIdList {
		_, ok := tagIdMap[tagId]
		if !ok {
			return &project_entry_api.UpdateTagResponse{
				Code:   project_entry_api.UpdateTagResponse_CODE_NO_TAG,
				ErrMsg: "部分标签不存在",
			}, nil
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.EntryDao.UpdateTag(sessCtx, req.EntryId, req.ProjectId, req.TagIdList, sessionItem.UserId, time.Now().UnixNano()/1e6)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.UpdateTagResponse{
			Code: project_entry_api.UpdateTagResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_entry_api.UpdateTagResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) UpdateTitle(ctx context.Context, req *project_entry_api.UpdateTitleRequest) (*project_entry_api.UpdateTitleResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.UpdateTitleResponse{
			Code:   project_entry_api.UpdateTitleResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.UpdateTitleResponse{
			Code:   project_entry_api.UpdateTitleResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.UpdateTitleResponse{
			Code:   project_entry_api.UpdateTitleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.UpdateTitleResponse{
			Code:   project_entry_api.UpdateTitleResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
		}, nil
	}
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.UpdateTitleResponse{
			Code:   project_entry_api.UpdateTitleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.EntryDao.UpdateTitle(sessCtx, req.EntryId, req.ProjectId, req.Title, sessionItem.UserId, time.Now().UnixNano()/1e6)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.UpdateTitleResponse{
			Code: project_entry_api.UpdateTitleResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_entry_api.UpdateTitleResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) UpdatePerm(ctx context.Context, req *project_entry_api.UpdatePermRequest) (*project_entry_api.UpdatePermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.UpdatePermResponse{
			Code:   project_entry_api.UpdatePermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.UpdatePermResponse{
			Code:   project_entry_api.UpdatePermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.UpdatePermResponse{
			Code:   project_entry_api.UpdatePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.UpdatePermResponse{
			Code:   project_entry_api.UpdatePermResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
		}, nil
	}
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.UpdatePermResponse{
			Code:   project_entry_api.UpdatePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查目标成员是否属于项目
	if len(req.EntryPerm.ExtraUpdateUserIdList) > 0 {
		memberUserIdList, err := project_dao.MemberInfoDao.ListMemberId(ctx, req.ProjectId, true, false)
		if err != nil {
			return nil, err
		}
		memberUserIdMap := map[string]bool{}
		for _, memberUserId := range memberUserIdList {
			memberUserIdMap[memberUserId] = true
		}
		for _, userId := range req.EntryPerm.ExtraUpdateUserIdList {
			_, ok := memberUserIdMap[userId]
			if !ok {
				return &project_entry_api.UpdatePermResponse{
					Code:   project_entry_api.UpdatePermResponse_CODE_NO_TARGET_MEMBER,
					ErrMsg: "项目成员不存在",
				}, nil
			}
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.EntryDao.UpdatePerm(sessCtx, req.EntryId, req.ProjectId, &project_entry_dao.EntryPermDbItem{
			UpdateForAll:          req.EntryPerm.UpdateForAll,
			ExtraUpdateUserIdList: req.EntryPerm.ExtraUpdateUserIdList,
		}, sessionItem.UserId, time.Now().UnixNano()/1e6)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.UpdatePermResponse{
			Code: project_entry_api.UpdatePermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_entry_api.UpdatePermResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) UpdateMarkRemove(ctx context.Context, req *project_entry_api.UpdateMarkRemoveRequest) (*project_entry_api.UpdateMarkRemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
		}, nil
	}
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code:   project_entry_api.UpdateMarkRemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.EntryDao.UpdateMarkRemove(sessCtx, req.EntryId, req.ProjectId, req.MarkRemove)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.UpdateMarkRemoveResponse{
			Code: project_entry_api.UpdateMarkRemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	nowTime := time.Now().UnixNano() / 1e6
	if req.MarkRemove {
		apiImpl.addCloseEvent(sessionItem, req, projectItem, entryItem, nowTime)
	} else {
		apiImpl.addOpenEvent(sessionItem, req, projectItem, entryItem, nowTime)
	}
	return ret.(*project_entry_api.UpdateMarkRemoveResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) UpdateMarkSys(ctx context.Context, req *project_entry_api.UpdateMarkSysRequest) (*project_entry_api.UpdateMarkSysResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.UpdateMarkSysResponse{
			Code:   project_entry_api.UpdateMarkSysResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.UpdateMarkSysResponse{
			Code:   project_entry_api.UpdateMarkSysResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.UpdateMarkSysResponse{
			Code:   project_entry_api.UpdateMarkSysResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.UpdateMarkSysResponse{
			Code:   project_entry_api.UpdateMarkSysResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
		}, nil
	}
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.UpdateMarkSysResponse{
			Code:   project_entry_api.UpdateMarkSysResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.EntryDao.UpdateMarkSys(sessCtx, req.EntryId, req.ProjectId, req.MarkSys)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.UpdateMarkSysResponse{
			Code: project_entry_api.UpdateMarkSysResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}

	return ret.(*project_entry_api.UpdateMarkSysResponse), nil
}

func (apiImpl *ProjectEntryApiImpl) UpdateExtraInfo(ctx context.Context, req *project_entry_api.UpdateExtraInfoRequest) (*project_entry_api.UpdateExtraInfoResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_entry_api.UpdateExtraInfoResponse{
			Code:   project_entry_api.UpdateExtraInfoResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_entry_api.UpdateExtraInfoResponse{
			Code:   project_entry_api.UpdateExtraInfoResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_entry_api.UpdateExtraInfoResponse{
			Code:   project_entry_api.UpdateExtraInfoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查内容入口是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.EntryId, req.ProjectId)
	if err != nil {
		return &project_entry_api.UpdateExtraInfoResponse{
			Code:   project_entry_api.UpdateExtraInfoResponse_CODE_NO_ENTRY,
			ErrMsg: "内容入口不存在",
		}, nil
	}
	canUpdate := apiImpl.checkCanUpdate(sessionItem, projectItem, roleItem, entryItem)
	if !canUpdate {
		return &project_entry_api.UpdateExtraInfoResponse{
			Code:   project_entry_api.UpdateExtraInfoResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_SPRIT) {
		return &project_entry_api.UpdateExtraInfoResponse{
			Code:   project_entry_api.UpdateExtraInfoResponse_CODE_WRONG_TYPE,
			ErrMsg: "错误的内容入口类型",
		}, nil
	}

	extraInfo, ok := req.ExtraInfo.(*project_entry_api.UpdateExtraInfoRequest_ExtraSpritInfo)
	if !ok {
		return &project_entry_api.UpdateExtraInfoResponse{
			Code:   project_entry_api.UpdateExtraInfoResponse_CODE_WRONG_TYPE,
			ErrMsg: "错误的内容入口类型",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_entry_dao.EntryDao.UpdateExtraSpritInfo(sessCtx, req.EntryId, req.ProjectId, &project_entry_dao.ExtraSpritInfoDbItem{
			StartTime:         extraInfo.ExtraSpritInfo.StartTime,
			EndTime:           extraInfo.ExtraSpritInfo.EndTime,
			NonWorkDayList:    extraInfo.ExtraSpritInfo.NonWorkDayList,
			IssueListType:     uint32(extraInfo.ExtraSpritInfo.IssueListType),
			HideGanttPanel:    extraInfo.ExtraSpritInfo.HideGanttPanel,
			HideBurndownPanel: extraInfo.ExtraSpritInfo.HideBurndownPanel,
			HideStatPanel:     extraInfo.ExtraSpritInfo.HideStatPanel,
			HideSummaryPanel:  extraInfo.ExtraSpritInfo.HideSummaryPanel,
		}, sessionItem.UserId, time.Now().UnixNano()/1e6)
		if err != nil {
			return nil, err
		}
		return &project_entry_api.UpdateExtraInfoResponse{
			Code: project_entry_api.UpdateExtraInfoResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_entry_api.UpdateExtraInfoResponse), nil
}
