package project_test_case_api_serv

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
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
	emptyEntryList := []*project_test_case_api.Entry{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.ListEntryResponse{
			Code:      project_test_case_api.ListEntryResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			EntryList: emptyEntryList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.ListEntryResponse{
			Code:      project_test_case_api.ListEntryResponse_CODE_NO_PROJECT,
			ErrMsg:    "项目不存在",
			EntryList: emptyEntryList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.ListEntryResponse{
			Code:      project_test_case_api.ListEntryResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			EntryList: emptyEntryList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	if req.EntryId != "" {
		//检查节点类似
		parentEntryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
		if err != nil {
			return &project_test_case_api.ListEntryResponse{
				Code:      project_test_case_api.ListEntryResponse_CODE_NO_ENTRY,
				ErrMsg:    "节点不存在",
				EntryList: emptyEntryList,
			}, nil
		}
		if parentEntryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_DIR) {
			return &project_test_case_api.ListEntryResponse{
				Code:      project_test_case_api.ListEntryResponse_CODE_NOT_DIR,
				ErrMsg:    "节点不是目录",
				EntryList: emptyEntryList,
			}, nil
		}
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
		canUpdate := false
		canRemove := false
		if !projectItem.Closed {
			if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
				canUpdate = true
				canRemove = true
			}
			if entryItem.CreateUserId == sessionItem.UserId {
				canUpdate = true
			}
		}
		entry.UserPerm = &project_test_case_api.UserPerm{
			CanUpdate: canUpdate,
			CanRemove: canRemove,
		}
		entryList = append(entryList, entry)
	}
	return &project_test_case_api.ListEntryResponse{
		Code:      project_test_case_api.ListEntryResponse_CODE_OK,
		EntryList: entryList,
	}, nil
}

func (apiImpl *ProjectTestCaseApiImpl) GetEntry(ctx context.Context, req *project_test_case_api.GetEntryRequest) (*project_test_case_api.GetEntryResponse, error) {
	emptyEntry := &project_test_case_api.Entry{
		UserPerm: &project_test_case_api.UserPerm{},
	}
	emptyPathElementList := []*project_test_case_api.PathElement{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.GetEntryResponse{
			Code:            project_test_case_api.GetEntryResponse_CODE_WRONG_SESSION,
			ErrMsg:          "会话不存在",
			PathElementList: emptyPathElementList,
			Entry:           emptyEntry,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.GetEntryResponse{
			Code:            project_test_case_api.GetEntryResponse_CODE_NO_PROJECT,
			ErrMsg:          "项目不存在",
			PathElementList: emptyPathElementList,
			Entry:           emptyEntry,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.GetEntryResponse{
			Code:            project_test_case_api.GetEntryResponse_CODE_NO_PERMISSION,
			ErrMsg:          "没有权限",
			PathElementList: emptyPathElementList,
			Entry:           emptyEntry,
		}, nil
	} else if err != nil {
		return nil, err
	}

	childCount, err := test_case_dao.EntryDao.CountByParent(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	if req.EntryId == "" {
		userItem, err := user_dao.UserInfoDao.Get(ctx, projectItem.OwnerUserId)
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.GetEntryResponse{
			Code: project_test_case_api.GetEntryResponse_CODE_OK,
			PathElementList: []*project_test_case_api.PathElement{
				{
					EntryId: "",
					Title:   "根目录",
				},
			},
			Entry: &project_test_case_api.Entry{
				EntryId:           "",
				EntryType:         project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_DIR,
				Title:             "根目录",
				ParentEntryId:     "",
				TestCaseIndex:     0,
				CreateTime:        projectItem.CreateTime,
				CreateUserId:      projectItem.OwnerUserId,
				CreateDisplayName: userItem.BasicInfo.DisplayName,
				CreateLogoUri:     userItem.BasicInfo.LogoUri,
				UpdateTime:        projectItem.CreateTime,
				UpdateUserId:      projectItem.OwnerUserId,
				UpdateDisplayName: userItem.BasicInfo.DisplayName,
				UpdateLogoUri:     userItem.BasicInfo.LogoUri,
				UserPerm: &project_test_case_api.UserPerm{
					CanUpdate: false,
					CanRemove: false,
				},
			},
			ChildCount: childCount,
		}, nil
	} else {
		//获取节点数据
		entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
		if err != nil {
			return &project_test_case_api.GetEntryResponse{
				Code:            project_test_case_api.GetEntryResponse_CODE_NO_ENTRY,
				ErrMsg:          "节点不存在",
				PathElementList: emptyPathElementList,
				Entry:           emptyEntry,
			}, nil
		}

		pathElementList, err := apiImpl.calcPathElementList(ctx, entryItem)
		if err != nil {
			return nil, err
		}
		entry := entryItem.ToEntry()
		//补充成员信息
		createUserItem, err := user_dao.UserInfoDao.Get(ctx, entryItem.CreateUserId)
		if err != nil {
			return nil, err
		}
		updateUserItem, err := user_dao.UserInfoDao.Get(ctx, entryItem.UpdateUserId)
		if err != nil {
			return nil, err
		}
		entry.CreateDisplayName = createUserItem.BasicInfo.DisplayName
		entry.CreateLogoUri = createUserItem.BasicInfo.LogoUri
		entry.UpdateDisplayName = updateUserItem.BasicInfo.DisplayName
		entry.UpdateLogoUri = updateUserItem.BasicInfo.LogoUri
		canUpdate := false
		canRemove := false
		if !projectItem.Closed {
			if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
				canUpdate = true
				canRemove = true
			}
			if entryItem.CreateUserId == sessionItem.UserId {
				canUpdate = true
			}
		}
		entry.UserPerm = &project_test_case_api.UserPerm{
			CanUpdate: canUpdate,
			CanRemove: canRemove,
		}

		return &project_test_case_api.GetEntryResponse{
			Code:            project_test_case_api.GetEntryResponse_CODE_OK,
			PathElementList: pathElementList,
			Entry:           entry,
			ChildCount:      childCount,
		}, nil
	}
}

func (apiImpl *ProjectTestCaseApiImpl) calcPathElementList(ctx context.Context, entryItem *test_case_dao.EntryDbItem) ([]*project_test_case_api.PathElement, error) {
	tmpList := []*project_test_case_api.PathElement{
		{
			EntryId: entryItem.EntryId,
			Title:   entryItem.Title,
		},
	}
	for {
		if entryItem.ParentEntryId == "" {
			if entryItem.EntryId != "" {
				tmpList = append(tmpList, &project_test_case_api.PathElement{
					EntryId: "",
					Title:   "根目录",
				})
			}
			break
		}
		var err error
		entryItem, err = test_case_dao.EntryDao.Get(ctx, entryItem.ProjectId, entryItem.ParentEntryId)
		if err != nil {
			return nil, err
		}
		tmpList = append(tmpList, &project_test_case_api.PathElement{
			EntryId: entryItem.EntryId,
			Title:   entryItem.Title,
		})
		//检查是否出现循环引用
		tmpMap := map[string]bool{}
		for _, tmpItem := range tmpList {
			_, ok := tmpMap[tmpItem.EntryId]
			if ok {
				return nil, fmt.Errorf("path in circular reference")
			}
			tmpMap[tmpItem.EntryId] = true
		}
	}
	for i, j := 0, len(tmpList)-1; i < j; i, j = i+1, j-1 {
		tmpList[i], tmpList[j] = tmpList[j], tmpList[i]
	}
	return tmpList, nil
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
		//检查是否移动到了自己的子节点上
		pathElementList, err := apiImpl.calcPathElementList(ctx, parentEntryItem)
		if err != nil {
			return nil, err
		}
		for _, pathElement := range pathElementList {
			if pathElement.EntryId == req.EntryId {
				return &project_test_case_api.SetParentEntryResponse{
					Code:   project_test_case_api.SetParentEntryResponse_CODE_NOT_MOVE_SELF_SUB,
					ErrMsg: "无法移动到自己的子孙目录",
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
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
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

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || entryItem.CreateUserId == sessionItem.UserId) {
		return &project_test_case_api.UpdateEntryTitleResponse{
			Code:   project_test_case_api.UpdateEntryTitleResponse_CODE_NO_PERMISSION,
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
