//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_center_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_learn_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_center_api"
)

type SkillCenterApiImpl struct {
	skill_center_api.UnimplementedSkillCenterApiServer
}

func (apiImpl *SkillCenterApiImpl) ListSkillCate(ctx context.Context, req *skill_center_api.ListSkillCateRequest) (*skill_center_api.ListSkillCateResponse, error) {
	emptyList := []*skill_center_api.SkillCateInfo{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_center_api.ListSkillCateResponse{
			Code:     skill_center_api.ListSkillCateResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			CateList: emptyList,
		}, nil
	}

	cateItemList, err := skill_center_dao.CateDao.List(ctx, req.FilterPublish, req.Publish)
	if err != nil {
		return nil, err
	}
	cateList := []*skill_center_api.SkillCateInfo{}
	for _, cateItem := range cateItemList {
		cateList = append(cateList, cateItem.ToSkillCateInfo())
	}
	return &skill_center_api.ListSkillCateResponse{
		Code:     skill_center_api.ListSkillCateResponse_CODE_OK,
		CateList: cateList,
	}, nil
}

func (apiImpl *SkillCenterApiImpl) GetSkillCate(ctx context.Context, req *skill_center_api.GetSkillCateRequest) (*skill_center_api.GetSkillCateResponse, error) {
	emptyInfo := &skill_center_api.SkillCateInfo{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_center_api.GetSkillCateResponse{
			Code:     skill_center_api.GetSkillCateResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			CateInfo: emptyInfo,
		}, nil
	}
	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return &skill_center_api.GetSkillCateResponse{
			Code:     skill_center_api.GetSkillCateResponse_CODE_NO_CATE,
			ErrMsg:   "技能类别不存在",
			CateInfo: emptyInfo,
		}, nil
	}

	return &skill_center_api.GetSkillCateResponse{
		Code:     skill_center_api.GetSkillCateResponse_CODE_OK,
		CateInfo: cateItem.ToSkillCateInfo(),
	}, nil
}

