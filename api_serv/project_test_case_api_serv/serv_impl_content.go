package project_test_case_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectTestCaseApiImpl) SetTestContent(ctx context.Context, req *project_test_case_api.SetTestContentRequest) (*project_test_case_api.SetTestContentResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.SetTestContentResponse{
			Code:   project_test_case_api.SetTestContentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.SetTestContentResponse{
			Code:   project_test_case_api.SetTestContentResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.SetTestContentResponse{
			Code:   project_test_case_api.SetTestContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.SetTestContentResponse{
			Code:   project_test_case_api.SetTestContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查entry
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.SetTestContentResponse{
			Code:   project_test_case_api.SetTestContentResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.SetTestContentResponse{
			Code:   project_test_case_api.SetTestContentResponse_CODE_NOT_TEST_CASE,
			ErrMsg: "节点不是测试用例",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		exist, err := test_case_dao.ContentDao.Exist(sessCtx, req.ProjectId, req.EntryId)
		if err != nil {
			return nil, err
		}
		if exist {
			err = test_case_dao.ContentDao.UpdateContent(sessCtx, req.ProjectId, req.EntryId, req.Content, nowTime, sessionItem.UserId)
			if err != nil {
				return nil, err
			}
		} else {
			err = test_case_dao.ContentDao.Insert(sessCtx, &test_case_dao.ContentDbItem{
				EntryId:      req.EntryId,
				ProjectId:    req.ProjectId,
				Content:      req.Content,
				CreateTime:   nowTime,
				CreateUserId: sessionItem.UserId,
				UpdateTime:   nowTime,
				UpdateUserId: sessionItem.UserId,
			})
			if err != nil {
				return nil, err
			}
		}
		return &project_test_case_api.SetTestContentResponse{
			Code: project_test_case_api.SetTestContentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateContentEvent(sessionItem, projectItem, entryItem)
	return ret.(*project_test_case_api.SetTestContentResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) GetTestContent(ctx context.Context, req *project_test_case_api.GetTestContentRequest) (*project_test_case_api.GetTestContentResponse, error) {
	emptyContent := &project_test_case_api.EntryContent{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.GetTestContentResponse{
			Code:         project_test_case_api.GetTestContentResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			EntryContent: emptyContent,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.GetTestContentResponse{
			Code:         project_test_case_api.GetTestContentResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			EntryContent: emptyContent,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.GetTestContentResponse{
			Code:         project_test_case_api.GetTestContentResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			EntryContent: emptyContent,
		}, nil
	} else if err != nil {
		return nil, err
	}
	//检查entry
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.GetTestContentResponse{
			Code:         project_test_case_api.GetTestContentResponse_CODE_NO_ENTRY,
			ErrMsg:       "节点不存在",
			EntryContent: emptyContent,
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.GetTestContentResponse{
			Code:         project_test_case_api.GetTestContentResponse_CODE_NOT_TEST_CASE,
			ErrMsg:       "节点不是测试用例",
			EntryContent: emptyContent,
		}, nil
	}

	contentItem, err := test_case_dao.ContentDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.GetTestContentResponse{
			Code:         project_test_case_api.GetTestContentResponse_CODE_NO_CONTENT,
			ErrMsg:       "测试用例内容不存在",
			EntryContent: emptyContent,
		}, nil
	}
	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{contentItem.CreateUserId, contentItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	content := contentItem.ToEntryContent()
	createMember, ok := memberInfoMap[contentItem.CreateUserId]
	if ok {
		content.CreateDisplayName = createMember.DisplayName
		content.CreateLogoUri = createMember.LogoUri
	}
	updateMember, ok := memberInfoMap[contentItem.UpdateUserId]
	if ok {
		content.UpdateDisplayName = updateMember.DisplayName
		content.UpdateLogoUri = updateMember.LogoUri
	}
	return &project_test_case_api.GetTestContentResponse{
		Code:         project_test_case_api.GetTestContentResponse_CODE_OK,
		EntryContent: content,
	}, nil
}
