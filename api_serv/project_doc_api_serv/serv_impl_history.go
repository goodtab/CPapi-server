package project_doc_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_doc"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/search_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

// 列出文档历史版本
func (apiImpl *ProjectDocApiImpl) ListDocKeyHistory(ctx context.Context, req *project_doc_api.ListDocKeyHistoryRequest) (*project_doc_api.ListDocKeyHistoryResponse, error) {
	emptyList := []*project_doc_api.DocKeyHistory{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.ListDocKeyHistoryResponse{
			Code:        project_doc_api.ListDocKeyHistoryResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			HistoryList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.ListDocKeyHistoryResponse{
			Code:        project_doc_api.ListDocKeyHistoryResponse_CODE_NO_PROJECT,
			ErrMsg:      "项目不存在",
			HistoryList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.ListDocKeyHistoryResponse{
			Code:        project_doc_api.ListDocKeyHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			HistoryList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.ListDocKeyHistoryResponse{
			Code:        project_doc_api.ListDocKeyHistoryResponse_CODE_NO_DOC_SPACE,
			ErrMsg:      "文档空间不存在",
			HistoryList: emptyList,
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.ListDocKeyHistoryResponse{
			Code:        project_doc_api.ListDocKeyHistoryResponse_CODE_NO_DOC,
			ErrMsg:      "文档不存在",
			HistoryList: emptyList,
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
		return &project_doc_api.ListDocKeyHistoryResponse{
			Code:        project_doc_api.ListDocKeyHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			HistoryList: emptyList,
		}, nil
	}
	//读取最后10条历史
	itemList, err := project_doc_dao.ContentHistoryDao.ListLastTimeStamp(ctx, req.DocId, 10)
	if err != nil {
		return nil, err
	}
	//补全用户信息
	memberUserIdList := []string{}
	for _, item := range itemList {
		memberUserIdList = append(memberUserIdList, item.UpdateUserId)
	}
	memberUserIdList = append(memberUserIdList, docItem.CreateUserId)

	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	historyList := []*project_doc_api.DocKeyHistory{}
	for _, item := range itemList {
		historyItem := &project_doc_api.DocKeyHistory{
			HistoryId:    item.HistoryId,
			TimeStamp:    item.TimeStamp,
			UpdateUserId: item.UpdateUserId,
			DocKey:       docItem.ToDocKey(&project_doc_api.UserPerm{}),
		}
		historyItem.DocKey.UpdateTime = item.TimeStamp
		historyItem.DocKey.UpdateUserId = item.UpdateUserId
		createMember, ok := memberInfoMap[docItem.CreateUserId]
		if ok {
			historyItem.DocKey.CreateDisplayName = createMember.DisplayName
			historyItem.DocKey.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[item.UpdateUserId]
		if ok {
			historyItem.DocKey.UpdateDisplayName = updateMember.DisplayName
			historyItem.DocKey.UpdateLogoUri = updateMember.LogoUri
		}
		historyList = append(historyList, historyItem)
	}
	return &project_doc_api.ListDocKeyHistoryResponse{
		Code:        project_doc_api.ListDocKeyHistoryResponse_CODE_OK,
		HistoryList: historyList,
	}, nil
}

// 恢复文档到历史版本
func (apiImpl *ProjectDocApiImpl) GetDocInHistory(ctx context.Context, req *project_doc_api.GetDocInHistoryRequest) (*project_doc_api.GetDocInHistoryResponse, error) {
	emptyDoc := &project_doc_api.Doc{
		BaseInfo: &project_doc_api.BaseDoc{
			// TagList: []string{},
			DocPerm: &project_doc_api.DocPerm{
				ExtraReadUserIdList:  []string{},
				ExtraWriteUserIdList: []string{},
			},
		},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.GetDocInHistoryResponse{
			Code:   project_doc_api.GetDocInHistoryResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Doc:    emptyDoc,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.GetDocInHistoryResponse{
			Code:   project_doc_api.GetDocInHistoryResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Doc:    emptyDoc,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.GetDocInHistoryResponse{
			Code:   project_doc_api.GetDocInHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Doc:    emptyDoc,
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.GetDocInHistoryResponse{
			Code:   project_doc_api.GetDocInHistoryResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
			Doc:    emptyDoc,
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.GetDocInHistoryResponse{
			Code:   project_doc_api.GetDocInHistoryResponse_CODE_NO_DOC,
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
		return &project_doc_api.GetDocInHistoryResponse{
			Code:   project_doc_api.GetDocInHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Doc:    emptyDoc,
		}, nil
	}
	//读取历史内容
	historyItem, err := project_doc_dao.ContentHistoryDao.Get(ctx, req.HistoryId, req.DocId)
	if err != nil {
		return &project_doc_api.GetDocInHistoryResponse{
			Code:   project_doc_api.GetDocInHistoryResponse_CODE_NO_DOC_HISTORY,
			ErrMsg: "没有文档记录",
			Doc:    emptyDoc,
		}, nil
	}
	doc := docItem.ToDoc(historyItem.Content, &project_doc_api.UserPerm{})
	doc.UpdateTime = historyItem.TimeStamp
	doc.UpdateUserId = historyItem.UpdateUserId

	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{doc.CreateUserId, doc.UpdateUserId})
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	createMember, ok := memberInfoMap[doc.CreateUserId]
	if ok {
		doc.CreateDisplayName = createMember.DisplayName
		doc.CreateLogoUri = createMember.LogoUri
	}
	updateMember, ok := memberInfoMap[doc.UpdateUserId]
	if ok {
		doc.UpdateDisplayName = updateMember.DisplayName
		doc.UpdateLogoUri = updateMember.LogoUri
	}
	return &project_doc_api.GetDocInHistoryResponse{
		Code: project_doc_api.GetDocInHistoryResponse_CODE_OK,
		Doc:  doc,
	}, nil
}

func (apiImpl *ProjectDocApiImpl) RecoverDocInHistory(ctx context.Context, req *project_doc_api.RecoverDocInHistoryRequest) (*project_doc_api.RecoverDocInHistoryResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code:   project_doc_api.RecoverDocInHistoryResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code:   project_doc_api.RecoverDocInHistoryResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code:   project_doc_api.RecoverDocInHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, true, false)
	if err != nil {
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code:   project_doc_api.RecoverDocInHistoryResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code:   project_doc_api.RecoverDocInHistoryResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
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
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code:   project_doc_api.RecoverDocInHistoryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查编辑状态
	inEdit, err := dao.CacheDao.ExistDocEdit(ctx, req.DocId)
	if err != nil {
		return nil, err
	}
	if inEdit {
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code:   project_doc_api.RecoverDocInHistoryResponse_CODE_IN_EDIT,
			ErrMsg: "文档正在被编辑",
		}, nil
	}
	//读取历史内容
	historyItem, err := project_doc_dao.ContentHistoryDao.Get(ctx, req.HistoryId, req.DocId)
	if err != nil {
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code:   project_doc_api.RecoverDocInHistoryResponse_CODE_NO_DOC_HISTORY,
			ErrMsg: "没有文档记录",
		}, nil
	}
	contentItem, err := project_doc_dao.DocContentDao.Get(ctx, req.DocId)
	if err != nil {
		return nil, err
	}
	if contentItem.Content == historyItem.Content {
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code: project_doc_api.RecoverDocInHistoryResponse_CODE_OK,
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocContentDao.Update(sessCtx, req.DocId, historyItem.Content)
		if err != nil {
			return nil, err
		}
		err = project_doc_dao.DocDao.UpdateUpdateTime(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		err = project_doc_dao.ContentHistoryDao.Insert(sessCtx, &project_doc_dao.ContentHistoryDbItem{
			DocId:        req.DocId,
			TimeStamp:    nowTime,
			Content:      historyItem.Content,
			UpdateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		err = apiImpl.removeUnNeedHistory(sessCtx, req.DocId)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.RecoverDocInHistoryResponse{
			Code: project_doc_api.RecoverDocInHistoryResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件,最近1小时内的更新不记录，防止保存多次引起工作日志太多的问题。
	if (nowTime - docItem.UpdateTime) > (3600 * 1000) {
		apiImpl.addUpdateDocEvent(sessionItem, &project_doc_api.UpdateDocContentRequest{
			ProjectId:  req.ProjectId,
			DocSpaceId: req.DocSpaceId,
			DocId:      req.DocId,
			Title:      docItem.BaseInfo.Title,
			Content:    historyItem.Content,
		}, projectItem, docSpaceItem, docItem)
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
	go search_dao.DocIndexDao.Update(req.DocId, &search_dao.DocIndexDbItem{
		ProjectId:     req.ProjectId,
		TimeStamp:     time.Now().UnixNano() / 1e6,
		Title:         docItem.BaseInfo.Title,
		Content:       historyItem.Content,
		DocSpaceId:    req.DocSpaceId,
		ReadForAll:    docItem.BaseInfo.DocPerm.ReadForAll,
		ExtraUserList: docItem.BaseInfo.DocPerm.ExtraReadUserIdList,
	})
	return ret.(*project_doc_api.RecoverDocInHistoryResponse), nil
}

func (apiImpl *ProjectDocApiImpl) removeUnNeedHistory(ctx context.Context, docId string) error {
	itemList, err := project_doc_dao.ContentHistoryDao.ListLastTimeStamp(ctx, docId, 10)
	if err != nil {
		return err
	}
	if len(itemList) <= 1 {
		return nil
	}
	lastTimeStamp := itemList[0].TimeStamp
	removeTsList := []int64{}
	for _, item := range itemList[1:] {
		if lastTimeStamp-item.TimeStamp < 300*1000 {
			removeTsList = append(removeTsList, item.TimeStamp)
		}
	}
	if len(removeTsList) > 0 {
		err = project_doc_dao.ContentHistoryDao.RemoveByTimeStamp(ctx, docId, removeTsList)
		if err != nil {
			return err
		}
	}
	return nil
}

func (apiImpl *ProjectDocApiImpl) GetLastViewDoc(ctx context.Context, req *project_doc_api.GetLastViewDocRequest) (*project_doc_api.GetLastViewDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.GetLastViewDocResponse{
			Code:   project_doc_api.GetLastViewDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.GetLastViewDocResponse{
			Code:   project_doc_api.GetLastViewDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.GetLastViewDocResponse{
			Code:   project_doc_api.GetLastViewDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := project_doc_dao.LastViewDocDao.Exist(ctx, req.ProjectId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.GetLastViewDocResponse{
			Code: project_doc_api.GetLastViewDocResponse_CODE_OK,
		}, nil
	}
	lastViewItem, err := project_doc_dao.LastViewDocDao.Get(ctx, req.ProjectId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	//检查是否被删除了
	exist, err = project_doc_dao.DocDao.Exist(ctx, req.ProjectId, lastViewItem.DocSpaceId, lastViewItem.DocId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.GetLastViewDocResponse{
			Code: project_doc_api.GetLastViewDocResponse_CODE_OK,
		}, nil
	}
	return &project_doc_api.GetLastViewDocResponse{
		Code:       project_doc_api.GetLastViewDocResponse_CODE_OK,
		DocSpaceId: lastViewItem.DocSpaceId,
		DocId:      lastViewItem.DocId,
	}, nil
}
