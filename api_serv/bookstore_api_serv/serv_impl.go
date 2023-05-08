package bookstore_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/bookstore_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/bookstore_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_book_shelf_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_book_shelf_dao"
)

type BookstoreApiImpl struct {
	bookstore_api.UnimplementedBookstoreApiServer
}

func (apiImpl *BookstoreApiImpl) ListCate(ctx context.Context, req *bookstore_api.ListCateRequest) (*bookstore_api.ListCateResponse, error) {
	cateItemList, err := bookstore_dao.CateDao.List(ctx)
	if err != nil {
		return nil, err
	}
	cateInfoList := []*bookstore_api.CateInfo{}
	for _, cateItem := range cateItemList {
		cateInfoList = append(cateInfoList, cateItem.ToCateInfo())
	}
	return &bookstore_api.ListCateResponse{
		Code:     bookstore_api.ListCateResponse_CODE_OK,
		CateList: cateInfoList,
	}, nil
}

func (apiImpl *BookstoreApiImpl) ListBook(ctx context.Context, req *bookstore_api.ListBookRequest) (*bookstore_api.ListBookResponse, error) {
	count, err := bookstore_dao.BookDao.Count(ctx, req.ListParam)
	if err != nil {
		return nil, err
	}
	bookItemList, err := bookstore_dao.BookDao.List(ctx, req.ListParam, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	cateItemList, err := bookstore_dao.CateDao.List(ctx)
	if err != nil {
		return nil, err
	}
	cateMap := map[string]string{}
	for _, cateItem := range cateItemList {
		cateMap[cateItem.CateId] = cateItem.CateName
	}

	infoList := []*bookstore_api.BookInfo{}
	for _, bookItem := range bookItemList {
		cateName := cateMap[bookItem.CateId]
		infoList = append(infoList, bookItem.ToBookInfo(cateName))
	}

	return &bookstore_api.ListBookResponse{
		Code:       bookstore_api.ListBookResponse_CODE_OK,
		TotalCount: count,
		BookList:   infoList,
	}, nil
}

func (apiImpl *BookstoreApiImpl) GetBookExtra(ctx context.Context, req *bookstore_api.GetBookExtraRequest) (*bookstore_api.GetBookExtraResponse, error) {
	emptyInfo := &bookstore_api.BookExtraInfo{
		TocList: []*bookstore_api.TocValue{},
	}
	exist, err := bookstore_dao.BookDao.Exist(ctx, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &bookstore_api.GetBookExtraResponse{
			Code:      bookstore_api.GetBookExtraResponse_CODE_NO_BOOK,
			ErrMsg:    "书籍不存在",
			ExtraInfo: emptyInfo,
		}, nil
	}
	extraItem, err := bookstore_dao.BookExtraDao.Get(ctx, req.BookId)
	if err != nil {
		return &bookstore_api.GetBookExtraResponse{
			Code:      bookstore_api.GetBookExtraResponse_CODE_OK,
			ExtraInfo: emptyInfo,
		}, nil
	} else {
		return &bookstore_api.GetBookExtraResponse{
			Code:      bookstore_api.GetBookExtraResponse_CODE_OK,
			ExtraInfo: extraItem.ToBookExtra(),
		}, nil
	}
}

func (apiImpl *BookstoreApiImpl) GetInstallInfo(ctx context.Context, req *bookstore_api.GetInstallInfoRequest) (*bookstore_api.GetInstallInfoResponse, error) {
	emptyInfo := &bookstore_api.InstallInfo{
		ProjectList: []*bookstore_api.ProjectInstallInfo{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &bookstore_api.GetInstallInfoResponse{
			Code:        bookstore_api.GetInstallInfoResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			InstallInfo: emptyInfo,
		}, nil
	}

	bookItem, err := bookstore_dao.BookDao.Get(ctx, req.BookId)
	if err != nil {
		return &bookstore_api.GetInstallInfoResponse{
			Code:        bookstore_api.GetInstallInfoResponse_CODE_NO_BOOK,
			ErrMsg:      "书籍不存在",
			InstallInfo: emptyInfo,
		}, nil
	}

	userBookIdList, err := user_book_shelf_dao.BookDao.QueryByStoreFileId(ctx, sessionItem.UserId, bookItem.FileId)
	if err != nil {
		return nil, err
	}
	projectIdList, err := project_dao.MemberInfoDao.ListProjectByMember(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	projectInfoList, err := project_dao.ProjectInfoDao.ListById(ctx, projectIdList, true, false)
	if err != nil {
		return nil, err
	}

	roleInfoList, err := project_dao.MemberRoleDao.ListByProjectIdList(ctx, projectIdList)
	if err != nil {
		return nil, err
	}
	roleInfoMap := map[string]*project_dao.RoleInfoDbItem{}
	for _, roleInfo := range roleInfoList {
		roleInfoMap[roleInfo.RoleId] = roleInfo
	}
	memberInfoList, err := project_dao.MemberInfoDao.ListMemberByProjectAndUser(ctx, projectIdList, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]*project_dao.MemberInfoDbItem{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.ProjectId] = memberInfo
	}

	prjInstallList, err := project_book_shelf_dao.BookDao.ListInstallProject(ctx, projectIdList, bookItem.FileId)
	if err != nil {
		return nil, err
	}
	prjInstallMap := map[string]bool{}
	for _, prjId := range prjInstallList {
		prjInstallMap[prjId] = true
	}

	projectInstallList := []*bookstore_api.ProjectInstallInfo{}
	for _, projectInfo := range projectInfoList {
		canInstall := false
		if projectInfo.OwnerUserId == sessionItem.UserId {
			canInstall = true
		} else {
			memberInfo, ok := memberInfoMap[projectInfo.ProjectId]
			if ok {
				roleInfo, ok := roleInfoMap[memberInfo.RoleId]
				if ok && roleInfo.BasicInfo.Admin {
					canInstall = true
				}
			}
		}
		projectInstallList = append(projectInstallList, &bookstore_api.ProjectInstallInfo{
			ProjectId:   projectInfo.ProjectId,
			ProjectName: projectInfo.BasicInfo.ProjectName,
			HasInstall:  prjInstallMap[projectInfo.ProjectId],
			CanInstall:  canInstall,
		})
	}

	return &bookstore_api.GetInstallInfoResponse{
		Code: bookstore_api.GetInstallInfoResponse_CODE_OK,
		InstallInfo: &bookstore_api.InstallInfo{
			UserInstall: len(userBookIdList) > 0,
			ProjectList: projectInstallList,
		},
	}, nil
}
