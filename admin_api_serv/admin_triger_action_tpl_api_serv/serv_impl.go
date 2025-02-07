//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_triger_action_tpl_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas-org/api-server/config"
	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/triger_dao"
	"atomgit.com/openlinksaas-org/api-server/triger_impl"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_triger_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/triger_action_tpl_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/proto"
)

type TrigerActionTplAdminApiImpl struct {
	triger_action_tpl_api.UnimplementedTrigerActionTplAdminApiServer
	adminCfg *config.AdminCfg
}

func NewTrigerActionTplAdminApiImpl(adminCfg *config.AdminCfg) *TrigerActionTplAdminApiImpl {
	return &TrigerActionTplAdminApiImpl{adminCfg: adminCfg}
}

func (apiImpl *TrigerActionTplAdminApiImpl) Create(ctx context.Context, req *triger_action_tpl_api.AdminCreateRequest) (*triger_action_tpl_api.AdminCreateResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_tpl_api.AdminCreateResponse{
			Code:   triger_action_tpl_api.AdminCreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &triger_action_tpl_api.AdminCreateResponse{
			Code:   triger_action_tpl_api.AdminCreateResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.TrigerActionTplPerm.Create {
		return &triger_action_tpl_api.AdminCreateResponse{
			Code:   triger_action_tpl_api.AdminCreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	typeInfoMap := map[string]*project_triger_api.TrigerTypeInfo{}

	for _, runner := range triger_impl.TrigerRunnerList {
		typeInfo := runner.GetTypeInfo()
		typeInfoMap[typeInfo.TypeId] = typeInfo
	}

	attrKeyMap := map[string]bool{}

	for _, typeId := range req.TrigerTypeIdList {
		typeInfo, ok := typeInfoMap[typeId]
		if !ok {
			return &triger_action_tpl_api.AdminCreateResponse{
				Code:   triger_action_tpl_api.AdminCreateResponse_CODE_NO_TRIGER_TYPE,
				ErrMsg: "触发器类型不存在",
			}, nil
		}
		for _, attrDescGroup := range typeInfo.AttrDescGroupList {
			for _, attrDesc := range attrDescGroup.AttrDescList {
				attrKeyMap[attrDesc.AttrKey] = true
			}
		}
	}

	for _, filterItem := range req.Filter.FilterItemList {
		_, ok := attrKeyMap[filterItem.AttrKey]
		if !ok {
			return &triger_action_tpl_api.AdminCreateResponse{
				Code:   triger_action_tpl_api.AdminCreateResponse_CODE_WRONG_FILTER,
				ErrMsg: "错误的过滤参数",
			}, nil
		}
	}

	filterData, err := proto.Marshal(req.Filter)
	if err != nil {
		return nil, err
	}
	permData, err := proto.Marshal(req.Perm)
	if err != nil {
		return nil, err
	}

	actionTplId := uuid.NewString()
	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		extraAttrDefineList := []triger_dao.ExtraAttrDefineDbItem{}
		for _, attrDefine := range req.ExtraAttrDefineList {
			extraAttrDefineList = append(extraAttrDefineList, triger_dao.ExtraAttrDefineDbItem{
				Key:  attrDefine.Key,
				Desc: attrDefine.Desc,
			})
		}
		err = triger_dao.ActionTplInfoDao.Insert(sessCtx, &triger_dao.ActionTplInfoDbItem{
			ActionTplId:         actionTplId,
			ActionTplName:       req.ActionTplName,
			TrigerTypeIdList:    req.TrigerTypeIdList,
			FilterData:          filterData,
			PermData:            permData,
			ExtraAttrDefineList: extraAttrDefineList,
			ScriptContent:       req.ScriptContent,
			CreateTime:          nowTime,
			UpdateTime:          nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &triger_action_tpl_api.AdminCreateResponse{
			Code:        triger_action_tpl_api.AdminCreateResponse_CODE_OK,
			ActionTplId: actionTplId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_tpl_api.AdminCreateResponse), nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) Remove(ctx context.Context, req *triger_action_tpl_api.AdminRemoveRequest) (*triger_action_tpl_api.AdminRemoveResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_tpl_api.AdminRemoveResponse{
			Code:   triger_action_tpl_api.AdminRemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &triger_action_tpl_api.AdminRemoveResponse{
			Code:   triger_action_tpl_api.AdminRemoveResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.TrigerActionTplPerm.Remove {
		return &triger_action_tpl_api.AdminRemoveResponse{
			Code:   triger_action_tpl_api.AdminRemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := triger_dao.ActionTplInfoDao.Exist(ctx, req.ActionTplId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &triger_action_tpl_api.AdminRemoveResponse{
			Code: triger_action_tpl_api.AdminRemoveResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionTplInfoDao.Remove(sessCtx, req.ActionTplId)
		if err != nil {
			return nil, err
		}
		return &triger_action_tpl_api.AdminRemoveResponse{
			Code: triger_action_tpl_api.AdminRemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_tpl_api.AdminRemoveResponse), nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdateBasic(ctx context.Context, req *triger_action_tpl_api.AdminUpdateBasicRequest) (*triger_action_tpl_api.AdminUpdateBasicResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_tpl_api.AdminUpdateBasicResponse{
			Code:   triger_action_tpl_api.AdminUpdateBasicResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &triger_action_tpl_api.AdminUpdateBasicResponse{
			Code:   triger_action_tpl_api.AdminUpdateBasicResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.TrigerActionTplPerm.Update {
		return &triger_action_tpl_api.AdminUpdateBasicResponse{
			Code:   triger_action_tpl_api.AdminUpdateBasicResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := triger_dao.ActionTplInfoDao.Exist(ctx, req.ActionTplId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &triger_action_tpl_api.AdminUpdateBasicResponse{
			Code:   triger_action_tpl_api.AdminUpdateBasicResponse_CODE_NO_ACTION_TPL,
			ErrMsg: "执行动作模板不存在",
		}, nil
	}

	typeInfoMap := map[string]*project_triger_api.TrigerTypeInfo{}

	for _, runner := range triger_impl.TrigerRunnerList {
		typeInfo := runner.GetTypeInfo()
		typeInfoMap[typeInfo.TypeId] = typeInfo
	}
	for _, typeId := range req.TrigerTypeIdList {
		_, ok := typeInfoMap[typeId]
		if !ok {
			return &triger_action_tpl_api.AdminUpdateBasicResponse{
				Code:   triger_action_tpl_api.AdminUpdateBasicResponse_CODE_NO_TRIGER_TYPE,
				ErrMsg: "触发器类型不存在",
			}, nil
		}
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionTplInfoDao.UpdateBasic(sessCtx, req.ActionTplId, req.ActionTplName, req.TrigerTypeIdList, nowTime)
		if err != nil {
			return nil, err
		}
		return &triger_action_tpl_api.AdminUpdateBasicResponse{
			Code: triger_action_tpl_api.AdminUpdateBasicResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_tpl_api.AdminUpdateBasicResponse), nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdateFilter(ctx context.Context, req *triger_action_tpl_api.AdminUpdateFilterRequest) (*triger_action_tpl_api.AdminUpdateFilterResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_tpl_api.AdminUpdateFilterResponse{
			Code:   triger_action_tpl_api.AdminUpdateFilterResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &triger_action_tpl_api.AdminUpdateFilterResponse{
			Code:   triger_action_tpl_api.AdminUpdateFilterResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.TrigerActionTplPerm.Update {
		return &triger_action_tpl_api.AdminUpdateFilterResponse{
			Code:   triger_action_tpl_api.AdminUpdateFilterResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	tplItem, err := triger_dao.ActionTplInfoDao.Get(ctx, req.ActionTplId)
	if err != nil {
		return &triger_action_tpl_api.AdminUpdateFilterResponse{
			Code:   triger_action_tpl_api.AdminUpdateFilterResponse_CODE_NO_ACTION_TPL,
			ErrMsg: "执行动作模板不存在",
		}, nil
	}

	typeInfoMap := map[string]*project_triger_api.TrigerTypeInfo{}

	for _, runner := range triger_impl.TrigerRunnerList {
		typeInfo := runner.GetTypeInfo()
		typeInfoMap[typeInfo.TypeId] = typeInfo
	}

	attrKeyMap := map[string]bool{}

	for _, typeId := range tplItem.TrigerTypeIdList {
		typeInfo, ok := typeInfoMap[typeId]
		if !ok {
			continue
		}
		for _, attrDescGroup := range typeInfo.AttrDescGroupList {
			for _, attrDesc := range attrDescGroup.AttrDescList {
				attrKeyMap[attrDesc.AttrKey] = true
			}
		}
	}

	for _, filterItem := range req.Filter.FilterItemList {
		_, ok := attrKeyMap[filterItem.AttrKey]
		if !ok {
			return &triger_action_tpl_api.AdminUpdateFilterResponse{
				Code:   triger_action_tpl_api.AdminUpdateFilterResponse_CODE_WRONG_FILTER,
				ErrMsg: "错误的过滤参数",
			}, nil
		}
	}

	filterData, err := proto.Marshal(req.Filter)
	if err != nil {
		return nil, err
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionTplInfoDao.UpdateFilter(sessCtx, req.ActionTplId, filterData, nowTime)
		if err != nil {
			return nil, err
		}
		return &triger_action_tpl_api.AdminUpdateFilterResponse{
			Code: triger_action_tpl_api.AdminUpdateFilterResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_tpl_api.AdminUpdateFilterResponse), nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdatePerm(ctx context.Context, req *triger_action_tpl_api.AdminUpdatePermRequest) (*triger_action_tpl_api.AdminUpdatePermResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_tpl_api.AdminUpdatePermResponse{
			Code:   triger_action_tpl_api.AdminUpdatePermResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &triger_action_tpl_api.AdminUpdatePermResponse{
			Code:   triger_action_tpl_api.AdminUpdatePermResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.TrigerActionTplPerm.Update {
		return &triger_action_tpl_api.AdminUpdatePermResponse{
			Code:   triger_action_tpl_api.AdminUpdatePermResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := triger_dao.ActionTplInfoDao.Exist(ctx, req.ActionTplId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &triger_action_tpl_api.AdminUpdatePermResponse{
			Code:   triger_action_tpl_api.AdminUpdatePermResponse_CODE_NO_ACTION_TPL,
			ErrMsg: "执行动作模板不存在",
		}, nil
	}

	permData, err := proto.Marshal(req.Perm)
	if err != nil {
		return nil, err
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionTplInfoDao.UpdatePerm(sessCtx, req.ActionTplId, permData, nowTime)
		if err != nil {
			return nil, err
		}
		return &triger_action_tpl_api.AdminUpdatePermResponse{
			Code: triger_action_tpl_api.AdminUpdatePermResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_tpl_api.AdminUpdatePermResponse), nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdateScriptContent(ctx context.Context, req *triger_action_tpl_api.AdminUpdateScriptContentRequest) (*triger_action_tpl_api.AdminUpdateScriptContentResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_tpl_api.AdminUpdateScriptContentResponse{
			Code:   triger_action_tpl_api.AdminUpdateScriptContentResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &triger_action_tpl_api.AdminUpdateScriptContentResponse{
			Code:   triger_action_tpl_api.AdminUpdateScriptContentResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.TrigerActionTplPerm.Update {
		return &triger_action_tpl_api.AdminUpdateScriptContentResponse{
			Code:   triger_action_tpl_api.AdminUpdateScriptContentResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := triger_dao.ActionTplInfoDao.Exist(ctx, req.ActionTplId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &triger_action_tpl_api.AdminUpdateScriptContentResponse{
			Code:   triger_action_tpl_api.AdminUpdateScriptContentResponse_CODE_NO_ACTION_TPL,
			ErrMsg: "执行动作模板不存在",
		}, nil
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = triger_dao.ActionTplInfoDao.UpdateScriptContent(sessCtx, req.ActionTplId, req.ScriptContent, nowTime)
		if err != nil {
			return nil, err
		}
		return &triger_action_tpl_api.AdminUpdateScriptContentResponse{
			Code: triger_action_tpl_api.AdminUpdateScriptContentResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_tpl_api.AdminUpdateScriptContentResponse), nil
}

func (apiImpl *TrigerActionTplAdminApiImpl) UpdateExtraAttrDefine(ctx context.Context, req *triger_action_tpl_api.AdminUpdateExtraAttrDefineRequest) (*triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse, error) {
	adminSess, ok := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok {
		return &triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse{
			Code:   triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !adminSess.AuthOk {
		return &triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse{
			Code:   triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, adminSess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.TrigerActionTplPerm.Update {
		return &triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse{
			Code:   triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := triger_dao.ActionTplInfoDao.Exist(ctx, req.ActionTplId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse{
			Code:   triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse_CODE_NO_ACTION_TPL,
			ErrMsg: "执行动作模板不存在",
		}, nil
	}

	nowTime := time.Now().UnixMilli()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		extraAttrDefineList := []triger_dao.ExtraAttrDefineDbItem{}
		for _, attrDefine := range req.ExtraAttrDefineList {
			extraAttrDefineList = append(extraAttrDefineList, triger_dao.ExtraAttrDefineDbItem{
				Key:  attrDefine.Key,
				Desc: attrDefine.Desc,
			})
		}
		err = triger_dao.ActionTplInfoDao.UpdateExtraAttrDefine(sessCtx, req.ActionTplId, extraAttrDefineList, nowTime)
		if err != nil {
			return nil, err
		}
		return &triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse{
			Code: triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*triger_action_tpl_api.AdminUpdateExtraAttrDefineResponse), nil
}
