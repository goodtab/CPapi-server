package project_book_shelf_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_book_shelf_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_book_shelf_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectBookShelfApiImpl) AddMark(ctx context.Context, req *project_book_shelf_api.AddMarkRequest) (*project_book_shelf_api.AddMarkResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.AddMarkResponse{
			Code:   project_book_shelf_api.AddMarkResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.AddMarkResponse{
			Code:   project_book_shelf_api.AddMarkResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.AddMarkResponse{
			Code:   project_book_shelf_api.AddMarkResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := project_book_shelf_dao.BookDao.Exist(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_book_shelf_api.AddMarkResponse{
			Code:   project_book_shelf_api.AddMarkResponse_CODE_NO_BOOK,
			ErrMsg: "书本不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	markId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_book_shelf_dao.MarkDao.Insert(sessCtx, &project_book_shelf_dao.MarkInfoDbItem{
			MarkId:      markId,
			BookId:      req.BookId,
			ProjectId:   req.ProjectId,
			MarkUserId:  sessionItem.UserId,
			MarkContent: req.MarkContent,
			CfiRange:    req.CfiRange,
			TimeStamp:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_book_shelf_api.AddMarkResponse{
			Code:   project_book_shelf_api.AddMarkResponse_CODE_OK,
			MarkId: markId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_book_shelf_api.AddMarkResponse), nil
}

func (apiImpl *ProjectBookShelfApiImpl) ListMark(ctx context.Context, req *project_book_shelf_api.ListMarkRequest) (*project_book_shelf_api.ListMarkResponse, error) {
	emptyList := []*project_book_shelf_api.MarkInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.ListMarkResponse{
			Code:     project_book_shelf_api.ListMarkResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	//检测权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.ListMarkResponse{
			Code:     project_book_shelf_api.ListMarkResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.ListMarkResponse{
			Code:     project_book_shelf_api.ListMarkResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := project_book_shelf_dao.BookDao.Exist(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_book_shelf_api.ListMarkResponse{
			Code:     project_book_shelf_api.ListMarkResponse_CODE_NO_BOOK,
			ErrMsg:   "书本不存在",
			InfoList: emptyList,
		}, nil
	}

	markItemList, err := project_book_shelf_dao.MarkDao.ListByBook(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, markItem := range markItemList {
		memberUserIdList = append(memberUserIdList, markItem.MarkUserId)
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//组装响应信息
	infoList := []*project_book_shelf_api.MarkInfo{}
	for _, markItem := range markItemList {
		info := markItem.ToMarkInfo()
		memberInfo, ok := memberInfoMap[markItem.MarkUserId]
		if ok {
			info.MarkDisplayName = memberInfo.DisplayName
			info.MarkLogoUri = memberInfo.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &project_book_shelf_api.ListMarkResponse{
		Code:     project_book_shelf_api.ListMarkResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *ProjectBookShelfApiImpl) GetMark(ctx context.Context, req *project_book_shelf_api.GetMarkRequest) (*project_book_shelf_api.GetMarkResponse, error) {
	emptyInfo := &project_book_shelf_api.MarkInfo{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.GetMarkResponse{
			Code:   project_book_shelf_api.GetMarkResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	//检测权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.GetMarkResponse{
			Code:   project_book_shelf_api.GetMarkResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.GetMarkResponse{
			Code:   project_book_shelf_api.GetMarkResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := project_book_shelf_dao.BookDao.Exist(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_book_shelf_api.GetMarkResponse{
			Code:   project_book_shelf_api.GetMarkResponse_CODE_NO_BOOK,
			ErrMsg: "书本不存在",
			Info:   emptyInfo,
		}, nil
	}

	markItem, err := project_book_shelf_dao.MarkDao.Get(ctx, req.ProjectId, req.BookId, req.MarkId)
	if err != nil {
		return &project_book_shelf_api.GetMarkResponse{
			Code:   project_book_shelf_api.GetMarkResponse_CODE_NO_MARK,
			ErrMsg: "标注不存在",
			Info:   emptyInfo,
		}, nil
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, []string{markItem.MarkUserId})
	if err != nil {
		return nil, err
	}
	info := markItem.ToMarkInfo()
	if len(memberInfoList) > 0 {
		info.MarkDisplayName = memberInfoList[0].DisplayName
		info.MarkLogoUri = memberInfoList[0].LogoUri
	}
	return &project_book_shelf_api.GetMarkResponse{
		Code: project_book_shelf_api.GetMarkResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *ProjectBookShelfApiImpl) RemoveMark(ctx context.Context, req *project_book_shelf_api.RemoveMarkRequest) (*project_book_shelf_api.RemoveMarkResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_book_shelf_api.RemoveMarkResponse{
			Code:   project_book_shelf_api.RemoveMarkResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_book_shelf_api.RemoveMarkResponse{
			Code:   project_book_shelf_api.RemoveMarkResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_book_shelf_api.RemoveMarkResponse{
			Code:   project_book_shelf_api.RemoveMarkResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	exist, err := project_book_shelf_dao.BookDao.Exist(ctx, req.ProjectId, req.BookId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_book_shelf_api.RemoveMarkResponse{
			Code:   project_book_shelf_api.RemoveMarkResponse_CODE_NO_BOOK,
			ErrMsg: "书本不存在",
		}, nil
	}
	markItem, err := project_book_shelf_dao.MarkDao.Get(ctx, req.ProjectId, req.BookId, req.MarkId)
	if err != nil {
		return &project_book_shelf_api.RemoveMarkResponse{
			Code:   project_book_shelf_api.RemoveMarkResponse_CODE_NO_MARK,
			ErrMsg: "标记不存在",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || markItem.MarkUserId == sessionItem.UserId) {
		return &project_book_shelf_api.RemoveMarkResponse{
			Code:   project_book_shelf_api.RemoveMarkResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_book_shelf_dao.MarkDao.Remove(sessCtx, req.ProjectId, req.BookId, req.MarkId)
		if err != nil {
			return nil, err
		}
		return &project_book_shelf_api.RemoveMarkResponse{
			Code: project_book_shelf_api.RemoveMarkResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_book_shelf_api.RemoveMarkResponse), nil
}
