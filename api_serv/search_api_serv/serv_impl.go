package search_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/search_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/search_dao"
)

type SearchApiImpl struct {
	search_api.UnimplementedSearchApiServer
}

func (apiImpl *SearchApiImpl) SearchProjectChannel(ctx context.Context, req *search_api.SearchProjectChannelRequest) (*search_api.SearchProjectChannelResponse, error) {
	emptyList := []*search_api.ChannelResultItem{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &search_api.SearchProjectChannelResponse{
			Code:     search_api.SearchProjectChannelResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			ItemList: emptyList,
		}, nil
	}
	//检查请求参数
	projectIdList := []string{}
	if req.FilterByProjectId {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, sessionItem.UserId, true, false)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &search_api.SearchProjectChannelResponse{
				Code:     search_api.SearchProjectChannelResponse_CODE_NO_PROJECT,
				ErrMsg:   "项目不存在",
				ItemList: emptyList,
			}, nil
		}
		projectIdList = []string{req.ProjectId}
	}
	var err error
	if len(projectIdList) == 0 {
		projectIdList, err = project_dao.MemberInfoDao.ListProjectByMember(ctx, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
	}
	//获取频道列表
	channelIdList, err := channel_dao.ChannelMemberInfoDao.ListIdByMember(ctx, projectIdList, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if req.FilterByChannelId {
		match := false
		for _, channelId := range channelIdList {
			if channelId == req.ChannelId {
				match = true
			}
		}
		if match {
			channelIdList = []string{req.ChannelId}
		} else {
			return &search_api.SearchProjectChannelResponse{
				Code:     search_api.SearchProjectChannelResponse_CODE_NO_CHANNEL,
				ErrMsg:   "频道不存在",
				ItemList: emptyList,
			}, nil
		}
	}
	totalCount, itemList, err := search_dao.ChannelMsgIndexDao.Search(channelIdList, req.Keyword, &search_dao.TimeRangeFilter{
		Filter:        req.FilterByTimeRange,
		FromTimeStamp: req.FromTimeStamp,
		ToTimeStamp:   req.ToTimeStamp,
	}, int(req.Offset), int(req.Limit))
	if nil != err {
		return nil, err
	}
	return &search_api.SearchProjectChannelResponse{
		Code:       search_api.SearchProjectChannelResponse_CODE_OK,
		TotalCount: totalCount,
		ItemList:   itemList,
	}, nil
}

func (apiImpl *SearchApiImpl) SearchProjectIssue(ctx context.Context, req *search_api.SearchProjectIssueRequest) (*search_api.SearchProjectIssueResponse, error) {
	emptyList := []*search_api.IssueResultItem{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &search_api.SearchProjectIssueResponse{
			Code:     search_api.SearchProjectIssueResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			ItemList: emptyList,
		}, nil
	}
	//检查请求参数
	projectIdList := []string{}
	if req.FilterByProjectId {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, sessionItem.UserId, true, false)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &search_api.SearchProjectIssueResponse{
				Code:     search_api.SearchProjectIssueResponse_CODE_NO_PROJECT,
				ErrMsg:   "项目不存在",
				ItemList: emptyList,
			}, nil
		}
		projectIdList = []string{req.ProjectId}
	}
	var err error
	if len(projectIdList) == 0 {
		projectIdList, err = project_dao.MemberInfoDao.ListProjectByMember(ctx, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
	}
	totalCount, itemList, err := search_dao.IssueIndexDao.Search(projectIdList, req.Keyword, int8(req.IssueType), &search_dao.TimeRangeFilter{
		Filter:        req.FilterByTimeRange,
		FromTimeStamp: req.FromTimeStamp,
		ToTimeStamp:   req.ToTimeStamp,
	}, int(req.Offset), int(req.Limit))
	if err != nil {
		return nil, err
	}
	return &search_api.SearchProjectIssueResponse{
		Code:       search_api.SearchProjectIssueResponse_CODE_OK,
		TotalCount: totalCount,
		ItemList:   itemList,
	}, nil
}

func (apiImpl *SearchApiImpl) SearchProjectDoc(ctx context.Context, req *search_api.SearchProjectDocRequest) (*search_api.SearchProjectDocResponse, error) {
	emptyList := []*search_api.DocResultItem{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &search_api.SearchProjectDocResponse{
			Code:     search_api.SearchProjectDocResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			ItemList: emptyList,
		}, nil
	}
	//检查请求参数
	projectIdList := []string{}
	if req.FilterByProjectId {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, sessionItem.UserId, true, false)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &search_api.SearchProjectDocResponse{
				Code:     search_api.SearchProjectDocResponse_CODE_NO_PROJECT,
				ErrMsg:   "项目不存在",
				ItemList: emptyList,
			}, nil
		}
		projectIdList = []string{req.ProjectId}
	}
	var err error
	if len(projectIdList) == 0 {
		projectIdList, err = project_dao.MemberInfoDao.ListProjectByMember(ctx, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
	}
	totalCount, itemList, err := search_dao.DocIndexDao.Search(projectIdList, req.Keyword, req.FilterByDocSpaceId, req.DocSpaceId,
		&search_dao.TimeRangeFilter{
			Filter:        req.FilterByTimeRange,
			FromTimeStamp: req.FromTimeStamp,
			ToTimeStamp:   req.ToTimeStamp,
		},
		int(req.Offset), int(req.Limit))
	if err != nil {
		return nil, err
	}
	return &search_api.SearchProjectDocResponse{
		Code:       search_api.SearchProjectDocResponse_CODE_OK,
		TotalCount: totalCount,
		ItemList:   itemList,
	}, nil
}

func (apiImpl *SearchApiImpl) SearchProjectBookMark(ctx context.Context, req *search_api.SearchProjectBookMarkRequest) (*search_api.SearchProjectBookMarkResponse, error) {
	emptyList := []*search_api.BookMarkResultItem{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &search_api.SearchProjectBookMarkResponse{
			Code:     search_api.SearchProjectBookMarkResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			ItemList: emptyList,
		}, nil
	}
	//检查请求参数
	projectIdList := []string{}
	if req.FilterByProjectId {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, sessionItem.UserId, true, false)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &search_api.SearchProjectBookMarkResponse{
				Code:     search_api.SearchProjectBookMarkResponse_CODE_NO_PROJECT,
				ErrMsg:   "项目不存在",
				ItemList: emptyList,
			}, nil
		}
		projectIdList = []string{req.ProjectId}
	}
	var err error
	if len(projectIdList) == 0 {
		projectIdList, err = project_dao.MemberInfoDao.ListProjectByMember(ctx, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
	}
	totalCount, itemList, err := search_dao.BookMarkIndexDao.Search(projectIdList, req.Keyword, req.FilterByCateId, req.CateId,
		&search_dao.TimeRangeFilter{
			Filter:        req.FilterByTimeRange,
			FromTimeStamp: req.FromTimeStamp,
			ToTimeStamp:   req.ToTimeStamp,
		},
		int(req.Offset), int(req.Limit))
	if err != nil {
		return nil, err
	}
	return &search_api.SearchProjectBookMarkResponse{
		Code:       search_api.SearchProjectBookMarkResponse_CODE_OK,
		TotalCount: totalCount,
		ItemList:   itemList,
	}, nil
}
