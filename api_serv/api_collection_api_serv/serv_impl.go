package api_collection_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/api_collection_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/api_coll_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ApiCollectionApiImpl struct {
	api_collection_api.UnimplementedApiCollectionApiServer
}

func (apiImpl *ApiCollectionApiImpl) UpdateName(ctx context.Context, req *api_collection_api.UpdateNameRequest) (*api_collection_api.UpdateNameResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &api_collection_api.UpdateNameResponse{
			Code:   api_collection_api.UpdateNameResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &api_collection_api.UpdateNameResponse{
			Code:   api_collection_api.UpdateNameResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &api_collection_api.UpdateNameResponse{
			Code:   api_collection_api.UpdateNameResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &api_collection_api.UpdateNameResponse{
			Code:   api_collection_api.UpdateNameResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	infoItem, err := api_coll_dao.InfoDao.Get(ctx, req.ProjectId, req.ApiCollId)
	if err != nil {
		return &api_collection_api.UpdateNameResponse{
			Code:   api_collection_api.UpdateNameResponse_CODE_NO_API,
			ErrMsg: "API集合不存在",
		}, nil
	}

	canEdit := false
	for _, memberUserId := range infoItem.EditMemberUserIdList {
		if memberUserId == sessionItem.UserId {
			canEdit = true
			break
		}
	}
	if !canEdit {
		return &api_collection_api.UpdateNameResponse{
			Code:   api_collection_api.UpdateNameResponse_CODE_NO_API,
			ErrMsg: "API集合不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = api_coll_dao.InfoDao.UpdateName(sessCtx, req.ProjectId, req.ApiCollId, req.Name, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &api_collection_api.UpdateNameResponse{
			Code: api_collection_api.UpdateNameResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*api_collection_api.UpdateNameResponse), nil
}

func (apiImpl *ApiCollectionApiImpl) UpdateDefaultAddr(ctx context.Context, req *api_collection_api.UpdateDefaultAddrRequest) (*api_collection_api.UpdateDefaultAddrResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &api_collection_api.UpdateDefaultAddrResponse{
			Code:   api_collection_api.UpdateDefaultAddrResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &api_collection_api.UpdateDefaultAddrResponse{
			Code:   api_collection_api.UpdateDefaultAddrResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &api_collection_api.UpdateDefaultAddrResponse{
			Code:   api_collection_api.UpdateDefaultAddrResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &api_collection_api.UpdateDefaultAddrResponse{
			Code:   api_collection_api.UpdateDefaultAddrResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	infoItem, err := api_coll_dao.InfoDao.Get(ctx, req.ProjectId, req.ApiCollId)
	if err != nil {
		return &api_collection_api.UpdateDefaultAddrResponse{
			Code:   api_collection_api.UpdateDefaultAddrResponse_CODE_NO_API,
			ErrMsg: "API集合不存在",
		}, nil
	}

	canEdit := false
	for _, memberUserId := range infoItem.EditMemberUserIdList {
		if memberUserId == sessionItem.UserId {
			canEdit = true
			break
		}
	}

	if !canEdit {
		return &api_collection_api.UpdateDefaultAddrResponse{
			Code:   api_collection_api.UpdateDefaultAddrResponse_CODE_NO_API,
			ErrMsg: "API集合不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = api_coll_dao.InfoDao.UpdateDefaultAddr(sessCtx, req.ProjectId, req.ApiCollId, req.DefaultAddr, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &api_collection_api.UpdateDefaultAddrResponse{
			Code: api_collection_api.UpdateDefaultAddrResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*api_collection_api.UpdateDefaultAddrResponse), nil
}

func (apiImpl *ApiCollectionApiImpl) UpdateEditMember(ctx context.Context, req *api_collection_api.UpdateEditMemberRequest) (*api_collection_api.UpdateEditMemberResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &api_collection_api.UpdateEditMemberResponse{
			Code:   api_collection_api.UpdateEditMemberResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &api_collection_api.UpdateEditMemberResponse{
			Code:   api_collection_api.UpdateEditMemberResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &api_collection_api.UpdateEditMemberResponse{
			Code:   api_collection_api.UpdateEditMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &api_collection_api.UpdateEditMemberResponse{
			Code:   api_collection_api.UpdateEditMemberResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &api_collection_api.UpdateEditMemberResponse{
			Code:   api_collection_api.UpdateEditMemberResponse_CODE_NO_API,
			ErrMsg: "API集合不存在",
		}, nil
	}

	exist, err := api_coll_dao.InfoDao.Exist(ctx, req.ProjectId, req.ApiCollId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &api_collection_api.UpdateEditMemberResponse{
			Code:   api_collection_api.UpdateEditMemberResponse_CODE_NO_API,
			ErrMsg: "API集合不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = api_coll_dao.InfoDao.UpdateEditMemberList(sessCtx, req.ProjectId, req.ApiCollId, req.MemberUserIdList, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &api_collection_api.UpdateEditMemberResponse{
			Code: api_collection_api.UpdateEditMemberResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*api_collection_api.UpdateEditMemberResponse), nil
}

func (apiImpl *ApiCollectionApiImpl) List(ctx context.Context, req *api_collection_api.ListRequest) (*api_collection_api.ListResponse, error) {
	emptyList := []*api_collection_api.ApiCollInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &api_collection_api.ListResponse{
			Code:     api_collection_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &api_collection_api.ListResponse{
			Code:     api_collection_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &api_collection_api.ListResponse{
			Code:     api_collection_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count, err := api_coll_dao.InfoDao.Count(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	infoItemList, err := api_coll_dao.InfoDao.List(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充用户信息
	userIdList := []string{}
	for _, infoItem := range infoItemList {
		userIdList = append(userIdList, infoItem.CreateUserId)
		userIdList = append(userIdList, infoItem.UpdateUserId)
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
	infoList := []*api_collection_api.ApiCollInfo{}
	for _, infoItem := range infoItemList {
		info := infoItem.ToApiCollInfo()
		createUser, ok := userItemMap[infoItem.CreateUserId]
		if ok {
			info.CreateDisplayName = createUser.BasicInfo.DisplayName
			info.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[infoItem.UpdateUserId]
		if ok {
			info.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			info.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
			info.CanRemove = true
		}
		for _, memberUserId := range infoItem.EditMemberUserIdList {
			if memberUserId == sessionItem.UserId {
				info.CanRemove = true
			}
		}
		infoList = append(infoList, info)
	}
	return &api_collection_api.ListResponse{
		Code:       api_collection_api.ListResponse_CODE_OK,
		TotalCount: count,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *ApiCollectionApiImpl) Get(ctx context.Context, req *api_collection_api.GetRequest) (*api_collection_api.GetResponse, error) {
	emptyInfo := &api_collection_api.ApiCollInfo{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &api_collection_api.GetResponse{
			Code:   api_collection_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyInfo,
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &api_collection_api.GetResponse{
			Code:   api_collection_api.GetResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyInfo,
		}, nil
	} else if err == utils.ErrNoRole {
		return &api_collection_api.GetResponse{
			Code:   api_collection_api.GetResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyInfo,
		}, nil
	} else if err != nil {
		return nil, err
	}

	infoItem, err := api_coll_dao.InfoDao.Get(ctx, req.ProjectId, req.ApiCollId)
	if err != nil {
		return &api_collection_api.GetResponse{
			Code:   api_collection_api.GetResponse_CODE_NO_API,
			ErrMsg: "API集合不存在",
			Info:   emptyInfo,
		}, nil
	}
	//补充用户信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{infoItem.CreateUserId, infoItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//生成结果
	info := infoItem.ToApiCollInfo()
	createUser, ok := userItemMap[infoItem.CreateUserId]
	if ok {
		info.CreateDisplayName = createUser.BasicInfo.DisplayName
		info.CreateLogoUri = createUser.BasicInfo.LogoUri
	}
	updateUser, ok := userItemMap[infoItem.UpdateUserId]
	if ok {
		info.UpdateDisplayName = updateUser.BasicInfo.DisplayName
		info.UpdateLogoUri = updateUser.BasicInfo.LogoUri
	}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		info.CanRemove = true
	}
	for _, memberUserId := range infoItem.EditMemberUserIdList {
		if memberUserId == sessionItem.UserId {
			info.CanRemove = true
		}
	}

	return &api_collection_api.GetResponse{
		Code: api_collection_api.GetResponse_CODE_OK,
		Info: info,
	}, nil
}

func (apiImpl *ApiCollectionApiImpl) Remove(ctx context.Context, req *api_collection_api.RemoveRequest) (*api_collection_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_API,
			ErrMsg: "API集合不存在",
		}, nil
	}

	infoItem, err := api_coll_dao.InfoDao.Get(ctx, req.ProjectId, req.ApiCollId)
	if err != nil {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_API,
			ErrMsg: "API集合不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		if infoItem.ApiCollType == uint32(api_collection_api.API_COLL_TYPE_API_COLL_GRPC) {
			err = api_coll_dao.GrpcExtraDao.Remove(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
		} else if infoItem.ApiCollType == uint32(api_collection_api.API_COLL_TYPE_API_COLL_OPENAPI) {
			err = api_coll_dao.OpenApiExtraDao.Remove(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
		} else if infoItem.ApiCollType == uint32(api_collection_api.API_COLL_TYPE_API_COLL_CUSTOM) {
			err = api_coll_dao.CustomExtraDao.Remove(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
			err = api_coll_dao.ApiGroupDao.RemoveByColl(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
			err = api_coll_dao.ApiItemDao.RemoveByColl(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
		}
		err = api_coll_dao.InfoDao.Remove(sessCtx, req.ProjectId, req.ApiCollId)
		if err != nil {
			return nil, err
		}
		return &api_collection_api.RemoveResponse{
			Code: api_collection_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveApiCollectionEvent(sessionItem, projectItem, req.ApiCollId, infoItem.Name, api_collection_api.API_COLL_TYPE(infoItem.ApiCollType), time.Now().UnixNano()/1e6)
	return ret.(*api_collection_api.RemoveResponse), nil
}
