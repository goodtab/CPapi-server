package project_test_case_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectTestCaseApiImpl) AddRule(ctx context.Context, req *project_test_case_api.AddRuleRequest) (*project_test_case_api.AddRuleResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.AddRuleResponse{
			Code:   project_test_case_api.AddRuleResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.AddRuleResponse{
			Code:   project_test_case_api.AddRuleResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.AddRuleResponse{
			Code:   project_test_case_api.AddRuleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.AddRuleResponse{
			Code:   project_test_case_api.AddRuleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.AddRuleResponse{
			Code:   project_test_case_api.AddRuleResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.AddRuleResponse{
			Code:   project_test_case_api.AddRuleResponse_CODE_NOT_TEST_CASE,
			ErrMsg: "节点不是测试用例节点",
		}, nil
	}

	ruleId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = test_case_dao.RuleDao.Insert(sessCtx, &test_case_dao.RuleDbItem{
			RuleId:    ruleId,
			EntryId:   req.EntryId,
			ProjectId: req.ProjectId,
			BasicRule: test_case_dao.BasicRuleDbItem{
				Desc:         req.BasicRule.Desc,
				PreCondition: req.BasicRule.PreCondition,
				ExpectResult: req.BasicRule.ExpectResult,
			},
			CreateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
			UpdateTime:   nowTime,
			UpdateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.AddRuleResponse{
			Code:   project_test_case_api.AddRuleResponse_CODE_OK,
			RuleId: ruleId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addAddRuleEvent(sessionItem, req, projectItem, entryItem, ruleId, nowTime)
	return ret.(*project_test_case_api.AddRuleResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) UpdateRule(ctx context.Context, req *project_test_case_api.UpdateRuleRequest) (*project_test_case_api.UpdateRuleResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.UpdateRuleResponse{
			Code:   project_test_case_api.UpdateRuleResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.UpdateRuleResponse{
			Code:   project_test_case_api.UpdateRuleResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.UpdateRuleResponse{
			Code:   project_test_case_api.UpdateRuleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.UpdateRuleResponse{
			Code:   project_test_case_api.UpdateRuleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.UpdateRuleResponse{
			Code:   project_test_case_api.UpdateRuleResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.UpdateRuleResponse{
			Code:   project_test_case_api.UpdateRuleResponse_CODE_NOT_TEST_CASE,
			ErrMsg: "节点不是测试用例节点",
		}, nil
	}
	//检查规则是否存在
	ruleItem, err := test_case_dao.RuleDao.Get(ctx, req.ProjectId, req.EntryId, req.RuleId)
	if err != nil {
		return &project_test_case_api.UpdateRuleResponse{
			Code:   project_test_case_api.UpdateRuleResponse_CODE_NO_RULE,
			ErrMsg: "验证规则不存在",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || ruleItem.CreateUserId == sessionItem.UserId) {
		return &project_test_case_api.UpdateRuleResponse{
			Code:   project_test_case_api.UpdateRuleResponse_CODE_NO_PERMISSION,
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
		err = test_case_dao.RuleDao.UpdateBasicRule(sessCtx, req.ProjectId, req.EntryId, req.RuleId,
			&test_case_dao.BasicRuleDbItem{
				Desc:         req.BasicRule.Desc,
				PreCondition: req.BasicRule.PreCondition,
				ExpectResult: req.BasicRule.ExpectResult,
			}, nowTime, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.UpdateRuleResponse{
			Code: project_test_case_api.UpdateRuleResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateRuleEvent(sessionItem, req, projectItem, entryItem, ruleItem, nowTime)
	return ret.(*project_test_case_api.UpdateRuleResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) RemoveRule(ctx context.Context, req *project_test_case_api.RemoveRuleRequest) (*project_test_case_api.RemoveRuleResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.RemoveRuleResponse{
			Code:   project_test_case_api.RemoveRuleResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.RemoveRuleResponse{
			Code:   project_test_case_api.RemoveRuleResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.RemoveRuleResponse{
			Code:   project_test_case_api.RemoveRuleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.RemoveRuleResponse{
			Code:   project_test_case_api.RemoveRuleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.RemoveRuleResponse{
			Code:   project_test_case_api.RemoveRuleResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	//检查规则是否存在
	ruleItem, err := test_case_dao.RuleDao.Get(ctx, req.ProjectId, req.EntryId, req.RuleId)
	if err != nil {
		return &project_test_case_api.RemoveRuleResponse{
			Code:   project_test_case_api.RemoveRuleResponse_CODE_NO_RULE,
			ErrMsg: "验证规则不存在",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || ruleItem.CreateUserId == sessionItem.UserId) {
		return &project_test_case_api.RemoveRuleResponse{
			Code:   project_test_case_api.RemoveRuleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = test_case_dao.RuleDao.Remove(sessCtx, req.ProjectId, req.EntryId, req.RuleId)
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.RemoveRuleResponse{
			Code: project_test_case_api.RemoveRuleResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveRuleEvent(sessionItem, projectItem, entryItem, ruleItem)
	return ret.(*project_test_case_api.RemoveRuleResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) ListRule(ctx context.Context, req *project_test_case_api.ListRuleRequest) (*project_test_case_api.ListRuleResponse, error) {
	emptyList := []*project_test_case_api.Rule{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.ListRuleResponse{
			Code:     project_test_case_api.ListRuleResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			RuleList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.ListRuleResponse{
			Code:     project_test_case_api.ListRuleResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			RuleList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.ListRuleResponse{
			Code:     project_test_case_api.ListRuleResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			RuleList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.ListRuleResponse{
			Code:     project_test_case_api.ListRuleResponse_CODE_NO_ENTRY,
			ErrMsg:   "节点不存在",
			RuleList: emptyList,
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.ListRuleResponse{
			Code:     project_test_case_api.ListRuleResponse_CODE_NOT_TEST_CASE,
			ErrMsg:   "节点不是测试用例节点",
			RuleList: emptyList,
		}, nil
	}

	//列出rule
	ruleItemList, err := test_case_dao.RuleDao.ListByEntry(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, ruleItem := range ruleItemList {
		memberUserIdList = append(memberUserIdList, ruleItem.CreateUserId)
		if ruleItem.UpdateUserId != ruleItem.CreateUserId {
			memberUserIdList = append(memberUserIdList, ruleItem.UpdateUserId)
		}
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//生成结果
	ruleList := []*project_test_case_api.Rule{}
	for _, ruleItem := range ruleItemList {
		rule := ruleItem.ToRule()
		createMember, ok := memberInfoMap[ruleItem.CreateUserId]
		if ok {
			rule.CreateDisplayName = createMember.DisplayName
			rule.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[ruleItem.UpdateUserId]
		if ok {
			rule.UpdateDisplayName = updateMember.DisplayName
			rule.UpdateLogoUri = updateMember.LogoUri
		}
		canUpdate := false
		canRemove := false
		if !projectItem.Closed {
			if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || ruleItem.CreateUserId == sessionItem.UserId {
				canUpdate = true
				canRemove = true
			}
		}
		rule.UserPerm = &project_test_case_api.UserPerm{
			CanUpdate: canUpdate,
			CanRemove: canRemove,
		}
		ruleList = append(ruleList, rule)
	}
	return &project_test_case_api.ListRuleResponse{
		Code:     project_test_case_api.ListRuleResponse_CODE_OK,
		RuleList: ruleList,
	}, nil
}
