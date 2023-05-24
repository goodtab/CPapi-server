package project_doc_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_doc"
	"jihulab.com/linksaas/proto-gen-go/project_api"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/search_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

// 列出回收站文件
func (apiImpl *ProjectDocApiImpl) ListDocKeyInRecycle(ctx context.Context, req *project_doc_api.ListDocKeyInRecycleRequest) (*project_doc_api.ListDocKeyInRecycleResponse, error) {
	emptyList := []*project_doc_api.DocKey{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.ListDocKeyInRecycleResponse{
			Code:       project_doc_api.ListDocKeyInRecycleResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			DocKeyList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.ListDocKeyInRecycleResponse{
			Code:       project_doc_api.ListDocKeyInRecycleResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			DocKeyList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.ListDocKeyInRecycleResponse{
			Code:       project_doc_api.ListDocKeyInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			DocKeyList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//只有管理员可以查看回收站
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.ListDocKeyInRecycleResponse{
			Code:       project_doc_api.ListDocKeyInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			DocKeyList: emptyList,
		}, nil
	}
	count, err := project_doc_dao.DocRecycleDao.Count(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	docItemList, err := project_doc_dao.DocRecycleDao.List(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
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
		docKey := docItem.ToDocKey(&project_doc_api.UserPerm{
			CanRemove: true,
		})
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
		docKeyList = append(docKeyList, docKey)
	}
	return &project_doc_api.ListDocKeyInRecycleResponse{
		Code:       project_doc_api.ListDocKeyInRecycleResponse_CODE_OK,
		TotalCount: count,
		DocKeyList: docKeyList,
	}, nil
}

func (apiImpl *ProjectDocApiImpl) GetDocKeyInRecycle(ctx context.Context, req *project_doc_api.GetDocKeyInRecycleRequest) (*project_doc_api.GetDocKeyInRecycleResponse, error) {
	emptyDocKey := &project_doc_api.DocKey{
		TagInfoList: []*project_doc_api.DocTag{},
		UserPerm:    &project_doc_api.UserPerm{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.GetDocKeyInRecycleResponse{
			Code:   project_doc_api.GetDocKeyInRecycleResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			DocKey: emptyDocKey,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.GetDocKeyInRecycleResponse{
			Code:   project_doc_api.GetDocKeyInRecycleResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			DocKey: emptyDocKey,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.GetDocKeyInRecycleResponse{
			Code:   project_doc_api.GetDocKeyInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			DocKey: emptyDocKey,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//只有管理员可以查看回收站
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.GetDocKeyInRecycleResponse{
			Code:   project_doc_api.GetDocKeyInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			DocKey: emptyDocKey,
		}, nil
	}
	exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, false, false) //不判断删除标记
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_doc_api.GetDocKeyInRecycleResponse{
			Code:   project_doc_api.GetDocKeyInRecycleResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
			DocKey: emptyDocKey,
		}, nil
	}
	docItem, err := project_doc_dao.DocRecycleDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.GetDocKeyInRecycleResponse{
			Code:   project_doc_api.GetDocKeyInRecycleResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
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

	docKey := docItem.ToDocKey(&project_doc_api.UserPerm{
		CanRemove: true,
	})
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
	return &project_doc_api.GetDocKeyInRecycleResponse{
		Code:   project_doc_api.GetDocKeyInRecycleResponse_CODE_OK,
		DocKey: docKey,
	}, nil
}

// 从回收站读取文件
func (apiImpl *ProjectDocApiImpl) GetDocInRecycle(ctx context.Context, req *project_doc_api.GetDocInRecycleRequest) (*project_doc_api.GetDocInRecycleResponse, error) {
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
		return &project_doc_api.GetDocInRecycleResponse{
			Code:   project_doc_api.GetDocInRecycleResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Doc:    emptyDoc,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.GetDocInRecycleResponse{
			Code:   project_doc_api.GetDocInRecycleResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Doc:    emptyDoc,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.GetDocInRecycleResponse{
			Code:   project_doc_api.GetDocInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Doc:    emptyDoc,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//只有管理员可以查看回收站
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.GetDocInRecycleResponse{
			Code:   project_doc_api.GetDocInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Doc:    emptyDoc,
		}, nil
	}
	if req.DocSpaceId != "" {
		exist, err := project_doc_dao.DocSpaceDao.Exist(ctx, req.ProjectId, req.DocSpaceId, false, false) //不判断删除标记
		if err != nil {
			return nil, err
		}
		if !exist {
			return &project_doc_api.GetDocInRecycleResponse{
				Code:   project_doc_api.GetDocInRecycleResponse_CODE_NO_DOC_SPACE,
				ErrMsg: "文档空间不存在",
				Doc:    emptyDoc,
			}, nil
		}
	}
	docItem, err := project_doc_dao.DocRecycleDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.GetDocInRecycleResponse{
			Code:   project_doc_api.GetDocInRecycleResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			Doc:    emptyDoc,
		}, nil
	}
	contentItem, err := project_doc_dao.DocContentDao.Get(ctx, req.DocId)
	if err != nil {
		return &project_doc_api.GetDocInRecycleResponse{
			Code:   project_doc_api.GetDocInRecycleResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			Doc:    emptyDoc,
		}, nil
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

	doc := docItem.ToDoc(contentItem.Content, &project_doc_api.UserPerm{})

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

	return &project_doc_api.GetDocInRecycleResponse{
		Code: project_doc_api.GetDocInRecycleResponse_CODE_OK,
		Doc:  doc,
	}, nil
}

// 从回收站删除文件
func (apiImpl *ProjectDocApiImpl) RemoveDocInRecycle(ctx context.Context, req *project_doc_api.RemoveDocInRecycleRequest) (*project_doc_api.RemoveDocInRecycleResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.RemoveDocInRecycleResponse{
			Code:   project_doc_api.RemoveDocInRecycleResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.RemoveDocInRecycleResponse{
			Code:   project_doc_api.RemoveDocInRecycleResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.RemoveDocInRecycleResponse{
			Code:   project_doc_api.RemoveDocInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//只有管理员可以查看回收站
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.RemoveDocInRecycleResponse{
			Code:   project_doc_api.RemoveDocInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, false, false)
	if err != nil {
		return &project_doc_api.RemoveDocInRecycleResponse{
			Code:   project_doc_api.RemoveDocInRecycleResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocRecycleDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.RemoveDocInRecycleResponse{
			Code: project_doc_api.RemoveDocInRecycleResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_doc_dao.DocRecycleDao.Remove(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId)
		if err != nil {
			return nil, err
		}
		err = project_doc_dao.WatchInfoDao.RemoveByDoc(sessCtx, req.ProjectId, req.DocId)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.RemoveDocInRecycleResponse{
			Code: project_doc_api.RemoveDocInRecycleResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveDocEvent(sessionItem, req, projectItem, docSpaceItem, docItem)
	//只发送给管理员
	api_common.SendNoticeToProjectAdminScope(ctx, req.ProjectId, &notices_doc.RemoveDocInRecycleNotice{
		ProjectId:  req.ProjectId,
		DocSpaceId: req.DocSpaceId,
		DocId:      req.DocId,
	})
	return ret.(*project_doc_api.RemoveDocInRecycleResponse), nil
}

// 从回收站恢复文件
func (apiImpl *ProjectDocApiImpl) RecoverDocInRecycle(ctx context.Context, req *project_doc_api.RecoverDocInRecycleRequest) (*project_doc_api.RecoverDocInRecycleResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_doc_api.RecoverDocInRecycleResponse{
			Code:   project_doc_api.RecoverDocInRecycleResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_doc_api.RecoverDocInRecycleResponse{
			Code:   project_doc_api.RecoverDocInRecycleResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_doc_api.RecoverDocInRecycleResponse{
			Code:   project_doc_api.RecoverDocInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	//只有管理员可以查看回收站
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_doc_api.RecoverDocInRecycleResponse{
			Code:   project_doc_api.RecoverDocInRecycleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	docSpaceItem, err := project_doc_dao.DocSpaceDao.Get(ctx, req.ProjectId, req.DocSpaceId, false, false) //不判断删除标记
	if err != nil {
		return &project_doc_api.RecoverDocInRecycleResponse{
			Code:   project_doc_api.RecoverDocInRecycleResponse_CODE_NO_DOC_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	docItem, err := project_doc_dao.DocRecycleDao.Get(ctx, req.ProjectId, req.DocSpaceId, req.DocId)
	if err != nil {
		return &project_doc_api.RecoverDocInRecycleResponse{
			Code:   project_doc_api.RecoverDocInRecycleResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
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
		//去除文档空间删除标记
		err = project_doc_dao.DocSpaceDao.UpdateRemoveFlag(sessCtx, req.ProjectId, req.DocSpaceId, false)
		if err != nil {
			return nil, err
		}
		//写入文档
		err = project_doc_dao.DocDao.Insert(sessCtx, docItem)
		if err != nil {
			return nil, err
		}
		//删除回收站文档
		err = project_doc_dao.DocRecycleDao.Remove(sessCtx, req.ProjectId, req.DocSpaceId, req.DocId)
		if err != nil {
			return nil, err
		}
		//增加文档空间文档数
		err = project_doc_dao.DocSpaceDao.IncDocCount(sessCtx, req.ProjectId, req.DocSpaceId)
		if err != nil {
			return nil, err
		}
		return &project_doc_api.RecoverDocInRecycleResponse{
			Code: project_doc_api.RecoverDocInRecycleResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRecoverDocEvent(sessionItem, req, projectItem, docSpaceItem, docItem)
	notice := &notices_doc.RecoverDocInRecycleNotice{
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
	//更新搜索索引
	go search_dao.DocIndexDao.Update(req.DocId, &search_dao.DocIndexDbItem{
		ProjectId:     req.ProjectId,
		TimeStamp:     docItem.UpdateTime,
		Title:         docItem.BaseInfo.Title,
		Content:       contentItem.Content,
		DocSpaceId:    docItem.DocSpaceId,
		ReadForAll:    docItem.BaseInfo.DocPerm.ReadForAll,
		ExtraUserList: docItem.BaseInfo.DocPerm.ExtraReadUserIdList,
	})
	return ret.(*project_doc_api.RecoverDocInRecycleResponse), nil
}
