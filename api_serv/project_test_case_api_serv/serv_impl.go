package project_test_case_api_serv

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectTestCaseApiImpl struct {
	project_test_case_api.UnimplementedProjectTestCaseApiServer
	remoteAddr string
}

func NewProjectTestCaseApiImpl(remoteAddr string) *ProjectTestCaseApiImpl {
	return &ProjectTestCaseApiImpl{remoteAddr: remoteAddr}
}

func (apiImpl *ProjectTestCaseApiImpl) CreateEntry(ctx context.Context, req *project_test_case_api.CreateEntryRequest) (*project_test_case_api.CreateEntryResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.CreateEntryResponse{
			Code:   project_test_case_api.CreateEntryResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.CreateEntryResponse{
			Code:   project_test_case_api.CreateEntryResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.CreateEntryResponse{
			Code:   project_test_case_api.CreateEntryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.CreateEntryResponse{
			Code:   project_test_case_api.CreateEntryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	req.Title = strings.Trim(req.Title, " \t\r\n")

	if len(req.Title) == 0 {
		return &project_test_case_api.CreateEntryResponse{
			Code:   project_test_case_api.CreateEntryResponse_CODE_WRONG_TITLE,
			ErrMsg: "标题不能为空",
		}, nil
	}

	//检查父节点
	parentEntryItem := &test_case_dao.EntryDbItem{
		Title: "根目录",
	}
	if req.ParentEntryId != "" {
		parentEntryItem, err = test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.ParentEntryId)
		if err != nil {
			return &project_test_case_api.CreateEntryResponse{
				Code:   project_test_case_api.CreateEntryResponse_CODE_NO_PARENT_ENTRY,
				ErrMsg: "父节点不存在",
			}, nil
		}
		if parentEntryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_DIR) {
			return &project_test_case_api.CreateEntryResponse{
				Code:   project_test_case_api.CreateEntryResponse_CODE_PARENT_NOT_DIR,
				ErrMsg: "父节点不是目录",
			}, nil
		}
	}

	entryId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		indexId := uint64(0)
		if req.EntryType == project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC { //只有测试用例需要TestCaseIndex
			indexId, err = project_dao.ProjectCounterDao.GetNextValue(sessCtx, req.ProjectId, project_dao.COUNTER_KEY_TEST_CASE_ID)
			if err != nil {
				return nil, err
			}
		}

		err = test_case_dao.EntryDao.Insert(sessCtx, &test_case_dao.EntryDbItem{
			EntryId:       entryId,
			ProjectId:     req.ProjectId,
			EntryType:     uint32(req.EntryType),
			Title:         req.Title,
			ParentEntryId: req.ParentEntryId,
			TestCaseIndex: uint32(indexId),
			CreateTime:    nowTime,
			CreateUserId:  sessionItem.UserId,
			UpdateTime:    nowTime,
			UpdateUserId:  sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.CreateEntryResponse{
			Code:    project_test_case_api.CreateEntryResponse_CODE_OK,
			EntryId: entryId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateEntryEvent(sessionItem, req, projectItem, parentEntryItem, entryId, nowTime)
	return ret.(*project_test_case_api.CreateEntryResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) ListEntry(ctx context.Context, req *project_test_case_api.ListEntryRequest) (*project_test_case_api.ListEntryResponse, error) {
	emptyPathEntryIdList := []string{}
	emptyEntryList := []*project_test_case_api.Entry{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.ListEntryResponse{
			Code:            project_test_case_api.ListEntryResponse_CODE_WRONG_SESSION,
			ErrMsg:          "会话不存在",
			PathEntryIdList: emptyPathEntryIdList,
			EntryList:       emptyEntryList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.ListEntryResponse{
			Code:            project_test_case_api.ListEntryResponse_CODE_NO_PROJECT,
			ErrMsg:          "项目不存在",
			PathEntryIdList: emptyPathEntryIdList,
			EntryList:       emptyEntryList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.ListEntryResponse{
			Code:            project_test_case_api.ListEntryResponse_CODE_NO_PERMISSION,
			ErrMsg:          "没有权限",
			PathEntryIdList: emptyPathEntryIdList,
			EntryList:       emptyEntryList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	//检查节点类似
	parentEntryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.ListEntryResponse{
			Code:            project_test_case_api.ListEntryResponse_CODE_NO_ENTRY,
			ErrMsg:          "节点不存在",
			PathEntryIdList: emptyPathEntryIdList,
			EntryList:       emptyEntryList,
		}, nil
	}
	if parentEntryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_DIR) {
		return &project_test_case_api.ListEntryResponse{
			Code:            project_test_case_api.ListEntryResponse_CODE_NOT_DIR,
			ErrMsg:          "节点不是目录",
			PathEntryIdList: emptyPathEntryIdList,
			EntryList:       emptyEntryList,
		}, nil
	}

	//计算到根的路径
	pathIdList := []string{req.EntryId}
	for i := 0; i < 10; i++ { //防止死循环
		if parentEntryItem.ParentEntryId == "" {
			break
		}
		pathIdList = append(pathIdList, parentEntryItem.ParentEntryId)
		parentEntryItem, err = test_case_dao.EntryDao.Get(ctx, req.ProjectId, parentEntryItem.ParentEntryId)
		if err != nil {
			return &project_test_case_api.ListEntryResponse{
				Code:            project_test_case_api.ListEntryResponse_CODE_NO_ENTRY,
				ErrMsg:          "节点不存在",
				PathEntryIdList: emptyPathEntryIdList,
				EntryList:       emptyEntryList,
			}, nil
		}
		if parentEntryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_DIR) {
			return &project_test_case_api.ListEntryResponse{
				Code:            project_test_case_api.ListEntryResponse_CODE_NOT_DIR,
				ErrMsg:          "节点不是目录",
				PathEntryIdList: emptyPathEntryIdList,
				EntryList:       emptyEntryList,
			}, nil
		}
	}
	for i, j := 0, len(pathIdList)-1; i < j; i, j = i+1, j-1 {
		pathIdList[i], pathIdList[j] = pathIdList[j], pathIdList[i]
	}
	//列出目录内容
	entryItemList, err := test_case_dao.EntryDao.ListByParent(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	//补全成员信息
	memberUserIdList := []string{}
	for _, entryItem := range entryItemList {
		memberUserIdList = append(memberUserIdList, entryItem.CreateUserId)
		if entryItem.UpdateUserId != entryItem.CreateUserId {
			memberUserIdList = append(memberUserIdList, entryItem.UpdateUserId)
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

	entryList := []*project_test_case_api.Entry{}
	for _, entryItem := range entryItemList {
		entry := entryItem.ToEntry()
		createMemberInfo, ok := memberInfoMap[entry.CreateUserId]
		if ok {
			entry.CreateDisplayName = createMemberInfo.DisplayName
			entry.CreateLogoUri = createMemberInfo.LogoUri
		}
		updateMemberInfo, ok := memberInfoMap[entry.UpdateUserId]
		if ok {
			entry.UpdateDisplayName = updateMemberInfo.DisplayName
			entry.UpdateLogoUri = updateMemberInfo.LogoUri
		}
		entryList = append(entryList, entry)
	}
	return &project_test_case_api.ListEntryResponse{
		Code:            project_test_case_api.ListEntryResponse_CODE_OK,
		PathEntryIdList: pathIdList,
		EntryList:       entryList,
	}, nil
}

func (apiImpl *ProjectTestCaseApiImpl) SetParentEntry(ctx context.Context, req *project_test_case_api.SetParentEntryRequest) (*project_test_case_api.SetParentEntryResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.SetParentEntryResponse{
			Code:   project_test_case_api.SetParentEntryResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.SetParentEntryResponse{
			Code:   project_test_case_api.SetParentEntryResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.SetParentEntryResponse{
			Code:   project_test_case_api.SetParentEntryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.SetParentEntryResponse{
			Code:   project_test_case_api.SetParentEntryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.SetParentEntryResponse{
			Code:   project_test_case_api.SetParentEntryResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	parentEntryItem := &test_case_dao.EntryDbItem{
		Title: "根节点",
	}
	if req.ParentEntryId != "" {
		//检查目标节点
		parentEntryItem, err = test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.ParentEntryId)
		if err != nil {
			return &project_test_case_api.SetParentEntryResponse{
				Code:   project_test_case_api.SetParentEntryResponse_CODE_NO_PARENT,
				ErrMsg: "目标节点不存在",
			}, nil
		}
		if parentEntryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_DIR) {
			return &project_test_case_api.SetParentEntryResponse{
				Code:   project_test_case_api.SetParentEntryResponse_CODE_PARENT_NOT_DIR,
				ErrMsg: "目标节点不是目录",
			}, nil
		}
	}
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = test_case_dao.EntryDao.UpdateParent(sessCtx, req.ProjectId, req.EntryId, req.ParentEntryId, nowTime, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.SetParentEntryResponse{
			Code: project_test_case_api.SetParentEntryResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addMoveEntryEvent(sessionItem, projectItem, entryItem, parentEntryItem, nowTime)
	return ret.(*project_test_case_api.SetParentEntryResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) UpdateEntryTitle(ctx context.Context, req *project_test_case_api.UpdateEntryTitleRequest) (*project_test_case_api.UpdateEntryTitleResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.UpdateEntryTitleResponse{
			Code:   project_test_case_api.UpdateEntryTitleResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.UpdateEntryTitleResponse{
			Code:   project_test_case_api.UpdateEntryTitleResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.UpdateEntryTitleResponse{
			Code:   project_test_case_api.UpdateEntryTitleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.UpdateEntryTitleResponse{
			Code:   project_test_case_api.UpdateEntryTitleResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	req.Title = strings.Trim(req.Title, " \t\r\n")
	if len(req.Title) == 0 {
		return &project_test_case_api.UpdateEntryTitleResponse{
			Code:   project_test_case_api.UpdateEntryTitleResponse_CODE_WRONG_TITLE,
			ErrMsg: "标题不能为空",
		}, nil
	}

	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.UpdateEntryTitleResponse{
			Code:   project_test_case_api.UpdateEntryTitleResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = test_case_dao.EntryDao.UpdateTitle(sessCtx, req.ProjectId, req.EntryId, req.Title, nowTime, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.UpdateEntryTitleResponse{
			Code: project_test_case_api.UpdateEntryTitleResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateEntryTitleEvent(sessionItem, req, projectItem, entryItem, nowTime)
	return ret.(*project_test_case_api.UpdateEntryTitleResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) RemoveEntry(ctx context.Context, req *project_test_case_api.RemoveEntryRequest) (*project_test_case_api.RemoveEntryResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.RemoveEntryResponse{
			Code:   project_test_case_api.RemoveEntryResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.RemoveEntryResponse{
			Code:   project_test_case_api.RemoveEntryResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.RemoveEntryResponse{
			Code:   project_test_case_api.RemoveEntryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.RemoveEntryResponse{
			Code:   project_test_case_api.RemoveEntryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员可以进行删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_test_case_api.RemoveEntryResponse{
			Code:   project_test_case_api.RemoveEntryResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.RemoveEntryResponse{
			Code:   project_test_case_api.RemoveEntryResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	childCount, err := test_case_dao.EntryDao.CountByParent(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	if childCount > 0 {
		return &project_test_case_api.RemoveEntryResponse{
			Code:   project_test_case_api.RemoveEntryResponse_CODE_HAS_CHILD,
			ErrMsg: "存在子节点",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = test_case_dao.EntryDao.Remove(sessCtx, req.ProjectId, req.EntryId)
		if err != nil {
			return nil, err
		}
		//删除rule
		err = test_case_dao.RuleDao.RemoveByEntry(sessCtx, req.ProjectId, req.EntryId)
		if err != nil {
			return nil, err
		}
		//删除metric
		err = test_case_dao.MetricDao.RemoveByEntry(sessCtx, req.ProjectId, req.EntryId)
		if err != nil {
			return nil, err
		}
		//删除content
		err = test_case_dao.ContentDao.Remove(sessCtx, req.ProjectId, req.EntryId)
		if err != nil {
			return nil, err
		}
		//删除result
		err = test_case_dao.ResultDao.RemoveByEntry(sessCtx, req.ProjectId, req.EntryId)
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.RemoveEntryResponse{
			Code: project_test_case_api.RemoveEntryResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveEntryEvent(sessionItem, projectItem, entryItem)
	return ret.(*project_test_case_api.RemoveEntryResponse), nil
}
