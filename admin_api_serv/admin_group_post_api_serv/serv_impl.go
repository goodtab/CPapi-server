package admin_group_post_api_serv

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/group_post_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/group_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

type GroupPostAdminApiImpl struct {
	group_post_api.UnimplementedGroupPostAdminApiServer
	adminCfgPath string
}

func NewGroupPostAdminApiImpl(adminCfgPath string) *GroupPostAdminApiImpl {
	return &GroupPostAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *GroupPostAdminApiImpl) ListAudit(ctx context.Context, req *group_post_api.AdminListAuditRequest) (*group_post_api.AdminListAuditResponse, error) {
	emptyList := []*group_post_api.PostKeyInfo{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &group_post_api.AdminListAuditResponse{
			Code:        group_post_api.AdminListAuditResponse_CODE_WRONG_SESSION,
			ErrMsg:      "会话不存在",
			PostKeyList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &group_post_api.AdminListAuditResponse{
			Code:        group_post_api.AdminListAuditResponse_CODE_NOT_AUTH,
			ErrMsg:      "未授权会话",
			PostKeyList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Group.Read {
		return &group_post_api.AdminListAuditResponse{
			Code:        group_post_api.AdminListAuditResponse_CODE_NO_PERMISSION,
			ErrMsg:      "没有权限",
			PostKeyList: emptyList,
		}, nil
	}

	count, err := group_dao.RecommendAuditDao.Count(ctx, uint32(req.AuditState))
	if err != nil {
		return nil, err
	}
	auditItemList, err := group_dao.RecommendAuditDao.List(ctx, uint32(req.AuditState), int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	postIdList := []string{}
	groupIdList := []string{}
	for _, auditItem := range auditItemList {
		postIdList = append(postIdList, auditItem.PostId)
		groupIdList = append(groupIdList, auditItem.GroupId)
	}

	groupItemList, err := group_dao.GroupInfoDao.ListById(ctx, groupIdList)
	if err != nil {
		return nil, err
	}
	groupNameMap := map[string]string{}
	for _, groupItem := range groupItemList {
		groupNameMap[groupItem.GroupId] = groupItem.GroupName
	}

	postKeyItemList, err := group_dao.PostDao.ListById(ctx, postIdList)
	if err != nil {
		return nil, err
	}
	//补全用户信息
	userIdList := []string{}
	for _, postKeyItem := range postKeyItemList {
		userIdList = append(userIdList, postKeyItem.CreateUserId)
		userIdList = append(userIdList, postKeyItem.UpdateUserId)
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
	postKeyList := []*group_post_api.PostKeyInfo{}
	for _, postKeyItem := range postKeyItemList {
		postKey := postKeyItem.ToPostKeyInfo()
		postKey.GroupName = groupNameMap[postKey.GroupId]
		postKey.AuditState = req.AuditState
		createUser, ok := userItemMap[postKeyItem.CreateUserId]
		if ok {
			postKey.CreateDisplayName = createUser.BasicInfo.DisplayName
			postKey.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[postKeyItem.UpdateUserId]
		if ok {
			postKey.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			postKey.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		postKey.UserPerm = &group_post_api.UserPostPerm{} //忽略权限计算
		postKeyList = append(postKeyList, postKey)
	}

	return &group_post_api.AdminListAuditResponse{
		Code:        group_post_api.AdminListAuditResponse_CODE_OK,
		TotalCount:  count,
		PostKeyList: postKeyList,
	}, nil
}

func (apiImpl *GroupPostAdminApiImpl) AgreeRecommend(ctx context.Context, req *group_post_api.AdminAgreeRecommendRequest) (*group_post_api.AdminAgreeRecommendResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &group_post_api.AdminAgreeRecommendResponse{
			Code:   group_post_api.AdminAgreeRecommendResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &group_post_api.AdminAgreeRecommendResponse{
			Code:   group_post_api.AdminAgreeRecommendResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Group.AuditRecommend {
		return &group_post_api.AdminAgreeRecommendResponse{
			Code:   group_post_api.AdminAgreeRecommendResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	auditItem, err := group_dao.RecommendAuditDao.Get(ctx, req.GroupId, req.PostId)
	if err != nil {
		return &group_post_api.AdminAgreeRecommendResponse{
			Code:   group_post_api.AdminAgreeRecommendResponse_CODE_WRONG_STATE,
			ErrMsg: "未申请进入推荐列表",
		}, nil
	}
	if auditItem.AuditState != uint32(group_post_api.POST_AUDIT_STATE_POST_AUDIT_APPLY) {
		return &group_post_api.AdminAgreeRecommendResponse{
			Code:   group_post_api.AdminAgreeRecommendResponse_CODE_WRONG_STATE,
			ErrMsg: "错误的申请状态",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.RecommendAuditDao.UpdateAuditState(sessCtx, req.GroupId, req.PostId, uint32(group_post_api.POST_AUDIT_STATE_POST_AUDIT_AGREE))
		if err != nil {
			return nil, err
		}
		err = group_dao.RecommendDao.Insert(sessCtx, &group_dao.RecommendDbItem{
			PostId:    req.PostId,
			GroupId:   req.GroupId,
			AgreeTime: nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &group_post_api.AdminAgreeRecommendResponse{
			Code: group_post_api.AdminAgreeRecommendResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.AdminAgreeRecommendResponse), nil
}

func (apiImpl *GroupPostAdminApiImpl) RefuseRecommend(ctx context.Context, req *group_post_api.AdminRefuseRecommendRequest) (*group_post_api.AdminRefuseRecommendResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &group_post_api.AdminRefuseRecommendResponse{
			Code:   group_post_api.AdminRefuseRecommendResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &group_post_api.AdminRefuseRecommendResponse{
			Code:   group_post_api.AdminRefuseRecommendResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Group.AuditRecommend {
		return &group_post_api.AdminRefuseRecommendResponse{
			Code:   group_post_api.AdminRefuseRecommendResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	auditItem, err := group_dao.RecommendAuditDao.Get(ctx, req.GroupId, req.PostId)
	if err != nil {
		return &group_post_api.AdminRefuseRecommendResponse{
			Code:   group_post_api.AdminRefuseRecommendResponse_CODE_WRONG_STATE,
			ErrMsg: "未申请进入推荐列表",
		}, nil
	}
	if auditItem.AuditState != uint32(group_post_api.POST_AUDIT_STATE_POST_AUDIT_APPLY) {
		return &group_post_api.AdminRefuseRecommendResponse{
			Code:   group_post_api.AdminRefuseRecommendResponse_CODE_WRONG_STATE,
			ErrMsg: "错误的申请状态",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = group_dao.RecommendDao.Remove(sessCtx, req.GroupId, req.PostId)
		if err != nil {
			return nil, err
		}
		err = group_dao.RecommendAuditDao.UpdateAuditState(sessCtx, req.GroupId, req.PostId, uint32(group_post_api.POST_AUDIT_STATE_POST_AUDIT_REFUSE))
		if err != nil {
			return nil, err
		}
		return &group_post_api.AdminRefuseRecommendResponse{
			Code: group_post_api.AdminRefuseRecommendResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*group_post_api.AdminRefuseRecommendResponse), nil
}
