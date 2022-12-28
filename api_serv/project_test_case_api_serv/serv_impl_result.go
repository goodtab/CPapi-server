package project_test_case_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectTestCaseApiImpl) AddResult(ctx context.Context, req *project_test_case_api.AddResultRequest) (*project_test_case_api.AddResultResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.AddResultResponse{
			Code:   project_test_case_api.AddResultResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.AddResultResponse{
			Code:   project_test_case_api.AddResultResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.AddResultResponse{
			Code:   project_test_case_api.AddResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.AddResultResponse{
			Code:   project_test_case_api.AddResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查entry是否存在
	entryItem, err := test_case_dao.EntryDao.Get(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return &project_test_case_api.AddResultResponse{
			Code:   project_test_case_api.AddResultResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_test_case_api.ENTRY_TYPE_ENTRY_TYPE_TC) {
		return &project_test_case_api.AddResultResponse{
			Code:   project_test_case_api.AddResultResponse_CODE_NOT_TEST_CASE,
			ErrMsg: "节点不是测试用例节点",
		}, nil
	}

	resultId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		imageList := []test_case_dao.BasicResultImageDbItem{}
		for _, img := range req.BasicResult.ImageList {
			imageList = append(imageList, test_case_dao.BasicResultImageDbItem{
				ThumbFileId: img.ThumbFileId,
				FileId:      img.FileId,
			})
		}
		err = test_case_dao.ResultDao.Insert(sessCtx, &test_case_dao.ResultDbItem{
			ResultId:  resultId,
			EntryId:   req.EntryId,
			ProjectId: req.ProjectId,
			BasicResult: test_case_dao.BasicResultDbItem{
				Desc:            req.BasicResult.Desc,
				ResultType:      uint32(req.BasicResult.ResultType),
				ResultFrom:      uint32(req.BasicResult.ResultFrom),
				ImageList:       imageList,
				ExtraFileIdList: req.BasicResult.ExtraFileIdList,
			},
			CreateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.AddResultResponse{
			Code:     project_test_case_api.AddResultResponse_CODE_OK,
			ResultId: resultId,
		}, nil

	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_test_case_api.AddResultResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) RemoveResult(ctx context.Context, req *project_test_case_api.RemoveResultRequest) (*project_test_case_api.RemoveResultResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.RemoveResultResponse{
			Code:   project_test_case_api.RemoveResultResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.RemoveResultResponse{
			Code:   project_test_case_api.RemoveResultResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.RemoveResultResponse{
			Code:   project_test_case_api.RemoveResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_test_case_api.RemoveResultResponse{
			Code:   project_test_case_api.RemoveResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查entry是否存在
	exist, err := test_case_dao.EntryDao.Exist(ctx, req.ProjectId, req.EntryId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_test_case_api.RemoveResultResponse{
			Code:   project_test_case_api.RemoveResultResponse_CODE_NO_ENTRY,
			ErrMsg: "节点不存在",
		}, nil
	}
	//检查结果是否存在
	resultItem, err := test_case_dao.ResultDao.Get(ctx, req.ProjectId, req.EntryId, req.ResultId)
	if err != nil {
		return &project_test_case_api.RemoveResultResponse{
			Code:   project_test_case_api.RemoveResultResponse_CODE_NO_RESULT,
			ErrMsg: "测试结果不存在",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || resultItem.CreateUserId == sessionItem.UserId) {
		return &project_test_case_api.RemoveResultResponse{
			Code:   project_test_case_api.RemoveResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = test_case_dao.ResultDao.Remove(sessCtx, req.ProjectId, req.EntryId, req.ResultId)
		if err != nil {
			return nil, err
		}
		return &project_test_case_api.RemoveResultResponse{
			Code: project_test_case_api.RemoveResultResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_test_case_api.RemoveResultResponse), nil
}

func (apiImpl *ProjectTestCaseApiImpl) ListResult(ctx context.Context, req *project_test_case_api.ListResultRequest) (*project_test_case_api.ListResultResponse, error) {
	emptyList := []*project_test_case_api.Result{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_test_case_api.ListResultResponse{
			Code:       project_test_case_api.ListResultResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			ResultList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_test_case_api.ListResultResponse{
			Code:       project_test_case_api.ListResultResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			ResultList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_test_case_api.ListResultResponse{
			Code:       project_test_case_api.ListResultResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			ResultList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := test_case_dao.ResultDao.Count(ctx, req.ProjectId, req.ListParam)
	if err != nil {
		return nil, err
	}
	resultItemList, err := test_case_dao.ResultDao.List(ctx, req.ProjectId, req.ListParam, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	memberUserIdList := []string{}
	entryIdList := []string{}
	fileIdList := []string{}
	for _, resultItem := range resultItemList {
		memberUserIdList = append(memberUserIdList, resultItem.CreateUserId)
		entryIdList = append(entryIdList, resultItem.EntryId)
		for _, img := range resultItem.BasicResult.ImageList {
			fileIdList = append(fileIdList, img.FileId)
		}
		fileIdList = append(fileIdList, resultItem.BasicResult.ExtraFileIdList...)
	}
	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//补充用例信息
	entryItemList, err := test_case_dao.EntryDao.ListById(ctx, req.ProjectId, entryIdList)
	if err != nil {
		return nil, err
	}
	entryTitleNap := map[string]string{}
	for _, entryItem := range entryItemList {
		entryTitleNap[entryItem.EntryId] = entryItem.Title
	}
	//补充文件信息
	fileItemList, err := fs_dao.FsFileDao.ListById(ctx, projectItem.TestCaseFsId, fileIdList)
	if err != nil {
		return nil, err
	}
	fileItemMap := map[string]*fs_dao.FileInfoDbItem{}
	for _, fileItem := range fileItemList {
		fileItemMap[fileItem.FileId] = fileItem
	}
	//组装结果
	resultList := []*project_test_case_api.Result{}
	for _, resultItem := range resultItemList {
		result := resultItem.ToResult()
		memberInfo, ok := memberInfoMap[resultItem.CreateUserId]
		if ok {
			result.CreateDisplayName = memberInfo.DisplayName
			result.CreateLogoUri = memberInfo.LogoUri
		}
		result.EntryTitle = entryTitleNap[resultItem.EntryId]
		for _, img := range result.ImageList {
			fileItem, ok := fileItemMap[img.FileId]
			if ok {
				img.FileName = fileItem.FileName
			}
		}
		for _, file := range result.ExtraFileList {
			fileItem, ok := fileItemMap[file.FileId]
			if ok {
				file.FileName = fileItem.FileName
				file.FileSize = fileItem.FileSize
			}
		}
		canRemove := false
		if !projectItem.Closed {
			if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || resultItem.CreateUserId == sessionItem.SessionId {
				canRemove = true
			}
		}
		result.UserPerm = &project_test_case_api.UserPerm{
			CanUpdate: false,
			CanRemove: canRemove,
		}
		resultList = append(resultList, result)
	}
	return &project_test_case_api.ListResultResponse{
		Code:       project_test_case_api.ListResultResponse_CODE_OK,
		TotalCount: count,
		ResultList: resultList,
	}, nil
}
