package project_sprit_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_doc"
	"jihulab.com/linksaas/proto-gen-go/project_entry_api"
	"jihulab.com/linksaas/proto-gen-go/project_sprit_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectSpritApiImpl) LinkDoc(ctx context.Context, req *project_sprit_api.LinkDocRequest) (*project_sprit_api.LinkDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.LinkDocResponse{
			Code:   project_sprit_api.LinkDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.LinkDocResponse{
			Code:   project_sprit_api.LinkDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.LinkDocResponse{
			Code:   project_sprit_api.LinkDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_sprit_api.LinkDocResponse{
			Code:   project_sprit_api.LinkDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := issue_dao.SpritLinkDocDao.Exist(ctx, req.ProjectId, req.SpritId, req.DocId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_sprit_api.LinkDocResponse{
			Code: project_sprit_api.LinkDocResponse_CODE_OK,
		}, nil
	}
	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.LinkDocResponse{
			Code:   project_sprit_api.LinkDocResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}
	//检查文档是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.DocId, req.ProjectId)
	if err != nil {
		return &project_sprit_api.LinkDocResponse{
			Code:   project_sprit_api.LinkDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC) {
		return &project_sprit_api.LinkDocResponse{
			Code:   project_sprit_api.LinkDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.SpritLinkDocDao.Insert(sessCtx, &issue_dao.SpritLinkDocDbItem{
			ProjectId:  req.ProjectId,
			SpritId:    req.SpritId,
			DocId:      req.DocId,
			LinkUserId: sessionItem.UserId,
			LinkTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_sprit_api.LinkDocResponse{
			Code: project_sprit_api.LinkDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addLinkDocEvent(sessionItem, projectItem, spritItem, entryItem)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_doc.LinkSpritNotice{
		ProjectId: req.ProjectId,
		SpritId:   req.SpritId,
		DocId:     req.DocId,
	})
	return ret.(*project_sprit_api.LinkDocResponse), nil
}

func (apiImpl *ProjectSpritApiImpl) CancelLinkDoc(ctx context.Context, req *project_sprit_api.CancelLinkDocRequest) (*project_sprit_api.CancelLinkDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.CancelLinkDocResponse{
			Code:   project_sprit_api.CancelLinkDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.CancelLinkDocResponse{
			Code:   project_sprit_api.CancelLinkDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.CancelLinkDocResponse{
			Code:   project_sprit_api.CancelLinkDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_sprit_api.CancelLinkDocResponse{
			Code:   project_sprit_api.CancelLinkDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	exist, err := issue_dao.SpritLinkDocDao.Exist(ctx, req.ProjectId, req.SpritId, req.DocId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_sprit_api.CancelLinkDocResponse{
			Code: project_sprit_api.CancelLinkDocResponse_CODE_OK,
		}, nil
	}

	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.CancelLinkDocResponse{
			Code:   project_sprit_api.CancelLinkDocResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}

	//检查文档是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.DocId, req.ProjectId)
	if err != nil {
		return &project_sprit_api.CancelLinkDocResponse{
			Code:   project_sprit_api.CancelLinkDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC) {
		return &project_sprit_api.CancelLinkDocResponse{
			Code:   project_sprit_api.CancelLinkDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.SpritLinkDocDao.Remove(sessCtx, req.ProjectId, req.SpritId, req.DocId)
		if err != nil {
			return nil, err
		}
		return &project_sprit_api.CancelLinkDocResponse{
			Code: project_sprit_api.CancelLinkDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCancelLinkDocEvent(sessionItem, projectItem, spritItem, entryItem)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_doc.CancelLinkSpritNotice{
		ProjectId: req.ProjectId,
		SpritId:   req.SpritId,
		DocId:     req.DocId,
	})
	return ret.(*project_sprit_api.CancelLinkDocResponse), nil
}

func (apiImpl *ProjectSpritApiImpl) ListLinkDoc(ctx context.Context, req *project_sprit_api.ListLinkDocRequest) (*project_sprit_api.ListLinkDocResponse, error) {
	emptyList := []*project_sprit_api.LinkDocInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.ListLinkDocResponse{
			Code:     project_sprit_api.ListLinkDocResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.ListLinkDocResponse{
			Code:     project_sprit_api.ListLinkDocResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.ListLinkDocResponse{
			Code:     project_sprit_api.ListLinkDocResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := issue_dao.SpritDao.Exist(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_sprit_api.ListLinkDocResponse{
			Code:     project_sprit_api.ListLinkDocResponse_CODE_NO_SPRIT,
			ErrMsg:   "迭代不存在",
			InfoList: emptyList,
		}, nil
	}

	linkDocItemList, err := issue_dao.SpritLinkDocDao.ListBySprit(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return nil, err
	}
	docIdList := []string{}
	memberUserIdList := []string{}
	for _, linkDocItem := range linkDocItemList {
		docIdList = append(docIdList, linkDocItem.DocId)
		memberUserIdList = append(memberUserIdList, linkDocItem.LinkUserId)
	}

	entryItemList, err := project_entry_dao.EntryDao.ListById(ctx, docIdList)
	if err != nil {
		return nil, err
	}
	entryItemMap := map[string]*project_entry_dao.EntryInfoDbItem{}
	for _, entryItem := range entryItemList {
		if entryItem.ProjectId != req.ProjectId {
			continue
		}
		entryItemMap[entryItem.EntryId] = entryItem
	}

	//获取成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}

	infoList := []*project_sprit_api.LinkDocInfo{}
	for _, linkDocItem := range linkDocItemList {
		entryItem, ok := entryItemMap[linkDocItem.DocId]
		if !ok {
			continue
		}
		info := linkDocItem.ToLinkDocInfo(entryItem.EntryTitle)
		memberInfo, ok := memberInfoMap[linkDocItem.LinkUserId]
		if ok {
			info.LinkDisplayName = memberInfo.DisplayName
			info.LinkLogoUri = memberInfo.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &project_sprit_api.ListLinkDocResponse{
		Code:     project_sprit_api.ListLinkDocResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *ProjectSpritApiImpl) GetLinkDoc(ctx context.Context, req *project_sprit_api.GetLinkDocRequest) (*project_sprit_api.GetLinkDocResponse, error) {
	emptyInfo := &project_sprit_api.LinkDocInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.GetLinkDocResponse{
			Code:   project_sprit_api.GetLinkDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.GetLinkDocResponse{
			Code:   project_sprit_api.GetLinkDocResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.GetLinkDocResponse{
			Code:   project_sprit_api.GetLinkDocResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := issue_dao.SpritDao.Exist(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_sprit_api.GetLinkDocResponse{
			Code:   project_sprit_api.GetLinkDocResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
			Info:   emptyInfo,
		}, nil
	}

	linkDocItem, err := issue_dao.SpritLinkDocDao.Get(ctx, req.ProjectId, req.SpritId, req.DocId)
	if err != nil {
		return &project_sprit_api.GetLinkDocResponse{
			Code:   project_sprit_api.GetLinkDocResponse_CODE_NO_LINK,
			ErrMsg: "关联关系不存在",
			Info:   emptyInfo,
		}, nil
	}
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.DocId, req.ProjectId)
	if err != nil {
		return &project_sprit_api.GetLinkDocResponse{
			Code:   project_sprit_api.GetLinkDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			Info:   emptyInfo,
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DOC) {
		return &project_sprit_api.GetLinkDocResponse{
			Code:   project_sprit_api.GetLinkDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			Info:   emptyInfo,
		}, nil
	}
	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{linkDocItem.LinkUserId})
	if err != nil {
		return nil, err
	}
	info := linkDocItem.ToLinkDocInfo(entryItem.EntryTitle)
	if len(memberInfoList) > 0 {
		info.LinkDisplayName = memberInfoList[0].DisplayName
		info.LinkLogoUri = memberInfoList[0].LogoUri
	}
	return &project_sprit_api.GetLinkDocResponse{
		Code: project_sprit_api.GetLinkDocResponse_CODE_OK,
		Info: info,
	}, nil
}
