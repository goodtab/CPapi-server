package project_doc_api_serv

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/events/events_doc"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_doc"
	"jihulab.com/linksaas/proto-gen-go/project_api"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/search_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

// 创建文档
func (apiImpl *ProjectDocApiImpl) CreateDoc(ctx context.Context, req *project_doc_api.CreateDocRequest) (*project_doc_api.CreateDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.CreateDocResponse{
			Code:   project_doc_api.CreateDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.CreateDocResponse{
			Code:   project_doc_api.CreateDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.CreateDocResponse{
			Code:   project_doc_api.CreateDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.CreateDocResponse{
			Code:   project_doc_api.CreateDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.CreateDocResponse{
			Code:   project_doc_api.CreateDocResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	//fix perm
	memberItemList, err := project_dao.MemberInfoDao.ListMember(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	memberMap := map[string]bool{}
	for _, memberItem := range memberItemList {
		memberMap[memberItem.MemberUserId] = true
	}
	if req.BaseInfo.DocPerm.ReadForAll {
		req.BaseInfo.DocPerm.ExtraReadUserIdList = []string{}
	} else {
		hasMe := false
		newUserIdList := []string{}
		for _, userId := range req.BaseInfo.DocPerm.ExtraReadUserIdList {
			if memberMap[userId] {
				newUserIdList = append(newUserIdList, userId)
			}
			if userId == sessionItem.UserId {
				hasMe = true
			}
		}
		if !hasMe {
			newUserIdList = append(newUserIdList, sessionItem.UserId)
		}
		req.BaseInfo.DocPerm.ExtraReadUserIdList = newUserIdList
	}
	if req.BaseInfo.DocPerm.WriteForAll {
		req.BaseInfo.DocPerm.ExtraWriteUserIdList = []string{}
	} else {
		hasMe := false
		newUserIdList := []string{}
		for _, userId := range req.BaseInfo.DocPerm.ExtraWriteUserIdList {
			if memberMap[userId] {
				newUserIdList = append(newUserIdList, userId)
			}
			if userId == sessionItem.UserId {
				hasMe = true
			}
		}
		if !hasMe {
			newUserIdList = append(newUserIdList, sessionItem.UserId)
		}
		req.BaseInfo.DocPerm.ExtraWriteUserIdList = newUserIdList
	}
	//检查标签
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_DOC)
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
			return &project_doc_api.CreateDocResponse{
				Code:   project_doc_api.CreateDocResponse_CODE_NO_TAG,
				ErrMsg: "标签不存在",
			}, nil
		}
	}

	docId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocDao.Insert(sessCtx, &project_doc_dao.DocDbItem{
			DocId: docId,
			BaseInfo: project_doc_dao.BaseDocDbItem{
				Title:     req.BaseInfo.Title,
				TagIdList: req.BaseInfo.TagIdList,
				DocPerm: project_doc_dao.DocPermDbItem{
					ReadForAll:           req.BaseInfo.DocPerm.ReadForAll,
					ExtraReadUserIdList:  req.BaseInfo.DocPerm.ExtraReadUserIdList,
					WriteForAll:          req.BaseInfo.DocPerm.WriteForAll,
					ExtraWriteUserIdList: req.BaseInfo.DocPerm.ExtraWriteUserIdList,
				},
			},
			DocSpaceId:   req.DocSpaceId,
			ProjectId:    req.ProjectId,
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
			UpdateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		err = project_doc_dao.DocContentDao.Insert(sessCtx, &project_doc_dao.DocContentDbItem{
			DocId:   docId,
			Content: req.BaseInfo.Content,
		})
		if err != nil {
			return nil, err
		}
		//处理历史记录
		err = project_doc_dao.ContentHistoryDao.Insert(sessCtx, &project_doc_dao.ContentHistoryDbItem{
			DocId:        docId,
			TimeStamp:    nowTime,
			Content:      req.BaseInfo.Content,
			UpdateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		err = apiImpl.removeUnNeedHistory(sessCtx, docId)
		if err != nil {
			return nil, err
		}
		//增加空间文档数
		err = project_doc_dao.DocSpaceDao.IncDocCount(sessCtx, req.ProjectId, req.DocSpaceId)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.CreateDocResponse{
			Code:  project_doc_api.CreateDocResponse_CODE_OK,
			DocId: docId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateDocEvent(sessionItem, req, projectItem, docSpaceItem, docId, nowTime)
	notice := &notices_doc.NewDocNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
		DocId:      docId,
	}
	if req.BaseInfo.DocPerm.ReadForAll {
		api_common.SendNoticeToProjectScope(ctx, req.ProjectId, notice)
	} else {
		for _, userId := range req.BaseInfo.DocPerm.ExtraReadUserIdList {
			api_common.SendNoticeToUser(ctx, userId, notice)
		}
	}
	api_common.SendNoticeToProjectAdminScope(ctx, req.ProjectId, &notices_doc.UpdateDocSpaceNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
	})
	//更新搜索索引
	go search_dao.DocIndexDao.Update(docId, &search_dao.DocIndexDbItem{
		ProjectId:     req.ProjectId,
		TimeStamp:     nowTime,
		Title:         req.BaseInfo.Title,
		Content:       req.BaseInfo.Content,
		DocSpaceId:    req.DocSpaceId,
		ReadForAll:    req.BaseInfo.DocPerm.ReadForAll,
		ExtraUserList: req.BaseInfo.DocPerm.ExtraReadUserIdList,
	})
	return ret.(*project_doc_api.CreateDocResponse), nil
}

// 更新文档权限
func (apiImpl *ProjectDocApiImpl) UpdateDocPerm(ctx context.Context, req *project_doc_api.UpdateDocPermRequest) (*project_doc_api.UpdateDocPermResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.UpdateDocPermResponse{
			Code:   project_doc_api.UpdateDocPermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.UpdateDocPermResponse{
			Code:   project_doc_api.UpdateDocPermResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.UpdateDocPermResponse{
			Code:   project_doc_api.UpdateDocPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.UpdateDocPermResponse{
			Code:   project_doc_api.UpdateDocPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.UpdateDocPermResponse{
			Code:   project_doc_api.UpdateDocPermResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.UpdateDocPermResponse{
			Code:   project_doc_api.UpdateDocPermResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	hasWritePerm := false
	for _, userId := range docItem.BaseInfo.DocPerm.ExtraWriteUserIdList {
		if userId == sessionItem.UserId {
			hasWritePerm = true
			break
		}
	}
	if docItem.BaseInfo.DocPerm.WriteForAll {
		hasWritePerm = true
	}
	if !(hasWritePerm || projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.UpdateDocPermResponse{
			Code:   project_doc_api.UpdateDocPermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//fix perm
	memberItemList, err := project_dao.MemberInfoDao.ListMember(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	memberMap := map[string]bool{}
	for _, memberItem := range memberItemList {
		memberMap[memberItem.MemberUserId] = true
	}
	if req.DocPerm.ReadForAll {
		req.DocPerm.ExtraReadUserIdList = []string{}
	} else {
		newUserIdList := []string{}
		for _, userId := range req.DocPerm.ExtraReadUserIdList {
			if memberMap[userId] {
				newUserIdList = append(newUserIdList, userId)
			}
		}
		req.DocPerm.ExtraReadUserIdList = newUserIdList
	}
	{
		newUserIdList := []string{}
		for _, userId := range req.DocPerm.ExtraWriteUserIdList {
			if memberMap[userId] {
				newUserIdList = append(newUserIdList, userId)
			}
		}
		req.DocPerm.ExtraWriteUserIdList = newUserIdList
	}

	contentItem, err := project_doc_dao.DocContentDao.Get(ctx, req.DocId)
	if err != nil {
		return nil, err
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocDao.UpdateDocPerm(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId, sessionItem.UserId, &project_doc_dao.DocPermDbItem{
			ReadForAll:           req.DocPerm.ReadForAll,
			ExtraReadUserIdList:  req.DocPerm.ExtraReadUserIdList,
			WriteForAll:          req.DocPerm.WriteForAll,
			ExtraWriteUserIdList: req.DocPerm.ExtraWriteUserIdList,
		})
		if err != nil {
			return nil, err
		}
		return &project_doc_api.UpdateDocPermResponse{
			Code: project_doc_api.UpdateDocPermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	notice := &notices_doc.UpdateDocNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
		DocId:      req.DocId,
	}
	if req.DocPerm.ReadForAll {
		api_common.SendNoticeToProjectScope(ctx, req.ProjectId, notice)
	} else {
		for _, userId := range req.DocPerm.ExtraReadUserIdList {
			api_common.SendNoticeToUser(ctx, userId, notice)
		}
	}
	//更新搜索索引
	go search_dao.DocIndexDao.Update(req.DocId, &search_dao.DocIndexDbItem{
		ProjectId:     req.ProjectId,
		TimeStamp:     time.Now().UnixNano() / 1e6,
		Title:         docItem.BaseInfo.Title,
		Content:       contentItem.Content,
		DocSpaceId:    req.DocSpaceId,
		ReadForAll:    req.DocPerm.ReadForAll,
		ExtraUserList: req.DocPerm.ExtraReadUserIdList,
	})
	return ret.(*project_doc_api.UpdateDocPermResponse), nil
}

// 更新文档内容
func (apiImpl *ProjectDocApiImpl) UpdateDocContent(ctx context.Context, req *project_doc_api.UpdateDocContentRequest) (*project_doc_api.UpdateDocContentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	hasWritePerm := false
	for _, userId := range docItem.BaseInfo.DocPerm.ExtraWriteUserIdList {
		if userId == sessionItem.UserId {
			hasWritePerm = true
			break
		}
	}
	if docItem.BaseInfo.DocPerm.WriteForAll {
		hasWritePerm = true
	}
	if !(hasWritePerm || projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查编辑状态
	editInfo, ok := dao.CacheDao.GetDocEdit(ctx, req.DocId)
	if !ok {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if editInfo.ProjectId != req.ProjectId || editInfo.DocSpaceId != req.DocSpaceId || editInfo.DocId != req.DocId || editInfo.EditUserId != sessionItem.UserId {
		return &project_doc_api.UpdateDocContentResponse{
			Code:   project_doc_api.UpdateDocContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docContentItem, err := project_doc_dao.DocContentDao.Get(ctx, req.DocId)
	if err != nil {
		return nil, err
	}
	//不保存重复内容
	if req.Title == docItem.BaseInfo.Title && req.Content == docContentItem.Content {
		dao.CacheDao.RemoveDocEdit(ctx, req.DocId)
		return &project_doc_api.UpdateDocContentResponse{
			Code: project_doc_api.UpdateDocContentResponse_CODE_OK,
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocContentDao.Update(sessCtx, req.DocId, req.Content)
		if err != nil {
			return nil, err
		}
		if docItem.BaseInfo.Title != req.Title {
			err = project_doc_dao.DocDao.UpdateTitle(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId, req.Title, sessionItem.UserId)
			if err != nil {
				return nil, err
			}
		} else {
			err = project_doc_dao.DocDao.UpdateUpdateTime(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId, sessionItem.UserId, nowTime)
			if err != nil {
				return nil, err
			}
		}
		//处理历史记录
		if req.Content != docContentItem.Content {
			err = project_doc_dao.ContentHistoryDao.Insert(sessCtx, &project_doc_dao.ContentHistoryDbItem{
				DocId:        req.DocId,
				TimeStamp:    nowTime,
				Content:      req.Content,
				UpdateUserId: sessionItem.UserId,
			})
			if err != nil {
				return nil, err
			}
			err = apiImpl.removeUnNeedHistory(sessCtx, req.DocId)
			if err != nil {
				return nil, err
			}
		}
		return &project_doc_api.UpdateDocContentResponse{
			Code: project_doc_api.UpdateDocContentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件,最近1小时内的更新不记录，防止保存多次引起工作日志太多的问题。
	if (nowTime - docItem.UpdateTime) > (3600 * 1000) {
		apiImpl.addUpdateDocEvent(sessionItem, req, projectItem, docSpaceItem, docItem)
	}
	notice := &notices_doc.UpdateDocNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
		DocId:      req.DocId,
	}
	if docItem.BaseInfo.DocPerm.ReadForAll {
		api_common.SendNoticeToProjectScope(ctx, req.ProjectId, notice)
	} else {
		for _, userId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			api_common.SendNoticeToUser(ctx, userId, notice)
		}
	}
	dao.CacheDao.RemoveDocEdit(ctx, req.DocId)
	//更新搜索索引
	if req.Content != docContentItem.Content {
		go search_dao.DocIndexDao.Update(req.DocId, &search_dao.DocIndexDbItem{
			ProjectId:     req.ProjectId,
			TimeStamp:     time.Now().UnixNano() / 1e6,
			Title:         docItem.BaseInfo.Title,
			Content:       req.Content,
			DocSpaceId:    req.DocSpaceId,
			ReadForAll:    docItem.BaseInfo.DocPerm.ReadForAll,
			ExtraUserList: docItem.BaseInfo.DocPerm.ExtraReadUserIdList,
		})
	}
	return ret.(*project_doc_api.UpdateDocContentResponse), nil
}

// 列出文档key
func (apiImpl *ProjectDocApiImpl) ListDocKey(ctx context.Context, req *project_doc_api.ListDocKeyRequest) (*project_doc_api.ListDocKeyResponse, error) {
	emptyList := []*project_doc_api.DocKey{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.ListDocKeyResponse{
			Code:       project_doc_api.ListDocKeyResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			DocKeyList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.ListDocKeyResponse{
			Code:       project_doc_api.ListDocKeyResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			DocKeyList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.ListDocKeyResponse{
			Code:       project_doc_api.ListDocKeyResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			DocKeyList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	skipCheckPerm := false
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		skipCheckPerm = true
	}
	watchDocIdList := []string{}
	if req.ListParam.FilterByWatch {
		//处理watch列表
		watchItemList, err := project_doc_dao.WatchInfoDao.ListByUser(ctx, sessionItem.UserId, req.ProjectId, req.FilterByDocSpaceId, req.DocSpaceId)
		if err != nil {
			return nil, err
		}
		for _, watchItem := range watchItemList {
			watchDocIdList = append(watchDocIdList, watchItem.DocId)
		}
	}
	listParam := &project_doc_dao.ListDocParam{
		ProjectId:          req.ProjectId,
		FilterByDocSpaceId: req.FilterByDocSpaceId,
		DocSpaceId:         req.DocSpaceId,
		CurUserId:          sessionItem.UserId,
		SkipPermCheck:      skipCheckPerm,
		FilterByTagIdList:  req.ListParam.FilterByTagId,
		TagIdList:          req.ListParam.TagIdList,
		FilterByWatch:      req.ListParam.FilterByWatch,
		Watch:              req.ListParam.Watch,
		WatchDocIdList:     watchDocIdList,
	}
	count, err := project_doc_dao.DocDao.Count(ctx, listParam)
	if err != nil {
		return nil, err
	}
	docItemList, err := project_doc_dao.DocDao.List(ctx, listParam, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补全用户信息
	memberUserIdList := []string{}
	for _, docItem := range docItemList {
		memberUserIdList = append(memberUserIdList, docItem.CreateUserId)
		memberUserIdList = append(memberUserIdList, docItem.UpdateUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//补全watch信息
	watchItemList, err := project_doc_dao.WatchInfoDao.ListByUser(ctx, sessionItem.UserId, req.ProjectId, req.FilterByDocSpaceId, req.DocSpaceId)
	if err != nil {
		return nil, err
	}
	watchDocIdMap := map[string]bool{}
	for _, watchItem := range watchItemList {
		watchDocIdMap[watchItem.DocId] = true
	}
	//获取标签信息
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_DOC)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}

	docKeyList := []*project_doc_api.DocKey{}
	for _, docItem := range docItemList {
		userPerm := apiImpl.calcUserPerm(sessionItem.UserId, projectItem, roleItem, docItem)
		docKey := docItem.ToDocKey(userPerm)
		createMemberInfo, ok := memberInfoMap[docKey.CreateUserId]
		if ok {
			docKey.CreateDisplayName = createMemberInfo.DisplayName
			docKey.CreateLogoUri = createMemberInfo.LogoUri
		}
		updateMemberInfo, ok := memberInfoMap[docKey.UpdateUserId]
		if ok {
			docKey.UpdateDisplayName = updateMemberInfo.DisplayName
			docKey.UpdateLogoUri = updateMemberInfo.LogoUri
		}
		docKey.MyWatch = watchDocIdMap[docItem.DocId]
		tagInfoList := []*project_doc_api.DocTag{}
		for _, tagId := range docItem.BaseInfo.TagIdList {
			tagItem, ok := tagItemMap[tagId]
			if ok {
				tagInfoList = append(tagInfoList, &project_doc_api.DocTag{
					TagId:   tagId,
					TagName: tagItem.TagName,
					BgColor: tagItem.BgColor,
				})
			}
		}
		docKey.TagInfoList = tagInfoList
		docKeyList = append(docKeyList, docKey)
	}
	return &project_doc_api.ListDocKeyResponse{
		Code:       project_doc_api.ListDocKeyResponse_CODE_OK,
		TotalCount: count,
		DocKeyList: docKeyList,
	}, nil
}

func (apiImpl *ProjectDocApiImpl) GetDocKey(ctx context.Context, req *project_doc_api.GetDocKeyRequest) (*project_doc_api.GetDocKeyResponse, error) {
	emptyDocKey := &project_doc_api.DocKey{
		TagInfoList: []*project_doc_api.DocTag{},
		UserPerm:    &project_doc_api.UserPerm{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.GetDocKeyResponse{
			Code:   project_doc_api.GetDocKeyResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			DocKey: emptyDocKey,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.GetDocKeyResponse{
			Code:   project_doc_api.GetDocKeyResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			DocKey: emptyDocKey,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.GetDocKeyResponse{
			Code:   project_doc_api.GetDocKeyResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			DocKey: emptyDocKey,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if req.DocSpaceId != "" {
		exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, true, false)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_doc_api.GetDocKeyResponse{
				Code:   project_doc_api.GetDocKeyResponse_CODE_NO_DOC_SPACE,
				ErrMsg: "文档空间不存在",
				DocKey: emptyDocKey,
			}, nil
		}
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.GetDocKeyResponse{
			Code:   project_doc_api.GetDocKeyResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			DocKey: emptyDocKey,
		}, nil
	}
	canRead := false
	if docItem.BaseInfo.DocPerm.ReadForAll {
		canRead = true
	} else {
		for _, userId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			if userId == sessionItem.UserId {
				canRead = true
				break
			}
		}
	}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		canRead = true
	}
	if !canRead {
		return &project_doc_api.GetDocKeyResponse{
			Code:   project_doc_api.GetDocKeyResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			DocKey: emptyDocKey,
		}, nil
	}
	//补全用户信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{docItem.CreateUserId, docItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//获取标签信息
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_DOC)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}

	watchExist, err := project_doc_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, docItem.DocSpaceId, docItem.DocId)
	if err != nil {
		return nil, err
	}
	userPerm := apiImpl.calcUserPerm(sessionItem.UserId, projectItem, roleItem, docItem)
	docKey := docItem.ToDocKey(userPerm)
	createMemberInfo, ok := memberInfoMap[docItem.CreateUserId]
	if ok {
		docKey.CreateDisplayName = createMemberInfo.DisplayName
		docKey.CreateLogoUri = createMemberInfo.LogoUri
	}
	updateMemberInfo, ok := memberInfoMap[docItem.UpdateUserId]
	if ok {
		docKey.UpdateDisplayName = updateMemberInfo.DisplayName
		docKey.UpdateLogoUri = updateMemberInfo.LogoUri
	}
	tagInfoList := []*project_doc_api.DocTag{}
	for _, tagId := range docItem.BaseInfo.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			tagInfoList = append(tagInfoList, &project_doc_api.DocTag{
				TagId:   tagId,
				TagName: tagItem.TagName,
				BgColor: tagItem.BgColor,
			})
		}
	}
	docKey.TagInfoList = tagInfoList
	docKey.MyWatch = watchExist
	return &project_doc_api.GetDocKeyResponse{
		Code:   project_doc_api.GetDocKeyResponse_CODE_OK,
		DocKey: docKey,
	}, nil
}

func (apiImpl *ProjectDocApiImpl) calcUserPerm(userId string, projectItem *project_dao.ProjectInfoDbItem, roleItem *project_dao.RoleInfoDbItem, docItem *project_doc_dao.DocDbItem) *project_doc_api.UserPerm {
	if projectItem.OwnerUserId == userId || roleItem.BasicInfo.Admin || docItem.CreateUserId == userId {
		return &project_doc_api.UserPerm{
			CanUpdate: true,
			CanRemove: true,
		}
	}
	canUpdate := false
	if docItem.BaseInfo.DocPerm.WriteForAll {
		canUpdate = true
	} else {
		for _, cmpUserId := range docItem.BaseInfo.DocPerm.ExtraWriteUserIdList {
			if userId == cmpUserId {
				canUpdate = true
			}
		}
	}
	retItem := &project_doc_api.UserPerm{
		CanUpdate: canUpdate,
	}

	return retItem
}

// 获取文档
func (apiImpl *ProjectDocApiImpl) GetDoc(ctx context.Context, req *project_doc_api.GetDocRequest) (*project_doc_api.GetDocResponse, error) {
	emptyDoc := &project_doc_api.Doc{
		BaseInfo: &project_doc_api.BaseDoc{
			TagIdList: []string{},
			DocPerm: &project_doc_api.DocPerm{
				ExtraReadUserIdList:  []string{},
				ExtraWriteUserIdList: []string{},
			},
		},
		TagInfoList: []*project_doc_api.DocTag{},
		UserPerm:    &project_doc_api.UserPerm{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Doc:    emptyDoc,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Doc:    emptyDoc,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Doc:    emptyDoc,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if req.DocSpaceId != "" {
		exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, true, false)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_doc_api.GetDocResponse{
				Code:   project_doc_api.GetDocResponse_CODE_NO_DOC_SPACE,
				ErrMsg: "文档空间不存在",
				Doc:    emptyDoc,
			}, nil
		}
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			Doc:    emptyDoc,
		}, nil
	}
	canRead := false
	if docItem.BaseInfo.DocPerm.ReadForAll {
		canRead = true
	} else {
		for _, userId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			if userId == sessionItem.UserId {
				canRead = true
				break
			}
		}
	}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		canRead = true
	}
	if !canRead {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Doc:    emptyDoc,
		}, nil
	}
	canUpdate := false
	if docItem.BaseInfo.DocPerm.WriteForAll {
		canUpdate = true
	} else {
		for _, userId := range docItem.BaseInfo.DocPerm.ExtraWriteUserIdList {
			if userId == sessionItem.UserId {
				canUpdate = true
				break
			}
		}
	}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		canUpdate = true
	}

	contentItem, err := project_doc_dao.DocContentDao.Get(ctx, req.DocId)
	if err != nil {
		return &project_doc_api.GetDocResponse{
			Code:   project_doc_api.GetDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			Doc:    emptyDoc,
		}, nil
	}
	//skip error
	err = project_doc_dao.LastViewDocDao.Upsert(ctx, &project_doc_dao.LastViewDocDbItem{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
		DocId:      req.DocId,
		UserId:     sessionItem.UserId,
	})
	if err != nil {
		fmt.Println(err)
	}
	doc := docItem.ToDoc(contentItem.Content, &project_doc_api.UserPerm{
		CanUpdate: canUpdate,
		CanRemove: projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin,
	})
	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{docItem.CreateUserId, docItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	createMemberInfo, ok := memberInfoMap[docItem.CreateUserId]
	if ok {
		doc.CreateDisplayName = createMemberInfo.DisplayName
		doc.CreateLogoUri = createMemberInfo.LogoUri
	}
	updateMemberInfo, ok := memberInfoMap[docItem.UpdateUserId]
	if ok {
		doc.UpdateDisplayName = updateMemberInfo.DisplayName
		doc.UpdateLogoUri = updateMemberInfo.LogoUri
	}
	//获取标签信息
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_DOC)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	tagInfoList := []*project_doc_api.DocTag{}
	for _, tagId := range docItem.BaseInfo.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			tagInfoList = append(tagInfoList, &project_doc_api.DocTag{
				TagId:   tagId,
				TagName: tagItem.TagName,
				BgColor: tagItem.BgColor,
			})
		}
	}
	doc.TagInfoList = tagInfoList
	//设置关注信息
	exist, err := project_doc_dao.WatchInfoDao.Exist(ctx, sessionItem.UserId, req.ProjectId, docItem.DocSpaceId, req.DocId)
	if err != nil {
		return nil, err
	}
	doc.MyWatch = exist

	return &project_doc_api.GetDocResponse{
		Code: project_doc_api.GetDocResponse_CODE_OK,
		Doc:  doc,
	}, nil
}

// 移动文档
func (apiImpl *ProjectDocApiImpl) MoveDoc(ctx context.Context, req *project_doc_api.MoveDocRequest) (*project_doc_api.MoveDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.MoveDocResponse{
			Code:   project_doc_api.MoveDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.MoveDocResponse{
			Code:   project_doc_api.MoveDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.MoveDocResponse{
			Code:   project_doc_api.MoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.MoveDocResponse{
			Code:   project_doc_api.MoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员可以移动文档
	if !(sessionItem.UserId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.MoveDocResponse{
			Code:   project_doc_api.MoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if req.DocSpaceId == "" {
		return &project_doc_api.MoveDocResponse{
			Code:   project_doc_api.MoveDocResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	//检查目标空间和源空间是否相同
	if req.DocSpaceId == req.DestDocSpaceId {
		return &project_doc_api.MoveDocResponse{
			Code: project_doc_api.MoveDocResponse_CODE_OK,
		}, nil
	}
	//检查文档是否存在
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.MoveDocResponse{
			Code:   project_doc_api.MoveDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	//检查文档空间是否存在
	srcDocSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.MoveDocResponse{
			Code:   project_doc_api.MoveDocResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	destDocSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DestDocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.MoveDocResponse{
			Code:   project_doc_api.MoveDocResponse_CODE_NO_DEST_DOC_SPACE,
			ErrMsg: "目标文档空间不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//更新docInfo
		updated, err := project_doc_dao.DocDao.ChangeDocSpace(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId, req.DestDocSpaceId)
		if err != nil {
			return nil, err
		}
		if !updated {
			return &project_doc_api.MoveDocResponse{
				Code: project_doc_api.MoveDocResponse_CODE_OK,
			}, nil
		}
		//更新watchInfo
		err = project_doc_dao.WatchInfoDao.ChangeDocSpace(sessCtx, sessionItem.UserId, req.ProjectId, req.DocSpaceId, req.DocId, req.DestDocSpaceId)
		if err != nil {
			return nil, err
		}
		//减少源空间文档数
		err = project_doc_dao.DocSpaceDao.DecDocCount(sessCtx, req.ProjectId, req.DocSpaceId)
		if err != nil {
			return nil, err
		}
		//增加目标空间文档数
		err = project_doc_dao.DocSpaceDao.IncDocCount(sessCtx, req.ProjectId, req.DestDocSpaceId)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.MoveDocResponse{
			Code: project_doc_api.MoveDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addMoveDocEvent(sessionItem, projectItem, srcDocSpaceItem, destDocSpaceItem, docItem)
	//发送通知
	api_common.SendNoticeToProjectAdminScope(ctx, req.ProjectId, &notices_doc.UpdateDocSpaceNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
	})
	api_common.SendNoticeToProjectAdminScope(ctx, req.ProjectId, &notices_doc.UpdateDocSpaceNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DestDocSpaceId,
	})
	return ret.(*project_doc_api.MoveDocResponse), nil
}

// 删除文档
func (apiImpl *ProjectDocApiImpl) RemoveDoc(ctx context.Context, req *project_doc_api.RemoveDocRequest) (*project_doc_api.RemoveDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	//只有管理员和文档创建者可以删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || docItem.CreateUserId == sessionItem.UserId) {
		return &project_doc_api.RemoveDocResponse{
			Code:   project_doc_api.RemoveDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//写入回收站
		err = project_doc_dao.DocRecycleDao.Insert(sessCtx, docItem)
		if err != nil {
			return nil, err
		}
		//取消关注
		err = project_doc_dao.WatchInfoDao.Remove(sessCtx, sessionItem.UserId, req.ProjectId, req.DocSpaceId, req.DocId)
		if err != nil {
			return nil, err
		}
		//删除文档
		removeCount, err := project_doc_dao.DocDao.Remove(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId)
		if err != nil {
			return nil, err
		}
		//更新空间文档数
		if removeCount > 0 {
			err = project_doc_dao.DocSpaceDao.DecDocCount(sessCtx, req.ProjectId, req.DocSpaceId)
			if err != nil {
				return nil, err
			}
		}
		//删除文档在外面的引用
		err = issue_dao.SpritLinkDocDao.RemoveByDoc(sessCtx, req.ProjectId, req.DocId)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.RemoveDocResponse{
			Code: project_doc_api.RemoveDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addMoveDocToRecycleEvent(sessionItem, req, projectItem, docSpaceItem, docItem)
	notice := &notices_doc.RemoveDocNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
		DocId:      req.DocId,
	}
	if docItem.BaseInfo.DocPerm.ReadForAll {
		api_common.SendNoticeToProjectScope(ctx, req.ProjectId, notice)
	} else {
		for _, userId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			api_common.SendNoticeToUser(ctx, userId, notice)
		}
	}
	api_common.SendNoticeToProjectAdminScope(ctx, req.ProjectId, &notices_doc.UpdateDocSpaceNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
	})
	//删除搜索索引
	go search_dao.DocIndexDao.Remove(req.DocId)
	return ret.(*project_doc_api.RemoveDocResponse), nil
}

// 开始更新文档内容
func (apiImpl *ProjectDocApiImpl) StartUpdateDoc(ctx context.Context, req *project_doc_api.StartUpdateDocRequest) (*project_doc_api.StartUpdateDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	canWrite := false
	for _, userId := range docItem.BaseInfo.DocPerm.ExtraWriteUserIdList {
		if userId == sessionItem.UserId {
			canWrite = true
			break
		}
	}

	if docItem.BaseInfo.DocPerm.WriteForAll {
		canWrite = true
	}

	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		canWrite = true
	}
	if !canWrite {
		return &project_doc_api.StartUpdateDocResponse{
			Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查是否有其他人在编辑

	editInfo, ok := dao.CacheDao.GetDocEdit(ctx, req.DocId)
	if ok {
		if editInfo.ProjectId != req.ProjectId || editInfo.DocSpaceId != req.DocSpaceId || editInfo.EditUserId != sessionItem.UserId {
			return &project_doc_api.StartUpdateDocResponse{
				Code:   project_doc_api.StartUpdateDocResponse_CODE_NO_PERMISSION, //FIXME
				ErrMsg: "没有权限",
			}, nil
		}
	}

	//创建cache对象
	err = dao.CacheDao.SetDocEdit(ctx, &dao.DocEditDbItem{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
		DocId:      req.DocId,
		EditUserId: sessionItem.UserId,
	})
	if err != nil {
		return nil, err
	}
	return &project_doc_api.StartUpdateDocResponse{
		Code: project_doc_api.StartUpdateDocResponse_CODE_OK,
	}, nil
}

// 持续更新文档内容(心跳)
func (apiImpl *ProjectDocApiImpl) KeepUpdateDoc(ctx context.Context, req *project_doc_api.KeepUpdateDocRequest) (*project_doc_api.KeepUpdateDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.KeepUpdateDocResponse{
			Code:       project_doc_api.KeepUpdateDocResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			KeepUpdate: false,
		}, nil
	}
	editInfo, ok := dao.CacheDao.GetDocEdit(ctx, req.DocId)
	if !ok {
		return &project_doc_api.KeepUpdateDocResponse{
			Code:       project_doc_api.KeepUpdateDocResponse_CODE_OK,
			KeepUpdate: false,
		}, nil
	}
	if editInfo.EditUserId != sessionItem.UserId {
		return &project_doc_api.KeepUpdateDocResponse{
			Code:       project_doc_api.KeepUpdateDocResponse_CODE_OK,
			KeepUpdate: false,
		}, nil
	}
	dao.CacheDao.KeepDocEdit(ctx, req.DocId)
	return &project_doc_api.KeepUpdateDocResponse{
		Code:       project_doc_api.KeepUpdateDocResponse_CODE_OK,
		KeepUpdate: true,
	}, nil
}

func (apiImpl *ProjectDocApiImpl) UpdateTagIdList(ctx context.Context, req *project_doc_api.UpdateTagIdListRequest) (*project_doc_api.UpdateTagIdListResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.UpdateTagIdListResponse{
			Code:   project_doc_api.UpdateTagIdListResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.UpdateTagIdListResponse{
			Code:   project_doc_api.UpdateTagIdListResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.UpdateTagIdListResponse{
			Code:   project_doc_api.UpdateTagIdListResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_doc_api.UpdateTagIdListResponse{
			Code:   project_doc_api.UpdateTagIdListResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.UpdateTagIdListResponse{
			Code:   project_doc_api.UpdateTagIdListResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.UpdateTagIdListResponse{
			Code:   project_doc_api.UpdateTagIdListResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	userPerm := apiImpl.calcUserPerm(sessionItem.UserId, projectItem, roleItem, docItem)
	if !userPerm.CanUpdate {
		return &project_doc_api.UpdateTagIdListResponse{
			Code:   project_doc_api.UpdateTagIdListResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查标签是否合法
	tagItemList, err := project_dao.TagInfoDao.List(ctx, req.ProjectId, project_api.TAG_SCOPE_TYPE_TAG_SCOPE_DOC)
	if err != nil {
		return nil, err
	}
	tagItemMap := map[string]*project_dao.TagInfoDbItem{}
	for _, tagItem := range tagItemList {
		tagItemMap[tagItem.TagId] = tagItem
	}
	for _, tagId := range req.TagIdList {
		_, ok := tagItemMap[tagId]
		if !ok {
			return &project_doc_api.UpdateTagIdListResponse{
				Code:   project_doc_api.UpdateTagIdListResponse_CODE_NO_TAG,
				ErrMsg: "标签不存在",
			}, nil
		}
	}

	oldTagList := []*events_doc.TagInfo{}
	newTagList := []*events_doc.TagInfo{}

	for _, tagId := range docItem.BaseInfo.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			oldTagList = append(oldTagList, &events_doc.TagInfo{
				TagId:   tagId,
				TagName: tagItem.TagName,
			})
		}
	}
	for _, tagId := range req.TagIdList {
		tagItem, ok := tagItemMap[tagId]
		if ok {
			newTagList = append(newTagList, &events_doc.TagInfo{
				TagId:   tagId,
				TagName: tagItem.TagName,
			})
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocDao.UpdateTagIdList(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId, sessionItem.UserId, req.TagIdList)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.UpdateTagIdListResponse{
			Code: project_doc_api.UpdateTagIdListResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateTagEvent(sessionItem, projectItem, docSpaceItem, docItem, oldTagList, newTagList)
	//发送通知
	notice := &notices_doc.UpdateDocNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
		DocId:      req.DocId,
	}
	if docItem.BaseInfo.DocPerm.ReadForAll {
		api_common.SendNoticeToProjectScope(ctx, req.ProjectId, notice)
	} else {
		for _, userId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			api_common.SendNoticeToUser(ctx, userId, notice)
		}
	}
	return ret.(*project_doc_api.UpdateTagIdListResponse), nil
}
