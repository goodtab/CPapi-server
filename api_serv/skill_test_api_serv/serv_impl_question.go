//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package skill_test_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_test_api"
)

func (apiImpl *SkillTestApiImpl) ListQuestion(ctx context.Context, req *skill_test_api.ListQuestionRequest) (*skill_test_api.ListQuestionResponse, error) {
	emptyList := []*skill_test_api.SkillQuestion{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_test_api.ListQuestionResponse{
			Code:         skill_test_api.ListQuestionResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			QuestionList: emptyList,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return &skill_test_api.ListQuestionResponse{
			Code:         skill_test_api.ListQuestionResponse_CODE_NO_CATE,
			ErrMsg:       "技能类别不存在",
			QuestionList: emptyList,
		}, nil
	}

	questionItemList, err := skill_center_dao.QuestionDao.List(ctx, req.CateId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	questionList := []*skill_test_api.SkillQuestion{}
	for _, questionItem := range questionItemList {
		question := questionItem.ToSkillQuestion()
		question.CateName = cateItem.CateName
		questionList = append(questionList, question)
	}

	return &skill_test_api.ListQuestionResponse{
		Code:         skill_test_api.ListQuestionResponse_CODE_OK,
		TotalCount:   cateItem.QuestionCount,
		QuestionList: questionList,
	}, nil
}

func (apiImpl *SkillTestApiImpl) GetQuestion(ctx context.Context, req *skill_test_api.GetQuestionRequest) (*skill_test_api.GetQuestionResponse, error) {
	emptyInfo := &skill_test_api.SkillQuestion{}

	_, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	_, ok2 := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	if !ok && !ok2 {
		return &skill_test_api.GetQuestionResponse{
			Code:     skill_test_api.GetQuestionResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			Question: emptyInfo,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return &skill_test_api.GetQuestionResponse{
			Code:     skill_test_api.GetQuestionResponse_CODE_NO_CATE,
			ErrMsg:   "技能类别不存在",
			Question: emptyInfo,
		}, nil
	}

	questionItem, err := skill_center_dao.QuestionDao.Get(ctx, req.CateId, req.QuestionId)
	if err != nil {
		return &skill_test_api.GetQuestionResponse{
			Code:     skill_test_api.GetQuestionResponse_CODE_NO_QUESTION,
			ErrMsg:   "技能问题不存在",
			Question: emptyInfo,
		}, nil
	}

	question := questionItem.ToSkillQuestion()
	question.CateName = cateItem.CateName

	return &skill_test_api.GetQuestionResponse{
		Code:     skill_test_api.GetQuestionResponse_CODE_OK,
		Question: question,
	}, nil
}
