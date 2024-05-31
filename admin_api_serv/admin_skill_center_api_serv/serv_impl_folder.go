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

func (apiImpl *SkillCenterAdminApiImpl) CreateSkillFolder(ctx context.Context, req *skill_center_api.AdminCreateSkillFolderRequest) (*skill_center_api.AdminCreateSkillFolderResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminCreateSkillFolderResponse{
			Code:   skill_center_api.AdminCreateSkillFolderResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminCreateSkillFolderResponse{
			Code:   skill_center_api.AdminCreateSkillFolderResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.CreateFolder {
		return &skill_center_api.AdminCreateSkillFolderResponse{
			Code:   skill_center_api.AdminCreateSkillFolderResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminCreateSkillFolderResponse{
			Code:   skill_center_api.AdminCreateSkillFolderResponse_CODE_NO_CATE,
			ErrMsg: "技能分类不存在",
		}, nil
	}
	if req.ParentFolderId != "" {
		exist, err = skill_center_dao.FolderDao.Exist(ctx, req.CateId, req.ParentFolderId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &skill_center_api.AdminCreateSkillFolderResponse{
				Code:   skill_center_api.AdminCreateSkillFolderResponse_CODE_NO_PARENT_FOLDER,
				ErrMsg: "父目录不存在",
			}, nil
		}
	}

	folderId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.FolderDao.Insert(sessCtx, &skill_center_dao.SkillFolderInfoDbItem{
			FolderId:       folderId,
			FolderName:     req.FolderName,
			ParentFolderId: req.ParentFolderId,
			CateId:         req.CateId,
			Weight:         req.Weight,
			SubFolderCount: 0,
			SubPointCount:  0,
			CreateTime:     nowTime,
			UpdateTime:     nowTime,
		})
		if err != nil {
			return nil, err
		}
		//更新父目录计数
		if req.ParentFolderId != "" {
			count, err := skill_center_dao.FolderDao.Count(sessCtx, req.CateId, true, req.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = skill_center_dao.FolderDao.UpdateSubFolderCount(sessCtx, req.CateId, req.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//更新分类计数
		count, err := skill_center_dao.FolderDao.Count(sessCtx, req.CateId, false, "")
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.CateDao.UpdateFolderCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminCreateSkillFolderResponse{
			Code:     skill_center_api.AdminCreateSkillFolderResponse_CODE_OK,
			FolderId: folderId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminCreateSkillFolderResponse), nil
}

func (apiImpl *SkillCenterAdminApiImpl) UpdateSkillFolder(ctx context.Context, req *skill_center_api.AdminUpdateSkillFolderRequest) (*skill_center_api.AdminUpdateSkillFolderResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminUpdateSkillFolderResponse{
			Code:   skill_center_api.AdminUpdateSkillFolderResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminUpdateSkillFolderResponse{
			Code:   skill_center_api.AdminUpdateSkillFolderResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.UpdateFolder {
		return &skill_center_api.AdminUpdateSkillFolderResponse{
			Code:   skill_center_api.AdminUpdateSkillFolderResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminUpdateSkillFolderResponse{
			Code:   skill_center_api.AdminUpdateSkillFolderResponse_CODE_NO_CATE,
			ErrMsg: "技能分类不存在",
		}, nil
	}

	exist, err = skill_center_dao.FolderDao.Exist(ctx, req.CateId, req.FolderId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminUpdateSkillFolderResponse{
			Code:   skill_center_api.AdminUpdateSkillFolderResponse_CODE_NO_FOLDER,
			ErrMsg: "技能目录不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.FolderDao.Update(sessCtx, req.CateId, req.FolderId, req.FolderName, req.Weight, nowTime)
		if err != nil {
			return nil, err
		}
		//更新技能点fullname
		err = apiImpl.adjustFullName(sessCtx, req.CateId, false, "")
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminUpdateSkillFolderResponse{
			Code: skill_center_api.AdminUpdateSkillFolderResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}

	return ret.(*skill_center_api.AdminUpdateSkillFolderResponse), nil
}

func (apiImpl *SkillCenterAdminApiImpl) RemoveSkillFolder(ctx context.Context, req *skill_center_api.AdminRemoveSkillFolderRequest) (*skill_center_api.AdminRemoveSkillFolderResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminRemoveSkillFolderResponse{
			Code:   skill_center_api.AdminRemoveSkillFolderResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminRemoveSkillFolderResponse{
			Code:   skill_center_api.AdminRemoveSkillFolderResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.RemoveFolder {
		return &skill_center_api.AdminRemoveSkillFolderResponse{
			Code:   skill_center_api.AdminRemoveSkillFolderResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminRemoveSkillFolderResponse{
			Code:   skill_center_api.AdminRemoveSkillFolderResponse_CODE_NO_CATE,
			ErrMsg: "技能分类不存在",
		}, nil
	}

	folderItem, err := skill_center_dao.FolderDao.Get(ctx, req.CateId, req.FolderId)
	if err != nil { //记录不存在
		return &skill_center_api.AdminRemoveSkillFolderResponse{
			Code: skill_center_api.AdminRemoveSkillFolderResponse_CODE_OK,
		}, nil
	}
	if folderItem.SubFolderCount > 0 || folderItem.SubPointCount > 0 {
		return &skill_center_api.AdminRemoveSkillFolderResponse{
			Code:   skill_center_api.AdminRemoveSkillFolderResponse_CODE_HAS_SUB_ITEM,
			ErrMsg: "包含目录或技能点",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.FolderDao.Remove(sessCtx, req.CateId, req.FolderId)
		if err != nil {
			return nil, err
		}
		//更新父目录计数
		if folderItem.ParentFolderId != "" {
			count, err := skill_center_dao.FolderDao.Count(sessCtx, req.CateId, true, folderItem.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = skill_center_dao.FolderDao.UpdateSubFolderCount(sessCtx, req.CateId, folderItem.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//更新分类计数
		count, err := skill_center_dao.FolderDao.Count(sessCtx, req.CateId, false, "")
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.CateDao.UpdateFolderCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminRemoveSkillFolderResponse{
			Code: skill_center_api.AdminRemoveSkillFolderResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminRemoveSkillFolderResponse), nil
}

func (apiImpl *SkillCenterAdminApiImpl) MoveSkillFolder(ctx context.Context, req *skill_center_api.AdminMoveSkillFolderRequest) (*skill_center_api.AdminMoveSkillFolderResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_center_api.AdminMoveSkillFolderResponse{
			Code:   skill_center_api.AdminMoveSkillFolderResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_center_api.AdminMoveSkillFolderResponse{
			Code:   skill_center_api.AdminMoveSkillFolderResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.MoveFolder {
		return &skill_center_api.AdminMoveSkillFolderResponse{
			Code:   skill_center_api.AdminMoveSkillFolderResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_center_api.AdminMoveSkillFolderResponse{
			Code:   skill_center_api.AdminMoveSkillFolderResponse_CODE_NO_CATE,
			ErrMsg: "技能分类不存在",
		}, nil
	}
	folderItem, err := skill_center_dao.FolderDao.Get(ctx, req.CateId, req.FolderId)
	if err != nil {
		return &skill_center_api.AdminMoveSkillFolderResponse{
			Code:   skill_center_api.AdminMoveSkillFolderResponse_CODE_NO_FOLDER,
			ErrMsg: "技能目录不存在",
		}, nil
	}
	if folderItem.ParentFolderId == req.ParentFolderId {
		return &skill_center_api.AdminMoveSkillFolderResponse{
			Code: skill_center_api.AdminMoveSkillFolderResponse_CODE_OK,
		}, nil
	}
	if req.ParentFolderId != "" {
		exist, err = skill_center_dao.FolderDao.Exist(ctx, req.CateId, req.ParentFolderId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &skill_center_api.AdminMoveSkillFolderResponse{
				Code:   skill_center_api.AdminMoveSkillFolderResponse_CODE_NO_PARENT_FOLDER,
				ErrMsg: "技能父目录不存在",
			}, nil
		}

		//检查目录回环(新父目录路径不能包含当前目录)
		folderItemList, err := skill_center_dao.FolderDao.List(ctx, req.CateId, false, "")
		if err != nil {
			return nil, err
		}
		parentFolderMap := map[string]string{}
		for _, tmpFolderItem := range folderItemList {
			parentFolderMap[tmpFolderItem.FolderId] = tmpFolderItem.ParentFolderId
		}
		tmpFolderId := req.ParentFolderId
		for i := 0; i < 99; i++ { //防止死循环
			if tmpFolderId == "" {
				break
			}
			tmpParentFolderId := parentFolderMap[tmpFolderId]
			if tmpParentFolderId == folderItem.FolderId {
				return &skill_center_api.AdminMoveSkillFolderResponse{
					Code:   skill_center_api.AdminMoveSkillFolderResponse_CODE_PATH_LOOP,
					ErrMsg: "不能移动到子目录",
				}, nil
			}
			tmpFolderId = tmpParentFolderId
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.FolderDao.UpdateParentFolder(sessCtx, req.CateId, req.FolderId, req.ParentFolderId)
		if err != nil {
			return nil, err
		}
		//更新原父目录计数
		if folderItem.ParentFolderId != "" {
			count, err := skill_center_dao.FolderDao.Count(sessCtx, req.CateId, true, folderItem.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = skill_center_dao.FolderDao.UpdateSubFolderCount(sessCtx, req.CateId, folderItem.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//更新新父目录计数
		if req.ParentFolderId != "" {
			count, err := skill_center_dao.FolderDao.Count(sessCtx, req.CateId, true, req.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = skill_center_dao.FolderDao.UpdateSubFolderCount(sessCtx, req.CateId, req.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//更新技能点fullname
		err = apiImpl.adjustFullName(sessCtx, req.CateId, false, "")
		if err != nil {
			return nil, err
		}
		return &skill_center_api.AdminMoveSkillFolderResponse{
			Code: skill_center_api.AdminMoveSkillFolderResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_center_api.AdminMoveSkillFolderResponse), nil
}
