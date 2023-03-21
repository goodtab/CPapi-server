package project_idea_api_serv

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_idea"
	"jihulab.com/linksaas/proto-gen-go/project_idea_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/idea_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectIdeaApiImpl) CreateTag(ctx context.Context, req *project_idea_api.CreateTagRequest) (*project_idea_api.CreateTagResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.CreateTagResponse{
			Code:   project_idea_api.CreateTagResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.CreateTagResponse{
			Code:   project_idea_api.CreateTagResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.CreateTagResponse{
			Code:   project_idea_api.CreateTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.CreateTagResponse{
			Code:   project_idea_api.CreateTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	tagId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaTagDao.Insert(sessCtx, &idea_dao.IdeaTagDbItem{
			TagId:     tagId,
			ProjectId: req.ProjectId,
			BasicInfo: idea_dao.BasicIdeaTagDbItem{
				TagName:  req.BasicInfo.TagName,
				TagColor: req.BasicInfo.TagColor,
			},
			CreateUserId: sessionItem.UserId,
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_idea_api.CreateTagResponse{
			Code:  project_idea_api.CreateTagResponse_CODE_OK,
			TagId: tagId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateTagEvent(sessionItem, req, projectItem, tagId, nowTime)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_idea.CreateTagNotice{
		ProjectId: req.ProjectId,
		TagId:     tagId,
	})
	return ret.(*project_idea_api.CreateTagResponse), nil
}

func (apiImpl *ProjectIdeaApiImpl) UpdateTag(ctx context.Context, req *project_idea_api.UpdateTagRequest) (*project_idea_api.UpdateTagResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.UpdateTagResponse{
			Code:   project_idea_api.UpdateTagResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.UpdateTagResponse{
			Code:   project_idea_api.UpdateTagResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.UpdateTagResponse{
			Code:   project_idea_api.UpdateTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.UpdateTagResponse{
			Code:   project_idea_api.UpdateTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	tagItem, err := idea_dao.IdeaTagDao.Get(ctx, req.ProjectId, req.TagId)
	if err != nil {
		return &project_idea_api.UpdateTagResponse{
			Code:   project_idea_api.UpdateTagResponse_CODE_NO_TAG,
			ErrMsg: "标签不存在",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || tagItem.CreateUserId == sessionItem.UserId) {
		return &project_idea_api.UpdateTagResponse{
			Code:   project_idea_api.UpdateTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = idea_dao.IdeaTagDao.UpdateBasicInfo(sessCtx, req.ProjectId, req.TagId, &idea_dao.BasicIdeaTagDbItem{
			TagName:  req.BasicInfo.TagName,
			TagColor: req.BasicInfo.TagColor,
		}, nowTime)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.UpdateTagResponse{
			Code: project_idea_api.UpdateTagResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateTagEvent(sessionItem, req, projectItem, tagItem, nowTime)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_idea.UpdateTagNotice{
		ProjectId: req.ProjectId,
		TagId:     req.TagId,
	})
	return ret.(*project_idea_api.UpdateTagResponse), nil
}

func (apiImpl *ProjectIdeaApiImpl) RemoveTag(ctx context.Context, req *project_idea_api.RemoveTagRequest) (*project_idea_api.RemoveTagResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.RemoveTagResponse{
			Code:   project_idea_api.RemoveTagResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.RemoveTagResponse{
			Code:   project_idea_api.RemoveTagResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.RemoveTagResponse{
			Code:   project_idea_api.RemoveTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_idea_api.RemoveTagResponse{
			Code:   project_idea_api.RemoveTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	tagItem, err := idea_dao.IdeaTagDao.Get(ctx, req.ProjectId, req.TagId)
	if err != nil {
		return &project_idea_api.RemoveTagResponse{
			Code:   project_idea_api.RemoveTagResponse_CODE_NO_TAG,
			ErrMsg: "标签不存在",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || tagItem.CreateUserId == sessionItem.UserId) {
		return &project_idea_api.RemoveTagResponse{
			Code:   project_idea_api.RemoveTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(context.Background(), func(sessCtx mongo.SessionContext) (interface{}, error) {
		//处理idea里面的tag
		ideaItemList, err := idea_dao.IdeaDao.List(sessCtx, req.ProjectId, &project_idea_api.ListIdeaParam{}, project_idea_api.IDEA_SORT_TYPE_IDEA_SORT_UPDATE_TIME, 0, math.MaxInt64)
		if err != nil {
			return nil, err
		}
		for _, ideaItem := range ideaItemList {
			newTagIdList := []string{}
			for _, tagId := range ideaItem.BasicInfo.TagIdList {
				if tagId != req.TagId {
					newTagIdList = append(newTagIdList, tagId)
				}
			}
			err = idea_dao.IdeaDao.UpdateTagIdList(sessCtx, req.ProjectId, ideaItem.IdeaId, newTagIdList, sessionItem.UserId, nowTime)
			if err != nil {
				return nil, err
			}
		}
		//删除tag
		err = idea_dao.IdeaTagDao.Remove(sessCtx, req.ProjectId, req.TagId)
		if err != nil {
			return nil, err
		}
		return &project_idea_api.RemoveTagResponse{
			Code: project_idea_api.RemoveTagResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveTagEvent(sessionItem, projectItem, tagItem, nowTime)
	api_common.SendNoticeToProjectScope(ctx, req.ProjectId, &notices_idea.RemoveTagNotice{
		ProjectId: req.ProjectId,
		TagId:     req.TagId,
	})
	return ret.(*project_idea_api.RemoveTagResponse), nil
}

func (apiImpl *ProjectIdeaApiImpl) GetTag(ctx context.Context, req *project_idea_api.GetTagRequest) (*project_idea_api.GetTagResponse, error) {
	emptyTag := &project_idea_api.IdeaTag{
		BasicInfo: &project_idea_api.BasicIdeaTag{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.GetTagResponse{
			Code:   project_idea_api.GetTagResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Tag:    emptyTag,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.GetTagResponse{
			Code:   project_idea_api.GetTagResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Tag:    emptyTag,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.GetTagResponse{
			Code:   project_idea_api.GetTagResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Tag:    emptyTag,
		}, nil
	} else if err != nil {
		return nil, err
	}

	tagItem, err := idea_dao.IdeaTagDao.Get(ctx, req.ProjectId, req.TagId)
	if err != nil {
		return &project_idea_api.GetTagResponse{
			Code:   project_idea_api.GetTagResponse_CODE_NO_TAG,
			ErrMsg: "标签不存在",
			Tag:    emptyTag,
		}, nil
	}
	//补充成员信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{tagItem.CreateUserId})
	if err != nil {
		return nil, err
	}
	tagInfo := tagItem.ToIdeaTag()
	if len(userItemList) == 1 {
		tagInfo.CreateDisplayName = userItemList[0].BasicInfo.DisplayName
		tagInfo.CreateLogoUri = userItemList[0].BasicInfo.LogoUri
	}
	return &project_idea_api.GetTagResponse{
		Code: project_idea_api.GetTagResponse_CODE_OK,
		Tag:  tagInfo,
	}, nil
}

func (apiImpl *ProjectIdeaApiImpl) ListTag(ctx context.Context, req *project_idea_api.ListTagRequest) (*project_idea_api.ListTagResponse, error) {
	emptyList := []*project_idea_api.IdeaTag{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_idea_api.ListTagResponse{
			Code:    project_idea_api.ListTagResponse_CODE_WRONG_SESSION,
			ErrMsg:  "会话不存在",
			TagList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_idea_api.ListTagResponse{
			Code:    project_idea_api.ListTagResponse_CODE_NO_PROJECT,
			ErrMsg:  "项目不存在",
			TagList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_idea_api.ListTagResponse{
			Code:    project_idea_api.ListTagResponse_CODE_NO_PERMISSION,
			ErrMsg:  "没有权限",
			TagList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	tagItemList, err := idea_dao.IdeaTagDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, tagItem := range tagItemList {
		memberUserIdList = append(memberUserIdList, tagItem.CreateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, memberUserIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//生成结果
	tagInfoList := []*project_idea_api.IdeaTag{}
	for _, tagItem := range tagItemList {
		tagInfo := tagItem.ToIdeaTag()
		userItem, ok := userItemMap[tagItem.CreateUserId]
		if ok {
			tagInfo.CreateDisplayName = userItem.BasicInfo.DisplayName
			tagInfo.CreateLogoUri = userItem.BasicInfo.LogoUri
		}
		tagInfoList = append(tagInfoList, tagInfo)
	}
	return &project_idea_api.ListTagResponse{
		Code:    project_idea_api.ListTagResponse_CODE_OK,
		TagList: tagInfoList,
	}, nil
}
