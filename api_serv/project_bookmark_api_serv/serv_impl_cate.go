package project_bookmark_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_bookmark_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/bookmark_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectBookMarkApiImpl) CreateCate(ctx context.Context, req *project_bookmark_api.CreateCateRequest) (*project_bookmark_api.CreateCateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_bookmark_api.CreateCateResponse{
			Code:   project_bookmark_api.CreateCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_bookmark_api.CreateCateResponse{
			Code:   project_bookmark_api.CreateCateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_bookmark_api.CreateCateResponse{
			Code:   project_bookmark_api.CreateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_bookmark_api.CreateCateResponse{
			Code:   project_bookmark_api.CreateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员可以操作类别
	if !(sessionItem.UserId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin) {
		return &project_bookmark_api.CreateCateResponse{
			Code:   project_bookmark_api.CreateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if req.CateName == "" {
		return &project_bookmark_api.CreateCateResponse{
			Code:   project_bookmark_api.CreateCateResponse_CODE_WRONG_CATE_NAME,
			ErrMsg: "分类名称不能为空",
		}, nil
	}

	cateId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookmark_dao.CateInfoDao.Insert(sessCtx, &bookmark_dao.CateInfoDbItem{
			CateId:        cateId,
			ProjectId:     req.ProjectId,
			CateName:      req.CateName,
			BookMarkCount: 0,
			CreateUserId:  sessionItem.UserId,
			CreateTime:    nowTime,
			UpdateUserId:  sessionItem.UserId,
			UpdateTime:    nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_bookmark_api.CreateCateResponse{
			Code:   project_bookmark_api.CreateCateResponse_CODE_OK,
			CateId: cateId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateCateEvent(sessionItem, req, projectItem, cateId, nowTime)
	return ret.(*project_bookmark_api.CreateCateResponse), nil
}

func (apiImpl *ProjectBookMarkApiImpl) UpdateCate(ctx context.Context, req *project_bookmark_api.UpdateCateRequest) (*project_bookmark_api.UpdateCateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_bookmark_api.UpdateCateResponse{
			Code:   project_bookmark_api.UpdateCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_bookmark_api.UpdateCateResponse{
			Code:   project_bookmark_api.UpdateCateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_bookmark_api.UpdateCateResponse{
			Code:   project_bookmark_api.UpdateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_bookmark_api.UpdateCateResponse{
			Code:   project_bookmark_api.UpdateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员可以操作类别
	if !(sessionItem.UserId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin) {
		return &project_bookmark_api.UpdateCateResponse{
			Code:   project_bookmark_api.UpdateCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if req.CateName == "" {
		return &project_bookmark_api.UpdateCateResponse{
			Code:   project_bookmark_api.UpdateCateResponse_CODE_WRONG_CATE_NAME,
			ErrMsg: "分类名称不能为空",
		}, nil
	}

	cateItem, err := bookmark_dao.CateInfoDao.Get(ctx, req.ProjectId, req.CateId)
	if err != nil {
		return &project_bookmark_api.UpdateCateResponse{
			Code:   project_bookmark_api.UpdateCateResponse_CODE_NO_CATE,
			ErrMsg: "分类不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookmark_dao.CateInfoDao.UpdateName(sessCtx, req.ProjectId, req.CateId, req.CateName, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_bookmark_api.UpdateCateResponse{
			Code: project_bookmark_api.UpdateCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateCateEvent(sessionItem, req, projectItem, cateItem, nowTime)
	return ret.(*project_bookmark_api.UpdateCateResponse), nil
}

func (apiImpl *ProjectBookMarkApiImpl) ListCate(ctx context.Context, req *project_bookmark_api.ListCateRequest) (*project_bookmark_api.ListCateResponse, error) {
	emptyList := []*project_bookmark_api.CateInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_bookmark_api.ListCateResponse{
			Code:         project_bookmark_api.ListCateResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			CateInfoList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_bookmark_api.ListCateResponse{
			Code:         project_bookmark_api.ListCateResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			CateInfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_bookmark_api.ListCateResponse{
			Code:         project_bookmark_api.ListCateResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			CateInfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	cateItemList, err := bookmark_dao.CateInfoDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	//获取用户信息
	userIdList := []string{}
	for _, cateItem := range cateItemList {
		userIdList = append(userIdList, cateItem.CreateUserId)
		userIdList = append(userIdList, cateItem.UpdateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//生成结果
	infoList := []*project_bookmark_api.CateInfo{}
	for _, cateItem := range cateItemList {
		info := cateItem.ToCateInfo()
		createUser, ok := userItemMap[cateItem.CreateUserId]
		if ok {
			info.CreateDisplayName = createUser.BasicInfo.DisplayName
			info.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[cateItem.UpdateUserId]
		if ok {
			info.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			info.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &project_bookmark_api.ListCateResponse{
		Code:         project_bookmark_api.ListCateResponse_CODE_OK,
		CateInfoList: infoList,
	}, nil
}

func (apiImpl *ProjectBookMarkApiImpl) RemoveCate(ctx context.Context, req *project_bookmark_api.RemoveCateRequest) (*project_bookmark_api.RemoveCateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_bookmark_api.RemoveCateResponse{
			Code:   project_bookmark_api.RemoveCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_bookmark_api.RemoveCateResponse{
			Code:   project_bookmark_api.RemoveCateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_bookmark_api.RemoveCateResponse{
			Code:   project_bookmark_api.RemoveCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_bookmark_api.RemoveCateResponse{
			Code:   project_bookmark_api.RemoveCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//只有管理员可以操作类别
	if !(sessionItem.UserId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin) {
		return &project_bookmark_api.RemoveCateResponse{
			Code:   project_bookmark_api.RemoveCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	cateItem, err := bookmark_dao.CateInfoDao.Get(ctx, req.ProjectId, req.CateId)
	if err != nil {
		return &project_bookmark_api.RemoveCateResponse{
			Code:   project_bookmark_api.RemoveCateResponse_CODE_NO_CATE,
			ErrMsg: "分类不存在",
		}, nil
	}
	if cateItem.BookMarkCount > 0 {
		return &project_bookmark_api.RemoveCateResponse{
			Code:   project_bookmark_api.RemoveCateResponse_CODE_HAS_BOOKMARK,
			ErrMsg: "分类中存在书签",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookmark_dao.CateInfoDao.Remove(sessCtx, req.ProjectId, req.CateId)
		if err != nil {
			return nil, err
		}
		return &project_bookmark_api.RemoveCateResponse{
			Code: project_bookmark_api.RemoveCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveCateEvent(sessionItem, projectItem, cateItem, time.Now().UnixNano()/1e6)
	return ret.(*project_bookmark_api.RemoveCateResponse), nil
}
