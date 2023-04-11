package project_bookmark_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_bookmark_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/bookmark_dao"
	"jihulab.com/linksaas/server/api-server/dao/search_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectBookMarkApiImpl) CreateBookMark(ctx context.Context, req *project_bookmark_api.CreateBookMarkRequest) (*project_bookmark_api.CreateBookMarkResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_bookmark_api.CreateBookMarkResponse{
			Code:   project_bookmark_api.CreateBookMarkResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_bookmark_api.CreateBookMarkResponse{
			Code:   project_bookmark_api.CreateBookMarkResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_bookmark_api.CreateBookMarkResponse{
			Code:   project_bookmark_api.CreateBookMarkResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_bookmark_api.CreateBookMarkResponse{
			Code:   project_bookmark_api.CreateBookMarkResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	cateItem := &bookmark_dao.CateInfoDbItem{
		CateName: "未分类书签",
	}
	if req.CateId != "" {
		cateItem, err = bookmark_dao.CateInfoDao.Get(ctx, req.ProjectId, req.CateId)
		if err != nil {
			return &project_bookmark_api.CreateBookMarkResponse{
				Code:   project_bookmark_api.CreateBookMarkResponse_CODE_NO_CATE,
				ErrMsg: "分类不存在",
			}, nil
		}
	}
	if req.Title == "" {
		return &project_bookmark_api.CreateBookMarkResponse{
			Code:   project_bookmark_api.CreateBookMarkResponse_CODE_WRONG_TITLE,
			ErrMsg: "标题不能为空",
		}, nil
	}
	if req.Url == "" {
		return &project_bookmark_api.CreateBookMarkResponse{
			Code:   project_bookmark_api.CreateBookMarkResponse_CODE_WRONG_URL,
			ErrMsg: "url不能为空",
		}, nil
	}
	bookMarkId := bookmark_dao.BookMarkInfoDao.GenBookMarkId(req.ProjectId, req.Url)
	exist, err := bookmark_dao.BookMarkInfoDao.Exist(ctx, req.ProjectId, bookMarkId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &project_bookmark_api.CreateBookMarkResponse{
			Code:   project_bookmark_api.CreateBookMarkResponse_CODE_BOOKMARK_EXIST,
			ErrMsg: "书签已经存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		bookMarkId, err = bookmark_dao.BookMarkInfoDao.Insert(sessCtx, &bookmark_dao.BookMarkInfoDbItem{
			ProjectId:    req.ProjectId,
			Title:        req.Title,
			Url:          req.Url,
			CateId:       req.CateId,
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = bookmark_dao.BookMarkContentDao.Insert(sessCtx, &bookmark_dao.BookMarkContentDbItem{
			BookMarkId: bookMarkId,
			Content:    req.Content,
		})
		if err != nil {
			return nil, err
		}
		if req.CateId != "" {
			count, err := bookmark_dao.BookMarkInfoDao.Count(sessCtx, req.ProjectId, true, req.CateId)
			if err != nil {
				return nil, err
			}
			err = bookmark_dao.CateInfoDao.UpdateBookMarkCount(sessCtx, req.ProjectId, req.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		return &project_bookmark_api.CreateBookMarkResponse{
			Code:       project_bookmark_api.CreateBookMarkResponse_CODE_OK,
			BookMarkId: bookMarkId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateBookMarkEvent(sessionItem, req, projectItem, cateItem, bookMarkId, nowTime)
	//更新search index
	go search_dao.BookMarkIndexDao.Update(bookMarkId, &search_dao.BookMarkIndexDbItem{
		ProjectId: req.ProjectId,
		TimeStamp: nowTime,
		Title:     req.Title,
		Content:   req.Content,
		CateId:    req.CateId,
	})
	return ret.(*project_bookmark_api.CreateBookMarkResponse), nil
}

func (apiImpl *ProjectBookMarkApiImpl) ListBookMark(ctx context.Context, req *project_bookmark_api.ListBookMarkRequest) (*project_bookmark_api.ListBookMarkResponse, error) {
	emptyList := []*project_bookmark_api.BookMarkInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_bookmark_api.ListBookMarkResponse{
			Code:             project_bookmark_api.ListBookMarkResponse_CODE_WRONG_SESSION,
			ErrMsg:           "会话不存在",
			BookMarkInfoList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_bookmark_api.ListBookMarkResponse{
			Code:             project_bookmark_api.ListBookMarkResponse_CODE_NO_PROJECT,
			ErrMsg:           "项目不存在",
			BookMarkInfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_bookmark_api.ListBookMarkResponse{
			Code:             project_bookmark_api.ListBookMarkResponse_CODE_NO_PERMISSION,
			ErrMsg:           "没有权限",
			BookMarkInfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := bookmark_dao.BookMarkInfoDao.Count(ctx, req.ProjectId, req.FilterByCateId, req.CateId)
	if err != nil {
		return nil, err
	}
	bookMarkItemList, err := bookmark_dao.BookMarkInfoDao.List(ctx, req.ProjectId, req.FilterByCateId, req.CateId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//获取相关用户信息
	userIdList := []string{}
	cateIdList := []string{}
	for _, bookMarkItem := range bookMarkItemList {
		userIdList = append(userIdList, bookMarkItem.CreateUserId)
		cateIdList = append(cateIdList, bookMarkItem.CateId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//获取分类信息
	cateItemList, err := bookmark_dao.CateInfoDao.ListById(ctx, req.ProjectId, cateIdList)
	if err != nil {
		return nil, err
	}
	cateItemMap := map[string]*bookmark_dao.CateInfoDbItem{}
	for _, cateItem := range cateItemList {
		cateItemMap[cateItem.CateId] = cateItem
	}
	//生成结果
	infoList := []*project_bookmark_api.BookMarkInfo{}
	for _, bookMarkItem := range bookMarkItemList {
		info := bookMarkItem.ToBookMarkInfo()
		if bookMarkItem.CateId == "" {
			info.CateName = "未分类书签"
		} else {
			cateItem, ok := cateItemMap[bookMarkItem.CateId]
			if ok {
				info.CateName = cateItem.CateName
			}
		}
		userItem, ok := userItemMap[bookMarkItem.CreateUserId]
		if ok {
			info.CreateDisplayName = userItem.BasicInfo.DisplayName
			info.CreateLogoUri = userItem.BasicInfo.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &project_bookmark_api.ListBookMarkResponse{
		Code:             project_bookmark_api.ListBookMarkResponse_CODE_OK,
		TotalCount:       count,
		BookMarkInfoList: infoList,
	}, nil
}

func (apiImpl *ProjectBookMarkApiImpl) GetBookMark(ctx context.Context, req *project_bookmark_api.GetBookMarkRequest) (*project_bookmark_api.GetBookMarkResponse, error) {
	emptyInfo := &project_bookmark_api.BookMarkInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_bookmark_api.GetBookMarkResponse{
			Code:         project_bookmark_api.GetBookMarkResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			BookMarkInfo: emptyInfo,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_bookmark_api.GetBookMarkResponse{
			Code:         project_bookmark_api.GetBookMarkResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			BookMarkInfo: emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_bookmark_api.GetBookMarkResponse{
			Code:         project_bookmark_api.GetBookMarkResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			BookMarkInfo: emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	bookMarkItem, err := bookmark_dao.BookMarkInfoDao.Get(ctx, req.ProjectId, req.BookMarkId)
	if err != nil {
		return &project_bookmark_api.GetBookMarkResponse{
			Code:         project_bookmark_api.GetBookMarkResponse_CODE_NO_BOOKMARK,
			ErrMsg:       "书签不存在",
			BookMarkInfo: emptyInfo,
		}, nil
	}
	contentItem, err := bookmark_dao.BookMarkContentDao.Get(ctx, req.BookMarkId)
	if err != nil {
		return &project_bookmark_api.GetBookMarkResponse{
			Code:         project_bookmark_api.GetBookMarkResponse_CODE_NO_BOOKMARK,
			ErrMsg:       "书签不存在",
			BookMarkInfo: emptyInfo,
		}, nil
	}

	cateItem := &bookmark_dao.CateInfoDbItem{
		CateName: "未分类书签",
	}
	if bookMarkItem.CateId != "" {
		cateItem, err = bookmark_dao.CateInfoDao.Get(ctx, req.ProjectId, bookMarkItem.CateId)
		if err != nil {
			return &project_bookmark_api.GetBookMarkResponse{
				Code:         project_bookmark_api.GetBookMarkResponse_CODE_NO_CATE,
				ErrMsg:       "书签分类不存在",
				BookMarkInfo: emptyInfo,
			}, nil
		}
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{bookMarkItem.CreateUserId})
	if err != nil {
		return nil, err
	}
	//生成结果
	info := bookMarkItem.ToBookMarkInfo()
	info.CateName = cateItem.CateName
	if len(userItemList) == 1 {
		info.CreateDisplayName = userItemList[0].BasicInfo.DisplayName
		info.CreateLogoUri = userItemList[0].BasicInfo.LogoUri
	}
	return &project_bookmark_api.GetBookMarkResponse{
		Code:         project_bookmark_api.GetBookMarkResponse_CODE_OK,
		BookMarkInfo: info,
		Content:      contentItem.Content,
	}, nil
}

func (apiImpl *ProjectBookMarkApiImpl) RemoveBookMark(ctx context.Context, req *project_bookmark_api.RemoveBookMarkRequest) (*project_bookmark_api.RemoveBookMarkResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_bookmark_api.RemoveBookMarkResponse{
			Code:   project_bookmark_api.RemoveBookMarkResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_bookmark_api.RemoveBookMarkResponse{
			Code:   project_bookmark_api.RemoveBookMarkResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_bookmark_api.RemoveBookMarkResponse{
			Code:   project_bookmark_api.RemoveBookMarkResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_bookmark_api.RemoveBookMarkResponse{
			Code:   project_bookmark_api.RemoveBookMarkResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//只有管理员可以删除书签
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_bookmark_api.RemoveBookMarkResponse{
			Code:   project_bookmark_api.RemoveBookMarkResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	bookMarkItem, err := bookmark_dao.BookMarkInfoDao.Get(ctx, req.ProjectId, req.BookMarkId)
	if err != nil {
		return &project_bookmark_api.RemoveBookMarkResponse{
			Code:   project_bookmark_api.RemoveBookMarkResponse_CODE_NO_BOOKMARK,
			ErrMsg: "书签不存在",
		}, nil
	}

	cateItem := &bookmark_dao.CateInfoDbItem{
		CateName: "未分类书签",
	}
	if bookMarkItem.CateId != "" {
		cateItem, err = bookmark_dao.CateInfoDao.Get(ctx, req.ProjectId, bookMarkItem.CateId)
		if err != nil {
			return nil, err
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookmark_dao.BookMarkInfoDao.Remove(sessCtx, req.ProjectId, req.BookMarkId)
		if err != nil {
			return nil, err
		}
		err = bookmark_dao.BookMarkContentDao.Remove(sessCtx, req.BookMarkId)
		if err != nil {
			return nil, err
		}
		if bookMarkItem.CateId != "" {
			count, err := bookmark_dao.BookMarkInfoDao.Count(sessCtx, req.ProjectId, true, bookMarkItem.CateId)
			if err != nil {
				return nil, err
			}
			err = bookmark_dao.CateInfoDao.UpdateBookMarkCount(sessCtx, req.ProjectId, bookMarkItem.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		return &project_bookmark_api.RemoveBookMarkResponse{
			Code: project_bookmark_api.RemoveBookMarkResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveBookMarkEvent(sessionItem, projectItem, bookMarkItem, cateItem, req.BookMarkId, time.Now().UnixNano()/1e6)
	//更新search index
	go search_dao.BookMarkIndexDao.Remove(req.BookMarkId)
	return ret.(*project_bookmark_api.RemoveBookMarkResponse), nil
}

func (apiImpl *ProjectBookMarkApiImpl) SetBookMarkCate(ctx context.Context, req *project_bookmark_api.SetBookMarkCateRequest) (*project_bookmark_api.SetBookMarkCateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_bookmark_api.SetBookMarkCateResponse{
			Code:   project_bookmark_api.SetBookMarkCateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_bookmark_api.SetBookMarkCateResponse{
			Code:   project_bookmark_api.SetBookMarkCateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_bookmark_api.SetBookMarkCateResponse{
			Code:   project_bookmark_api.SetBookMarkCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_bookmark_api.SetBookMarkCateResponse{
			Code:   project_bookmark_api.SetBookMarkCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//只有管理员可以更新书签分类
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_bookmark_api.SetBookMarkCateResponse{
			Code:   project_bookmark_api.SetBookMarkCateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	bookMarkItem, err := bookmark_dao.BookMarkInfoDao.Get(ctx, req.ProjectId, req.BookMarkId)
	if err != nil {
		return &project_bookmark_api.SetBookMarkCateResponse{
			Code:   project_bookmark_api.SetBookMarkCateResponse_CODE_NO_BOOKMARK,
			ErrMsg: "书签不存在",
		}, nil
	}
	contentItem, err := bookmark_dao.BookMarkContentDao.Get(ctx, req.BookMarkId)
	if err != nil {
		return &project_bookmark_api.SetBookMarkCateResponse{
			Code:   project_bookmark_api.SetBookMarkCateResponse_CODE_NO_BOOKMARK,
			ErrMsg: "书签不存在",
		}, nil
	}

	oldCateItem := &bookmark_dao.CateInfoDbItem{
		CateName: "未分类书签",
	}
	if bookMarkItem.CateId != "" {
		oldCateItem, err = bookmark_dao.CateInfoDao.Get(ctx, req.ProjectId, bookMarkItem.CateId)
		if err != nil {
			return &project_bookmark_api.SetBookMarkCateResponse{
				Code:   project_bookmark_api.SetBookMarkCateResponse_CODE_NO_CATE,
				ErrMsg: "书签分类不存在",
			}, nil
		}
	}

	newCateItem := &bookmark_dao.CateInfoDbItem{
		CateName: "未分类书签",
	}

	if req.CateId != "" {
		newCateItem, err = bookmark_dao.CateInfoDao.Get(ctx, req.ProjectId, req.CateId)
		if err != nil {
			return &project_bookmark_api.SetBookMarkCateResponse{
				Code:   project_bookmark_api.SetBookMarkCateResponse_CODE_NO_CATE,
				ErrMsg: "书签分类不存在",
			}, nil
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = bookmark_dao.BookMarkInfoDao.UpdateCateId(sessCtx, req.ProjectId, req.BookMarkId, req.CateId)
		if err != nil {
			return nil, err
		}
		if bookMarkItem.CateId != "" {
			count, err := bookmark_dao.BookMarkInfoDao.Count(sessCtx, req.ProjectId, true, bookMarkItem.CateId)
			if err != nil {
				return nil, err
			}
			err = bookmark_dao.CateInfoDao.UpdateBookMarkCount(sessCtx, req.ProjectId, bookMarkItem.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		if req.CateId != "" {
			count, err := bookmark_dao.BookMarkInfoDao.Count(sessCtx, req.ProjectId, true, req.CateId)
			if err != nil {
				return nil, err
			}
			err = bookmark_dao.CateInfoDao.UpdateBookMarkCount(sessCtx, req.ProjectId, req.CateId, count)
			if err != nil {
				return nil, err
			}
		}
		return &project_bookmark_api.SetBookMarkCateResponse{
			Code: project_bookmark_api.SetBookMarkCateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addSetBookMarkCateEvent(sessionItem, projectItem, bookMarkItem, oldCateItem, newCateItem, req.BookMarkId, time.Now().UnixNano()/1e6)
	//更新search index
	go search_dao.BookMarkIndexDao.Update(req.BookMarkId, &search_dao.BookMarkIndexDbItem{
		ProjectId: req.ProjectId,
		TimeStamp: bookMarkItem.CreateTime,
		Title:     bookMarkItem.Title,
		Content:   contentItem.Content,
		CateId:    req.CateId,
	})
	return ret.(*project_bookmark_api.SetBookMarkCateResponse), nil
}
