//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package admin_skill_test_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/admin_api_serv/admin_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_test_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *SkillTestAdminApiImpl) AddQuestion(ctx context.Context, req *skill_test_api.AdminAddQuestionRequest) (*skill_test_api.AdminAddQuestionResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_test_api.AdminAddQuestionResponse{
			Code:   skill_test_api.AdminAddQuestionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_test_api.AdminAddQuestionResponse{
			Code:   skill_test_api.AdminAddQuestionResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.AddQuestion {
		return &skill_test_api.AdminAddQuestionResponse{
			Code:   skill_test_api.AdminAddQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.CateDao.Exist(ctx, req.CateId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_test_api.AdminAddQuestionResponse{
			Code:   skill_test_api.AdminAddQuestionResponse_CODE_NO_CATE,
			ErrMsg: "技能类别不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	questionId := uuid.NewString()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.QuestionDao.Insert(sessCtx, &skill_center_dao.SkillQuestionDbItem{
			QuestionId: questionId,
			Content:    req.Content,
			Weight:     req.Weight,
			CateId:     req.CateId,
			CreateTime: nowTime,
			UpdateTime: nowTime,
		})
		if err != nil {
			return nil, err
		}
		//更新分类计数器
		count, err := skill_center_dao.QuestionDao.Count(sessCtx, req.CateId)
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.CateDao.UpdateQuestionCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		return &skill_test_api.AdminAddQuestionResponse{
			Code:       skill_test_api.AdminAddQuestionResponse_CODE_OK,
			QuestionId: questionId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_test_api.AdminAddQuestionResponse), nil
}

func (apiImpl *SkillTestAdminApiImpl) UpdateQuestion(ctx context.Context, req *skill_test_api.AdminUpdateQuestionRequest) (*skill_test_api.AdminUpdateQuestionResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_test_api.AdminUpdateQuestionResponse{
			Code:   skill_test_api.AdminUpdateQuestionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_test_api.AdminUpdateQuestionResponse{
			Code:   skill_test_api.AdminUpdateQuestionResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.UpdateQuestion {
		return &skill_test_api.AdminUpdateQuestionResponse{
			Code:   skill_test_api.AdminUpdateQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.QuestionDao.Exist(ctx, req.CateId, req.QuestionId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_test_api.AdminUpdateQuestionResponse{
			Code:   skill_test_api.AdminUpdateQuestionResponse_CODE_NO_QUESTION,
			ErrMsg: "相关问题不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.QuestionDao.Update(sessCtx, req.CateId, req.QuestionId, req.Content, req.Weight, nowTime)
		if err != nil {
			return nil, err
		}
		return &skill_test_api.AdminUpdateQuestionResponse{
			Code: skill_test_api.AdminUpdateQuestionResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_test_api.AdminUpdateQuestionResponse), nil
}

func (apiImpl *SkillTestAdminApiImpl) RemoveQuestion(ctx context.Context, req *skill_test_api.AdminRemoveQuestionRequest) (*skill_test_api.AdminRemoveQuestionResponse, error) {
	sess, ok := dao.CacheDao.GetAdminSession(ctx, req.AdminSessionId)
	if !ok {
		return &skill_test_api.AdminRemoveQuestionResponse{
			Code:   skill_test_api.AdminRemoveQuestionResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if !sess.AuthOk {
		return &skill_test_api.AdminRemoveQuestionResponse{
			Code:   skill_test_api.AdminRemoveQuestionResponse_CODE_NOT_AUTH,
			ErrMsg: "未授权会话",
		}, nil
	}
	adminUserCfg, err := admin_common.GetAdminUserConfig(ctx, apiImpl.adminCfg, sess.UserName)
	if err != nil {
		return nil, err
	}
	if !adminUserCfg.PermInfo.SkillCenterPerm.RemoveQuestion {
		return &skill_test_api.AdminRemoveQuestionResponse{
			Code:   skill_test_api.AdminRemoveQuestionResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := skill_center_dao.QuestionDao.Exist(ctx, req.CateId, req.QuestionId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_test_api.AdminRemoveQuestionResponse{
			Code: skill_test_api.AdminRemoveQuestionResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = skill_center_dao.QuestionDao.Remove(sessCtx, req.CateId, req.QuestionId)
		if err != nil {
			return nil, err
		}
		//更新分类计数器
		count, err := skill_center_dao.QuestionDao.Count(sessCtx, req.CateId)
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.CateDao.UpdateQuestionCount(sessCtx, req.CateId, count)
		if err != nil {
			return nil, err
		}
		return &skill_test_api.AdminRemoveQuestionResponse{
			Code: skill_test_api.AdminRemoveQuestionResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_test_api.AdminRemoveQuestionResponse), nil
}
