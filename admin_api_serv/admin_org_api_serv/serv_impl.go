package admin_org_api_serv

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/org_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_common"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/org_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

type OrgAdminApiImpl struct {
	org_api.UnimplementedOrgAdminApiServer
	adminCfgPath string
}

func NewOrgAdminApiImpl(adminCfgPath string) *OrgAdminApiImpl {
	return &OrgAdminApiImpl{adminCfgPath: adminCfgPath}
}

func (apiImpl *OrgAdminApiImpl) CreateDepartMent(ctx context.Context, req *org_api.AdminCreateDepartMentRequest) (*org_api.AdminCreateDepartMentResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &org_api.AdminCreateDepartMentResponse{
			Code:   org_api.AdminCreateDepartMentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &org_api.AdminCreateDepartMentResponse{
			Code:   org_api.AdminCreateDepartMentResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Org.Create {
		return &org_api.AdminCreateDepartMentResponse{
			Code:   org_api.AdminCreateDepartMentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if req.ParentDepartMentId != "" {
		exist, err := org_dao.DepartMentDao.Exist(ctx, req.ParentDepartMentId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &org_api.AdminCreateDepartMentResponse{
				Code:   org_api.AdminCreateDepartMentResponse_CODE_NO_DEPARTMENT,
				ErrMsg: "部门不存在",
			}, nil
		}
	}

	departMentId := uuid.NewString()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = org_dao.DepartMentDao.Insert(sessCtx, &org_dao.DepartMentInfoDbItem{
			DepartMentId:       departMentId,
			Name:               req.Name,
			ParentDepartMentId: req.ParentDepartMentId,
			SubDepartMentCount: 0,
		})
		if err != nil {
			return nil, err
		}
		//更新父节点部门数量
		if req.ParentDepartMentId != "" {
			count, err := org_dao.DepartMentDao.CountByParent(sessCtx, req.ParentDepartMentId)
			if err != nil {
				return nil, err
			}
			err = org_dao.DepartMentDao.UpdateSubCount(sessCtx, req.ParentDepartMentId, count)
			if err != nil {
				return nil, err
			}
		}
		return &org_api.AdminCreateDepartMentResponse{
			Code:         org_api.AdminCreateDepartMentResponse_CODE_OK,
			DepartMentId: departMentId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*org_api.AdminCreateDepartMentResponse), nil
}

func (apiImpl *OrgAdminApiImpl) UpdateDepartMent(ctx context.Context, req *org_api.AdminUpdateDepartMentRequest) (*org_api.AdminUpdateDepartMentResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &org_api.AdminUpdateDepartMentResponse{
			Code:   org_api.AdminUpdateDepartMentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &org_api.AdminUpdateDepartMentResponse{
			Code:   org_api.AdminUpdateDepartMentResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Org.Update {
		return &org_api.AdminUpdateDepartMentResponse{
			Code:   org_api.AdminUpdateDepartMentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := org_dao.DepartMentDao.Exist(ctx, req.DepartMentId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &org_api.AdminUpdateDepartMentResponse{
			Code:   org_api.AdminUpdateDepartMentResponse_CODE_NO_DEPARTMENT,
			ErrMsg: "部门不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = org_dao.DepartMentDao.UpdateName(sessCtx, req.DepartMentId, req.Name)
		if err != nil {
			return nil, err
		}
		return &org_api.AdminUpdateDepartMentResponse{
			Code: org_api.AdminUpdateDepartMentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*org_api.AdminUpdateDepartMentResponse), nil
}

func (apiImpl *OrgAdminApiImpl) ListDepartMent(ctx context.Context, req *org_api.AdminListDepartMentRequest) (*org_api.AdminListDepartMentResponse, error) {
	emptyDepartList := []*org_api.DepartMentInfo{}
	emptyPathList := []*org_api.PathElement{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &org_api.AdminListDepartMentResponse{
			Code:            org_api.AdminListDepartMentResponse_CODE_WRONG_SESSION,
			ErrMsg:          "会话不存在",
			DepartMentList:  emptyDepartList,
			PathElementList: emptyPathList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &org_api.AdminListDepartMentResponse{
			Code:            org_api.AdminListDepartMentResponse_CODE_NOT_AUTH,
			ErrMsg:          "未授权会话",
			DepartMentList:  emptyDepartList,
			PathElementList: emptyPathList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Org.Read {
		return &org_api.AdminListDepartMentResponse{
			Code:            org_api.AdminListDepartMentResponse_CODE_NO_PERMISSION,
			ErrMsg:          "没有权限",
			DepartMentList:  emptyDepartList,
			PathElementList: emptyPathList,
		}, nil
	}

	parentDepartItem := &org_dao.DepartMentInfoDbItem{
		Name: "组织结构",
	}

	if req.ParentDepartMentId != "" {
		tmpItem, err := org_dao.DepartMentDao.Get(ctx, req.ParentDepartMentId)
		if err != nil {
			return &org_api.AdminListDepartMentResponse{
				Code:            org_api.AdminListDepartMentResponse_CODE_NO_DEPARTMENT,
				ErrMsg:          "部门不存在",
				DepartMentList:  emptyDepartList,
				PathElementList: emptyPathList,
			}, nil
		}
		parentDepartItem = tmpItem
	}

	departItemList, err := org_dao.DepartMentDao.ListByParent(ctx, req.ParentDepartMentId)
	if err != nil {
		return nil, err
	}
	pathItemList, err := apiImpl.calcPathElementList(ctx, parentDepartItem)
	if err != nil {
		return nil, err
	}
	departList := []*org_api.DepartMentInfo{}
	for _, departItem := range departItemList {
		departList = append(departList, departItem.ToDepartMentInfo())
	}
	return &org_api.AdminListDepartMentResponse{
		Code:            org_api.AdminListDepartMentResponse_CODE_OK,
		DepartMentList:  departList,
		PathElementList: pathItemList,
	}, nil
}

func (apiImpl *OrgAdminApiImpl) calcPathElementList(ctx context.Context, departItem *org_dao.DepartMentInfoDbItem) ([]*org_api.PathElement, error) {
	tmpList := []*org_api.PathElement{
		{
			DepartMentId: departItem.DepartMentId,
			Name:         departItem.Name,
		},
	}
	for {
		if departItem.ParentDepartMentId == "" {
			if departItem.DepartMentId != "" {
				tmpList = append(tmpList, &org_api.PathElement{
					Name: "组织结构",
				})
			}
			break
		}
		var err error
		departItem, err = org_dao.DepartMentDao.Get(ctx, departItem.ParentDepartMentId)
		if err != nil {
			return nil, err
		}
		tmpList = append(tmpList, &org_api.PathElement{
			DepartMentId: departItem.DepartMentId,
			Name:         departItem.Name,
		})
		//检查是否出现循环引用
		tmpMap := map[string]bool{}
		for _, tmpItem := range tmpList {
			_, ok := tmpMap[tmpItem.DepartMentId]
			if ok {
				return nil, fmt.Errorf("path in circular reference")
			}
			tmpMap[tmpItem.DepartMentId] = true
		}
	}
	for i, j := 0, len(tmpList)-1; i < j; i, j = i+1, j-1 {
		tmpList[i], tmpList[j] = tmpList[j], tmpList[i]
	}
	return tmpList, nil
}

func (apiImpl *OrgAdminApiImpl) MoveDepartMent(ctx context.Context, req *org_api.AdminMoveDepartMentRequest) (*org_api.AdminMoveDepartMentResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &org_api.AdminMoveDepartMentResponse{
			Code:   org_api.AdminMoveDepartMentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &org_api.AdminMoveDepartMentResponse{
			Code:   org_api.AdminMoveDepartMentResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Org.Move {
		return &org_api.AdminMoveDepartMentResponse{
			Code:   org_api.AdminMoveDepartMentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	departMentItem, err := org_dao.DepartMentDao.Get(ctx, req.DepartMentId)
	if err != nil {
		return &org_api.AdminMoveDepartMentResponse{
			Code:   org_api.AdminMoveDepartMentResponse_CODE_NO_DEPARTMENT,
			ErrMsg: "部门不存在",
		}, nil
	}
	if req.ParentDepartMentId != "" {
		parentDepartItem, err := org_dao.DepartMentDao.Get(ctx, req.ParentDepartMentId)
		if err != nil {
			return &org_api.AdminMoveDepartMentResponse{
				Code:   org_api.AdminMoveDepartMentResponse_CODE_NO_PARENT_DEPARTMENT,
				ErrMsg: "目标部门不存在",
			}, nil
		}
		pathElementList, err := apiImpl.calcPathElementList(ctx, parentDepartItem)
		if err != nil {
			return nil, err
		}
		for _, pathElement := range pathElementList {
			if pathElement.DepartMentId == req.DepartMentId {
				return &org_api.AdminMoveDepartMentResponse{
					Code:   org_api.AdminMoveDepartMentResponse_CODE_NOT_MOVE_SELF_SUB,
					ErrMsg: "不能移动到子部门",
				}, nil
			}
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = org_dao.DepartMentDao.UpdateParent(sessCtx, req.DepartMentId, req.ParentDepartMentId)
		if err != nil {
			return nil, err
		}
		//计算原父节点部门数量
		oldCount, err := org_dao.DepartMentDao.CountByParent(sessCtx, departMentItem.ParentDepartMentId)
		if err != nil {
			return nil, err
		}
		err = org_dao.DepartMentDao.UpdateSubCount(sessCtx, departMentItem.ParentDepartMentId, oldCount)
		if err != nil {
			return nil, err
		}
		//计算新父节点部门数量
		newCount, err := org_dao.DepartMentDao.CountByParent(sessCtx, req.ParentDepartMentId)
		if err != nil {
			return nil, err
		}
		err = org_dao.DepartMentDao.UpdateSubCount(sessCtx, req.ParentDepartMentId, newCount)
		if err != nil {
			return nil, err
		}
		return &org_api.AdminMoveDepartMentResponse{
			Code: org_api.AdminMoveDepartMentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*org_api.AdminMoveDepartMentResponse), nil
}

func (apiImpl *OrgAdminApiImpl) RemoveDepartMent(ctx context.Context, req *org_api.AdminRemoveDepartMentRequest) (*org_api.AdminRemoveDepartMentResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &org_api.AdminRemoveDepartMentResponse{
			Code:   org_api.AdminRemoveDepartMentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &org_api.AdminRemoveDepartMentResponse{
			Code:   org_api.AdminRemoveDepartMentResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Org.Remove {
		return &org_api.AdminRemoveDepartMentResponse{
			Code:   org_api.AdminRemoveDepartMentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	departItem, err := org_dao.DepartMentDao.Get(ctx, req.DepartMentId)
	if err != nil {
		return &org_api.AdminRemoveDepartMentResponse{
			Code:   org_api.AdminRemoveDepartMentResponse_CODE_NO_DEPARTMENT,
			ErrMsg: "部门不存在",
		}, nil
	}
	if departItem.UserCount > 0 {
		return &org_api.AdminRemoveDepartMentResponse{
			Code:   org_api.AdminRemoveDepartMentResponse_CODE_HAS_DEPARTMENT_USER,
			ErrMsg: "还有部门成员",
		}, nil
	}
	//检查子部门数量
	count, err := org_dao.DepartMentDao.CountByParent(ctx, req.DepartMentId)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return &org_api.AdminRemoveDepartMentResponse{
			Code:   org_api.AdminRemoveDepartMentResponse_CODE_HAS_SUB_DEPARTMENT,
			ErrMsg: "还有子部门",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = org_dao.DepartMentDao.Remove(sessCtx, req.DepartMentId)
		if err != nil {
			return nil, err
		}
		err = org_dao.DepartMentUserDao.RemoveByDepartMent(sessCtx, req.DepartMentId)
		if err != nil {
			return nil, err
		}
		//更新父节点部门数量
		count, err := org_dao.DepartMentDao.CountByParent(sessCtx, departItem.ParentDepartMentId)
		if err != nil {
			return nil, err
		}
		err = org_dao.DepartMentDao.UpdateSubCount(sessCtx, departItem.ParentDepartMentId, count)
		if err != nil {
			return nil, err
		}
		return &org_api.AdminRemoveDepartMentResponse{
			Code: org_api.AdminRemoveDepartMentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*org_api.AdminRemoveDepartMentResponse), nil
}

func (apiImpl *OrgAdminApiImpl) AddDepartMentUser(ctx context.Context, req *org_api.AdminAddDepartMentUserRequest) (*org_api.AdminAddDepartMentUserResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &org_api.AdminAddDepartMentUserResponse{
			Code:   org_api.AdminAddDepartMentUserResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &org_api.AdminAddDepartMentUserResponse{
			Code:   org_api.AdminAddDepartMentUserResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Org.AddUser {
		return &org_api.AdminAddDepartMentUserResponse{
			Code:   org_api.AdminAddDepartMentUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := org_dao.DepartMentDao.Exist(ctx, req.DepartMentId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &org_api.AdminAddDepartMentUserResponse{
			Code:   org_api.AdminAddDepartMentUserResponse_CODE_NO_DEPARTMENT,
			ErrMsg: "部门不存在",
		}, nil
	}
	exist, err = org_dao.DepartMentUserDao.Exist(ctx, req.DepartMentId, req.UserId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &org_api.AdminAddDepartMentUserResponse{
			Code:   org_api.AdminAddDepartMentUserResponse_CODE_HAS_DEPARTMENT_USER,
			ErrMsg: "部门成员已存在",
		}, nil
	}
	exist, err = user_dao.UserInfoDao.ExistById(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &org_api.AdminAddDepartMentUserResponse{
			Code:   org_api.AdminAddDepartMentUserResponse_CODE_NO_USER,
			ErrMsg: "用户不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = org_dao.DepartMentUserDao.Insert(sessCtx, &org_dao.DepartMentUserDbItem{
			DepartMentId: req.DepartMentId,
			UserId:       req.UserId,
			TimeStamp:    time.Now().UnixNano() / 1e6,
		})
		if err != nil {
			return nil, err
		}
		err = org_dao.DepartMentDao.IncUserCount(sessCtx, req.DepartMentId)
		if err != nil {
			return nil, err
		}
		return &org_api.AdminAddDepartMentUserResponse{
			Code: org_api.AdminAddDepartMentUserResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*org_api.AdminAddDepartMentUserResponse), nil
}

func (apiImpl *OrgAdminApiImpl) RemoveDepartMentUser(ctx context.Context, req *org_api.AdminRemoveDepartMentUserRequest) (*org_api.AdminRemoveDepartMentUserResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &org_api.AdminRemoveDepartMentUserResponse{
			Code:   org_api.AdminRemoveDepartMentUserResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &org_api.AdminRemoveDepartMentUserResponse{
			Code:   org_api.AdminRemoveDepartMentUserResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Org.RemoveUser {
		return &org_api.AdminRemoveDepartMentUserResponse{
			Code:   org_api.AdminRemoveDepartMentUserResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := org_dao.DepartMentDao.Exist(ctx, req.DepartMentId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &org_api.AdminRemoveDepartMentUserResponse{
			Code:   org_api.AdminRemoveDepartMentUserResponse_CODE_NO_DEPARTMENT,
			ErrMsg: "部门不存在",
		}, nil
	}
	exist, err = org_dao.DepartMentUserDao.Exist(ctx, req.DepartMentId, req.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &org_api.AdminRemoveDepartMentUserResponse{
			Code:   org_api.AdminRemoveDepartMentUserResponse_CODE_NO_DEPARTMENT_USER,
			ErrMsg: "部门成员不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		removed, err := org_dao.DepartMentUserDao.Remove(sessCtx, req.DepartMentId, req.UserId)
		if err != nil {
			return nil, err
		}
		if removed {
			err = org_dao.DepartMentDao.DecUserCount(sessCtx, req.DepartMentId)
			if err != nil {
				return nil, err
			}
		}
		return &org_api.AdminRemoveDepartMentUserResponse{
			Code: org_api.AdminRemoveDepartMentUserResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*org_api.AdminRemoveDepartMentUserResponse), nil
}

func (apiImpl *OrgAdminApiImpl) ListDepartMentUser(ctx context.Context, req *org_api.AdminListDepartMentUserRequest) (*org_api.AdminListDepartMentUserResponse, error) {
	emptyList := []*org_api.DepartMentUserInfo{}

	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &org_api.AdminListDepartMentUserResponse{
			Code:         org_api.AdminListDepartMentUserResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			UserInfoList: emptyList,
		}, nil
	}
	dao.CacheDao.KeepAdminSessionAlive(ctx, req.AdminSessionId) //skip error check
	if !sess.AuthOk {
		return &org_api.AdminListDepartMentUserResponse{
			Code:         org_api.AdminListDepartMentUserResponse_CODE_NOT_AUTH,
			ErrMsg:       "未授权会话",
			UserInfoList: emptyList,
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(apiImpl.adminCfgPath, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.Perm.Org.Read {
		return &org_api.AdminListDepartMentUserResponse{
			Code:         org_api.AdminListDepartMentUserResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			UserInfoList: emptyList,
		}, nil
	}

	departItem, err := org_dao.DepartMentDao.Get(ctx, req.DepartMentId)
	if err != nil {
		return &org_api.AdminListDepartMentUserResponse{
			Code:         org_api.AdminListDepartMentUserResponse_CODE_NO_DEPARTMENT,
			ErrMsg:       "部门不存在",
			UserInfoList: emptyList,
		}, nil
	}

	count, err := org_dao.DepartMentUserDao.CountByDepartMent(ctx, req.DepartMentId)
	if err != nil {
		return nil, err
	}

	departUserItemList, err := org_dao.DepartMentUserDao.ListByDepartMent(ctx, req.DepartMentId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, departUserItem := range departUserItemList {
		memberUserIdList = append(memberUserIdList, departUserItem.UserId)
	}
	memberInfoList, err := api_common.ListMemberInfoByUserId(ctx, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//生成结果
	infoList := []*org_api.DepartMentUserInfo{}
	for _, departUserItem := range departUserItemList {
		info := departUserItem.ToDepartMentUserInfo()
		info.DepartMentName = departItem.Name
		memberInfo, ok := memberInfoMap[departUserItem.UserId]
		if ok {
			info.UserDisplayName = memberInfo.DisplayName
			info.UserLogoUri = memberInfo.LogoUri
		}
		infoList = append(infoList, info)
	}
	return &org_api.AdminListDepartMentUserResponse{
		Code:         org_api.AdminListDepartMentUserResponse_CODE_OK,
		TotalCount:   count,
		UserInfoList: infoList,
	}, nil
}