func (apiImpl *SkillCenterApiImpl) ListSkillFolder(ctx context.Context, req *skill_center_api.ListSkillFolderRequest) (*skill_center_api.ListSkillFolderResponse, error) {
	emptyList := []*skill_center_api.SkillFolderInfo{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_center_api.ListSkillFolderResponse{
			Code:       skill_center_api.ListSkillFolderResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			FolderList: emptyList,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return &skill_center_api.ListSkillFolderResponse{
			Code:       skill_center_api.ListSkillFolderResponse_CODE_NO_CATE,
			ErrMsg:     "技能类别不存在",
			FolderList: emptyList,
		}, nil
	}
	folderItemList, err := skill_center_dao.FolderDao.List(ctx, req.CateId, req.FilterByParentFolderId, req.ParentFolderId)
	if err != nil {
		return nil, err
	}

	folderList := []*skill_center_api.SkillFolderInfo{}
	for _, folderItem := range folderItemList {
		folder := folderItem.ToSkillFolderInfo()
		folder.CateName = cateItem.CateName
		folderList = append(folderList, folder)
	}

	return &skill_center_api.ListSkillFolderResponse{
		Code:       skill_center_api.ListSkillFolderResponse_CODE_OK,
		FolderList: folderList,
	}, nil
}

func (apiImpl *SkillCenterApiImpl) GetSkillFolder(ctx context.Context, req *skill_center_api.GetSkillFolderRequest) (*skill_center_api.GetSkillFolderResponse, error) {
	emptyInfo := &skill_center_api.SkillFolderInfo{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_center_api.GetSkillFolderResponse{
			Code:       skill_center_api.GetSkillFolderResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			FolderInfo: emptyInfo,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return &skill_center_api.GetSkillFolderResponse{
			Code:       skill_center_api.GetSkillFolderResponse_CODE_NO_CATE,
			ErrMsg:     "技能类别不存在",
			FolderInfo: emptyInfo,
		}, nil
	}

	folderItem, err := skill_center_dao.FolderDao.Get(ctx, req.CateId, req.FolderId)
	if err != nil {
		return nil, err
	}

	folder := folderItem.ToSkillFolderInfo()
	folder.CateName = cateItem.CateName

	return &skill_center_api.GetSkillFolderResponse{
		Code:       skill_center_api.GetSkillFolderResponse_CODE_OK,
		FolderInfo: folder,
	}, nil
}

func (apiImpl *SkillCenterApiImpl) GetFolderPath(ctx context.Context, req *skill_center_api.GetFolderPathRequest) (*skill_center_api.GetFolderPathResponse, error) {
	emptyList := []*skill_center_api.FolderPathInfo{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_center_api.GetFolderPathResponse{
			Code:     skill_center_api.GetFolderPathResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			PathList: emptyList,
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.GetFolderPathResponse{
			Code:     skill_center_api.GetFolderPathResponse_CODE_NO_CATE,
			ErrMsg:   "技能类别不存在",
			PathList: emptyList,
		}, nil
	}

	folderItemList, err := skill_center_dao.FolderDao.List(ctx, req.CateId, false, "")
	if err != nil {
		return nil, err
	}
	folderItemMap := map[string]*skill_center_dao.SkillFolderInfoDbItem{}
	for _, folderItem := range folderItemList {
		folderItemMap[folderItem.FolderId] = folderItem
	}

	tmpList := []*skill_center_api.FolderPathInfo{}

	tmpFolderId := req.FolderId
	for i := 0; i < 99; i++ {
		if tmpFolderId == "" {
			break
		}
		folderItem, ok := folderItemMap[tmpFolderId]
		if !ok {
			break
		}
		tmpList = append(tmpList, &skill_center_api.FolderPathInfo{
			FolderId:   folderItem.FolderId,
			FolderName: folderItem.FolderName,
		})
		tmpFolderId = folderItem.ParentFolderId
	}

	retList := []*skill_center_api.FolderPathInfo{}
	for i := len(tmpList) - 1; i >= 0; i-- {
		retList = append(retList, tmpList[i])
	}

	return &skill_center_api.GetFolderPathResponse{
		Code:     skill_center_api.GetFolderPathResponse_CODE_OK,
		PathList: retList,
	}, nil
}

func (apiImpl *SkillCenterApiImpl) ListSkillPoint(ctx context.Context, req *skill_center_api.ListSkillPointRequest) (*skill_center_api.ListSkillPointResponse, error) {
	emptyList := []*skill_center_api.SkillPointInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_center_api.ListSkillPointResponse{
			Code:      skill_center_api.ListSkillPointResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			PointList: emptyList,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return &skill_center_api.ListSkillPointResponse{
			Code:      skill_center_api.ListSkillPointResponse_CODE_NO_CATE,
			ErrMsg:    "技能类别不存在",
			PointList: emptyList,
		}, nil
	}
	pointItemList, err := skill_center_dao.PointDao.List(ctx, req.CateId, req.FilterByParentFolderId, req.ParentFolderId)
	if err != nil {
		return nil, err
	}
	hasLearnMap := map[string]bool{}
	if sessionItem != nil {
		pointIdList, err := skill_learn_dao.UserLearnIndexDao.DistinctPointId(ctx, sessionItem.UserId, req.CateId)
		if err != nil {
			return nil, err
		}
		for _, pointId := range pointIdList {
			hasLearnMap[pointId] = true
		}
	}
	pointList := []*skill_center_api.SkillPointInfo{}
	for _, pointItem := range pointItemList {
		point := pointItem.ToSkillPointInfo()
		point.CateName = cateItem.CateName
		point.HasLearn = hasLearnMap[pointItem.PointId]
		pointList = append(pointList, point)
	}

	return &skill_center_api.ListSkillPointResponse{
		Code:      skill_center_api.ListSkillPointResponse_CODE_OK,
		PointList: pointList,
	}, nil
}

func (apiImpl *SkillCenterApiImpl) GetSkillPoint(ctx context.Context, req *skill_center_api.GetSkillPointRequest) (*skill_center_api.GetSkillPointResponse, error) {
	emptyInfo := &skill_center_api.SkillPointInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_center_api.GetSkillPointResponse{
			Code:      skill_center_api.GetSkillPointResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			PointInfo: emptyInfo,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return &skill_center_api.GetSkillPointResponse{
			Code:      skill_center_api.GetSkillPointResponse_CODE_NO_CATE,
			ErrMsg:    "技能类别不存在",
			PointInfo: emptyInfo,
		}, nil
	}
	pointItem, err := skill_center_dao.PointDao.Get(ctx, req.CateId, req.PointId)
	if err != nil {
		return &skill_center_api.GetSkillPointResponse{
			Code:      skill_center_api.GetSkillPointResponse_CODE_NO_POINT,
			ErrMsg:    "技能不存在",
			PointInfo: emptyInfo,
		}, nil
	}
	hasLearn := false
	if sessionItem != nil {
		hasLearn, err = skill_learn_dao.UserLearnIndexDao.Exist(ctx, sessionItem.UserId, req.PointId)
		if err != nil {
			return nil, err
		}
	}
	point := pointItem.ToSkillPointInfo()
	point.CateName = cateItem.CateName
	point.HasLearn = hasLearn

	return &skill_center_api.GetSkillPointResponse{
		Code:      skill_center_api.GetSkillPointResponse_CODE_OK,
		PointInfo: point,
	}, nil
}
