//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_skill_center_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_center_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *SkillCenterAdminApiImpl) CreateSkillPoint(ctx context.Context, req *skill_center_api.AdminCreateSkillPointRequest) (*skill_center_api.AdminCreateSkillPointResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminCreateSkillPointResponse{
			Code:   skill_center_api.AdminCreateSkillPointResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminCreateSkillPointResponse{
			Code:   skill_center_api.AdminCreateSkillPointResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.CreatePoint {
		return &skill_center_api.AdminCreateSkillPointResponse{
			Code:   skill_center_api.AdminCreateSkillPointResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminCreateSkillPointResponse{
			Code:   skill_center_api.AdminCreateSkillPointResponse_CODE_NO_CATE,
			ErrMsg: "技能分类不存在",
		}, nil
	}

	if req.ParentFolderId != "" {
		exist, err = skill_center_dao.FolderDao.Exist(ctx, req.CateId, req.ParentFolderId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &skill_center_api.AdminCreateSkillPointResponse{
				Code:   skill_center_api.AdminCreateSkillPointResponse_CODE_NO_PARENT_FOLDER,
				ErrMsg: "技能父目录不存在",
			}, nil
		}
	}

	pointId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.PointDao.Insert(sessCtx, &skill_center_dao.SkillPointInfoDbItem{
			PointId:        pointId,
			PointName:      req.PointName,
			ParentFolderId: req.ParentFolderId,
			CateId:         req.CateId,
			Weight:         req.Weight,
			FullPointName:  "",
			CreateTime:     nowTime,
			UpdateTime:     nowTime,
		})
		if err != nil {
			return nil, err
		}
		//更新父目录计数
		if req.ParentFolderId != "" {
			count, err := skill_center_dao.PointDao.Count(sessCtx, req.CateId, true, req.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = skill_center_dao.FolderDao.UpdateSubPointCount(sessCtx, req.CateId, req.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//更新分类计数
		count, err := skill_center_dao.PointDao.Count(sessCtx, req.CateId, false, "")
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.CateDao.UpdatePointCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		//更新技能点fullname
		err = apiImpl.adjustFullName(sessCtx, req.CateId, true, pointId)
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminCreateSkillPointResponse{
			Code:    skill_center_api.AdminCreateSkillPointResponse_CODE_OK,
			PointId: pointId,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminCreateSkillPointResponse), nil
}

func (apiImpl *SkillCenterAdminApiImpl) UpdateSkillPoint(ctx context.Context, req *skill_center_api.AdminUpdateSkillPointRequest) (*skill_center_api.AdminUpdateSkillPointResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminUpdateSkillPointResponse{
			Code:   skill_center_api.AdminUpdateSkillPointResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminUpdateSkillPointResponse{
			Code:   skill_center_api.AdminUpdateSkillPointResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.UpdatePoint {
		return &skill_center_api.AdminUpdateSkillPointResponse{
			Code:   skill_center_api.AdminUpdateSkillPointResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminUpdateSkillPointResponse{
			Code:   skill_center_api.AdminUpdateSkillPointResponse_CODE_NO_CATE,
			ErrMsg: "技能分类不存在",
		}, nil
	}

	exist, err = skill_center_dao.PointDao.Exist(ctx, req.CateId, req.PointId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminUpdateSkillPointResponse{
			Code:   skill_center_api.AdminUpdateSkillPointResponse_CODE_NO_POINT,
			ErrMsg: "技能点不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.PointDao.Update(sessCtx, req.CateId, req.PointId, req.PointName, req.Weight, nowTime)
		if err != nil {
			return nil, err
		}
		//更新技能点fullname
		err = apiImpl.adjustFullName(sessCtx, req.CateId, true, req.PointId)
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminUpdateSkillPointResponse{
			Code: skill_center_api.AdminUpdateSkillPointResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminUpdateSkillPointResponse), nil
}

func (apiImpl *SkillCenterAdminApiImpl) RemoveSkillPoint(ctx context.Context, req *skill_center_api.AdminRemoveSkillPointRequest) (*skill_center_api.AdminRemoveSkillPointResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminRemoveSkillPointResponse{
			Code:   skill_center_api.AdminRemoveSkillPointResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminRemoveSkillPointResponse{
			Code:   skill_center_api.AdminRemoveSkillPointResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.RemovePoint {
		return &skill_center_api.AdminRemoveSkillPointResponse{
			Code:   skill_center_api.AdminRemoveSkillPointResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminRemoveSkillPointResponse{
			Code:   skill_center_api.AdminRemoveSkillPointResponse_CODE_NO_CATE,
			ErrMsg: "技能分类不存在",
		}, nil
	}

	pointItem, err := skill_center_dao.PointDao.Get(ctx, req.CateId, req.PointId)
	if err != nil { //记录不存在
		return &skill_center_api.AdminRemoveSkillPointResponse{
			Code: skill_center_api.AdminRemoveSkillPointResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.PointDao.Remove(sessCtx, req.CateId, req.PointId)
		if err != nil {
			return nil, err
		}
		//更新父目录计数
		if pointItem.ParentFolderId != "" {
			count, err := skill_center_dao.PointDao.Count(sessCtx, req.CateId, true, pointItem.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = skill_center_dao.FolderDao.UpdateSubPointCount(sessCtx, req.CateId, pointItem.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//更新分类计数
		count, err := skill_center_dao.PointDao.Count(sessCtx, req.CateId, false, "")
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.CateDao.UpdatePointCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminRemoveSkillPointResponse{
			Code: skill_center_api.AdminRemoveSkillPointResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminRemoveSkillPointResponse), nil
}

func (apiImpl *SkillCenterAdminApiImpl) MoveSkillPoint(ctx context.Context, req *skill_center_api.AdminMoveSkillPointRequest) (*skill_center_api.AdminMoveSkillPointResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminMoveSkillPointResponse{
			Code:   skill_center_api.AdminMoveSkillPointResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminMoveSkillPointResponse{
			Code:   skill_center_api.AdminMoveSkillPointResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.MovePoint {
		return &skill_center_api.AdminMoveSkillPointResponse{
			Code:   skill_center_api.AdminMoveSkillPointResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminMoveSkillPointResponse{
			Code:   skill_center_api.AdminMoveSkillPointResponse_CODE_NO_CATE,
			ErrMsg: "技能分类不存在",
		}, nil
	}

	pointItem, err := skill_center_dao.PointDao.Get(ctx, req.CateId, req.PointId)
	if err != nil {
		return &skill_center_api.AdminMoveSkillPointResponse{
			Code:   skill_center_api.AdminMoveSkillPointResponse_CODE_NO_POINT,
			ErrMsg: "技能点不存在",
		}, nil
	}
	if pointItem.ParentFolderId == req.ParentFolderId {
		return &skill_center_api.AdminMoveSkillPointResponse{
			Code: skill_center_api.AdminMoveSkillPointResponse_CODE_OK,
		}, nil
	}

	if req.ParentFolderId != "" {
		exist, err = skill_center_dao.FolderDao.Exist(ctx, req.CateId, req.ParentFolderId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &skill_center_api.AdminMoveSkillPointResponse{
				Code:   skill_center_api.AdminMoveSkillPointResponse_CODE_NO_PARENT_FOLDER,
				ErrMsg: "技能父目录不存在",
			}, nil
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.PointDao.UpdateParentFolder(sessCtx, req.CateId, req.PointId, req.ParentFolderId)
		if err != nil {
			return nil, err
		}
		//更新旧目录计数
		if pointItem.ParentFolderId != "" {
			count, err := skill_center_dao.PointDao.Count(sessCtx, req.CateId, true, pointItem.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = skill_center_dao.FolderDao.UpdateSubPointCount(sessCtx, req.CateId, pointItem.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//更新新目录计数
		if req.ParentFolderId != "" {
			count, err := skill_center_dao.PointDao.Count(sessCtx, req.CateId, true, req.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = skill_center_dao.FolderDao.UpdateSubPointCount(sessCtx, req.CateId, req.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//更新技能点fullname
		err = apiImpl.adjustFullName(sessCtx, req.CateId, true, req.PointId)
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminMoveSkillPointResponse{
			Code: skill_center_api.AdminMoveSkillPointResponse_CODE_OK,
		}, nil
	})

	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminMoveSkillPointResponse), nil
}
