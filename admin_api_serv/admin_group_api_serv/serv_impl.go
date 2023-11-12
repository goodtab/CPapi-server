package admin_group_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/group_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/group_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

type GroupAdminApiImpl struct {
	group_api.UnimplementedGroupAdminApiServer
	adminCfgPath string
}

func NewGroupAdminApiImpl(adminCfgPath string) *GroupAdminApiImpl {
	return &GroupAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *GroupAdminApiImpl) List(ctx context.Context, req *group_api.AdminListRequest) (*group_api.AdminListResponse, error) {
	emptyList := []*group_api.GroupInfo{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &group_api.AdminListResponse{
			Code:      group_api.AdminListResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			GroupList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &group_api.AdminListResponse{
			Code:      group_api.AdminListResponse_CODE_NOT_AUTH,
			ErrMsg:    "未授权会话",
			GroupList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Group.Read {
		return &group_api.AdminListResponse{
			Code:      group_api.AdminListResponse_CODE_NO_PERMISSION,
			ErrMsg:    "没有权限",
			GroupList: emptyList,
		}, nil
	}

	count, err := group_dao.GroupInfoDao.CountByAdmin(ctx, req.FilterPub, req.FilterByKeyword, req.Keyword)
	if err != nil {
		return nil, err
	}
	groupItemList, err := group_dao.GroupInfoDao.ListByAdmin(ctx, req.FilterPub, req.FilterByKeyword, req.Keyword, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	//补充用户信息
	userIdList := []string{}
	for _, groupItem := range groupItemList {
		userIdList = append(userIdList, groupItem.OwnerUserId)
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
	groupList := []*group_api.GroupInfo{}
	for _, groupItem := range groupItemList {
		group := groupItem.ToGroupInfo()
		userItem, ok := userItemMap[groupItem.OwnerUserId]
		if ok {
			group.OwnerDisplayName = userItem.BasicInfo.DisplayName
			group.OwnerLogoUri = userItem.BasicInfo.LogoUri
		}
		groupList = append(groupList, group)
	}

	return &group_api.AdminListResponse{
		Code:       group_api.AdminListResponse_CODE_OK,
		TotalCount: count,
		GroupList:  groupList,
	}, nil
}

func (apiImpl *GroupAdminApiImpl) UpdatePub(ctx context.Context, req *group_api.AdminUpdatePubRequest) (*group_api.AdminUpdatePubResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &group_api.AdminUpdatePubResponse{
			Code:   group_api.AdminUpdatePubResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &group_api.AdminUpdatePubResponse{
			Code:   group_api.AdminUpdatePubResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Group.UpdateGroup {
		return &group_api.AdminUpdatePubResponse{
			Code:   group_api.AdminUpdatePubResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.GroupInfoDao.UpdatePub(sessCtx, req.GroupId, req.PubGroup)
		if err != nil {
			return nil, err
		}
		if !req.PubGroup {
			//清除推荐帖子
			err = group_dao.RecommendDao.RemoveByGroup(ctx, req.GroupId)
			if err != nil {
				return nil, err
			}
			//清除推荐审核状态
			err = group_dao.RecommendAuditDao.RemoveByGroup(ctx, req.GroupId)
			if err != nil {
				return nil, err
			}
		}
		return &group_api.AdminUpdatePubResponse{
			Code: group_api.AdminUpdatePubResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_api.AdminUpdatePubResponse), nil
}
