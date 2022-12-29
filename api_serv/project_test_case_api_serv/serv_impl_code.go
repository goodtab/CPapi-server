package project_test_case_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
	"jihulab.com/linksaas/server/api-server/utils"
	"jihulab.com/linksaas/server/extension-proto-gen-go/extension_test_code_api"
)

func (apiImpl *ProjectTestCaseApiImpl) ListLang(ctx context.Context, req *project_test_case_api.ListLangRequest) (*project_test_case_api.ListLangResponse, error) {
	emptyList := []string{}

	if apiImpl.remoteAddr == "" {
		return &project_test_case_api.ListLangResponse{
			Code:     project_test_case_api.ListLangResponse_CODE_NO_TEST_CODE_SERVER,
			ErrMsg:   "未配置测试代码生成服务",
			LangList: emptyList,
		}, nil
	}
	conn, err := utils.ConnGrpc(apiImpl.remoteAddr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := extension_test_code_api.NewExtensionTestCodeApiClient(conn)
	res, err := client.ListLang(ctx, &extension_test_code_api.ListLangRequest{})
	if err != nil {
		return nil, err
	}
	return &project_test_case_api.ListLangResponse{
		Code:     project_test_case_api.ListLangResponse_CODE_OK,
		LangList: res.LangList,
	}, nil
}

func (apiImpl *ProjectTestCaseApiImpl) ListFrameWork(ctx context.Context, req *project_test_case_api.ListFrameWorkRequest) (*project_test_case_api.ListFrameWorkResponse, error) {
	emptyList := []string{}

	if apiImpl.remoteAddr == "" {
		return &project_test_case_api.ListFrameWorkResponse{
			Code:          project_test_case_api.ListFrameWorkResponse_CODE_NO_TEST_CODE_SERVER,
			ErrMsg:        "未配置测试代码生成服务",
			FrameWorkList: emptyList,
		}, nil
	}
	conn, err := utils.ConnGrpc(apiImpl.remoteAddr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := extension_test_code_api.NewExtensionTestCodeApiClient(conn)
	res, err := client.ListFrameWork(ctx, &extension_test_code_api.ListFrameWorkRequest{Lang: req.Lang})
	if err != nil {
		return nil, err
	}
	return &project_test_case_api.ListFrameWorkResponse{
		Code:          project_test_case_api.ListFrameWorkResponse_CODE_OK,
		FrameWorkList: res.FrameWorkList,
	}, nil
}

func (apiImpl *ProjectTestCaseApiImpl) GenTestCode(ctx context.Context, req *project_test_case_api.GenTestCodeRequest) (*project_test_case_api.GenTestCodeResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.GenTestCodeResponse{
			Code:   project_test_case_api.GenTestCodeResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.GenTestCodeResponse{
			Code:   project_test_case_api.GenTestCodeResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.GenTestCodeResponse{
			Code:   project_test_case_api.GenTestCodeResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	//获取测试用例信息
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.GenTestCodeResponse{
			Code:   project_test_case_api.GenTestCodeResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.GenTestCodeResponse{
			Code:   project_test_case_api.GenTestCodeResponse_CODE_NOT_TEST_CASE,
			ErrMsg: "节点不是测试用例节点",
		}, nil
	}
	//获取验证规则信息
	ruleItemList, err := test_case_dao.RuleDao.ListByEntry(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	//获取验证指标信息
	metricItemList, err := test_case_dao.MetricDao.ListByEntry(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	//获得访问令牌
	accessToken := ""
	tokenItem, err := project_dao.LocalTokenDao.Get(ctx, req.ProjectId)
	if err == nil {
		accessToken = tokenItem.Token
	}

	if apiImpl.remoteAddr == "" {
		return &project_test_case_api.GenTestCodeResponse{
			Code:   project_test_case_api.GenTestCodeResponse_CODE_NO_TEST_CODE_SERVER,
			ErrMsg: "未配置测试代码生成服务",
		}, nil
	}
	conn, err := utils.ConnGrpc(apiImpl.remoteAddr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := extension_test_code_api.NewExtensionTestCodeApiClient(conn)
	ruleList := []*extension_test_code_api.RuleInfo{}
	for _, ruleItem := range ruleItemList {
		ruleList = append(ruleList, &extension_test_code_api.RuleInfo{
			Desc:         ruleItem.BasicRule.Desc,
			PreCondition: ruleItem.BasicRule.PreCondition,
			ExpectResult: ruleItem.BasicRule.ExpectResult,
		})
	}
	metricList := []*extension_test_code_api.MetricInfo{}
	for _, metricItem := range metricItemList {
		metricList = append(metricList, &extension_test_code_api.MetricInfo{
			Desc:  metricItem.BasicMetric.Desc,
			Value: metricItem.BasicMetric.Value,
		})
	}
	res, err := client.GenTestCode(ctx, &extension_test_code_api.GenTestCodeRequest{
		TestCaseId:    req.EntryId,
		Title:         entryItem.Title,
		TestCaseIndex: entryItem.TestCaseIndex,
		RuleList:      ruleList,
		MetricList:    metricList,
		ProjectId:     req.ProjectId,
		AccessToken:   accessToken,
		Lang:          req.Lang,
		FrameWork:     req.FrameWork,
	})
	if err != nil {
		return nil, err
	}
	return &project_test_case_api.GenTestCodeResponse{
		Code:    project_test_case_api.GenTestCodeResponse_CODE_OK,
		GenCode: res.Code,
	}, nil
}
