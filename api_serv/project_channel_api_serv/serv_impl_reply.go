package project_channel_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectChannelApiImpl) AddReplyMsg(ctx context.Context, req *project_channel_api.AddReplyMsgRequest) (*project_channel_api.AddReplyMsgResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.AddReplyMsgResponse{
			Code:   project_channel_api.AddReplyMsgResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, err := project_dao.ProjectInfoDao.Get(ctx, req.ProjectId)
	if err != nil {
		return &project_channel_api.AddReplyMsgResponse{
			Code:   project_channel_api.AddReplyMsgResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	}
	exist, err := channel_dao.ChannelInfoDao.Exist(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.AddReplyMsgResponse{
			Code:   project_channel_api.AddReplyMsgResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	//检测是否在频道中
	exist, err = channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.AddReplyMsgResponse{
			Code:   project_channel_api.AddReplyMsgResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查消息时间
	msgItem, err := channel_dao.MsgDao.GetMsg(ctx, req.ProjectId, req.ChannelId, req.MsgId)
	if err != nil {
		return &project_channel_api.AddReplyMsgResponse{
			Code:   project_channel_api.AddReplyMsgResponse_CODE_NO_MSG,
			ErrMsg: "消息不存在",
		}, nil
	}
	nowTime := time.Now().UnixNano() / 1e6
	if projectItem.Setting.AllowReplyInDays > 0 {
		if (nowTime - msgItem.SendTime) > int64(projectItem.Setting.AllowReplyInDays)*24*3600*1000 {
			return &project_channel_api.AddReplyMsgResponse{
				Code:   project_channel_api.AddReplyMsgResponse_CODE_NO_PERMISSION,
				ErrMsg: "不能评价过早的消息",
			}, nil
		}
	}

	replyMsgId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = channel_dao.ReplyMsgDao.Insert(sessCtx, &channel_dao.ReplyMsgDbItem{
			ReplyMsgId:   replyMsgId,
			MsgId:        req.MsgId,
			Content:      req.Content,
			TimeStamp:    nowTime,
			SenderUserId: sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		count, err := channel_dao.ReplyMsgDao.Count(sessCtx, req.MsgId)
		if err != nil {
			return nil, err
		}
		err = channel_dao.MsgDao.UpdateReplyCount(sessCtx, req.ProjectId, req.ChannelId, req.MsgId, count)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.AddReplyMsgResponse{
			Code:       project_channel_api.AddReplyMsgResponse_CODE_OK,
			ReplyMsgId: replyMsgId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, req.ChannelId, &notices_project.UpdateMsgNotice{
		ProjectId: req.ProjectId,
		ChannelId: req.ChannelId,
		MsgId:     req.MsgId,
	})
	return ret.(*project_channel_api.AddReplyMsgResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) RemoveReplyMsg(ctx context.Context, req *project_channel_api.RemoveReplyMsgRequest) (*project_channel_api.RemoveReplyMsgResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.RemoveReplyMsgResponse{
			Code:   project_channel_api.RemoveReplyMsgResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检测权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_channel_api.RemoveReplyMsgResponse{
			Code:   project_channel_api.RemoveReplyMsgResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_channel_api.RemoveReplyMsgResponse{
			Code:   project_channel_api.RemoveReplyMsgResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_channel_api.RemoveReplyMsgResponse{
			Code:   project_channel_api.RemoveReplyMsgResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	exist, err := channel_dao.ChannelInfoDao.Exist(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.RemoveReplyMsgResponse{
			Code:   project_channel_api.RemoveReplyMsgResponse_CODE_NO_CHANNEL,
			ErrMsg: "频道不存在",
		}, nil
	}
	//检测是否在频道中
	exist, err = channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.RemoveReplyMsgResponse{
			Code:   project_channel_api.RemoveReplyMsgResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查消息是否存在
	exist, err = channel_dao.MsgDao.Exist(ctx, req.ProjectId, req.ChannelId, req.MsgId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.RemoveReplyMsgResponse{
			Code:   project_channel_api.RemoveReplyMsgResponse_CODE_NO_MSG,
			ErrMsg: "消息不存在",
		}, nil
	}
	replyMsgItem, err := channel_dao.ReplyMsgDao.Get(ctx, req.ReplyMsgId, req.MsgId)
	if err != nil {
		return &project_channel_api.RemoveReplyMsgResponse{
			Code:   project_channel_api.RemoveReplyMsgResponse_CODE_NO_REPLY_MSG,
			ErrMsg: "回复消息不存在",
		}, nil
	}
	//只有管理员和用户自己可以删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || replyMsgItem.SenderUserId == sessionItem.UserId) {
		return &project_channel_api.RemoveReplyMsgResponse{
			Code:   project_channel_api.RemoveReplyMsgResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = channel_dao.ReplyMsgDao.Remove(sessCtx, req.ReplyMsgId, req.MsgId)
		if err != nil {
			return nil, err
		}
		count, err := channel_dao.ReplyMsgDao.Count(sessCtx, req.MsgId)
		if err != nil {
			return nil, err
		}
		err = channel_dao.MsgDao.UpdateReplyCount(sessCtx, req.ProjectId, req.ChannelId, req.MsgId, count)
		if err != nil {
			return nil, err
		}
		return &project_channel_api.RemoveReplyMsgResponse{
			Code: project_channel_api.RemoveReplyMsgResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	api_common.SendNoticeToChannelScope(ctx, req.ProjectId, req.ChannelId, &notices_project.UpdateMsgNotice{
		ProjectId: req.ProjectId,
		ChannelId: req.ChannelId,
		MsgId:     req.MsgId,
	})
	return ret.(*project_channel_api.RemoveReplyMsgResponse), nil
}

func (apiImpl *ProjectChannelApiImpl) ListReplyMsg(ctx context.Context, req *project_channel_api.ListReplyMsgRequest) (*project_channel_api.ListReplyMsgResponse, error) {
	emptyList := []*project_channel_api.ReplyMsg{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_channel_api.ListReplyMsgResponse{
			Code:         project_channel_api.ListReplyMsgResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			ReplyMsgList: emptyList,
		}, nil
	}
	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.ListReplyMsgResponse{
			Code:         project_channel_api.ListReplyMsgResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			ReplyMsgList: emptyList,
		}, nil
	}
	exist, err = channel_dao.ChannelInfoDao.Exist(ctx, req.ProjectId, req.ChannelId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.ListReplyMsgResponse{
			Code:         project_channel_api.ListReplyMsgResponse_CODE_NO_CHANNEL,
			ErrMsg:       "频道不存在",
			ReplyMsgList: emptyList,
		}, nil
	}
	//检测是否在频道中
	exist, err = channel_dao.ChannelMemberInfoDao.Exist(ctx, req.ProjectId, req.ChannelId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.ListReplyMsgResponse{
			Code:         project_channel_api.ListReplyMsgResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			ReplyMsgList: emptyList,
		}, nil
	}
	//检查消息是否存在
	exist, err = channel_dao.MsgDao.Exist(ctx, req.ProjectId, req.ChannelId, req.MsgId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_channel_api.ListReplyMsgResponse{
			Code:         project_channel_api.ListReplyMsgResponse_CODE_NO_MSG,
			ErrMsg:       "消息不存在",
			ReplyMsgList: emptyList,
		}, nil
	}

	count, err := channel_dao.ReplyMsgDao.Count(ctx, req.MsgId)
	if err != nil {
		return nil, err
	}
	replyMsgItemList, err := channel_dao.ReplyMsgDao.List(ctx, req.MsgId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	//补充成员信息
	userIdList := []string{}
	for _, replreplyMsgItem := range replyMsgItemList {
		userIdList = append(userIdList, replreplyMsgItem.SenderUserId)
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
	infoList := []*project_channel_api.ReplyMsg{}
	for _, replyMsgItem := range replyMsgItemList {
		info := replyMsgItem.ToReplyMsg()
		userItem, ok := userItemMap[replyMsgItem.SenderUserId]
		if ok {
			info.SenderLogoUri = userItem.BasicInfo.LogoUri
			info.SenderDisplayName = userItem.BasicInfo.DisplayName
		}
		infoList = append(infoList, info)
	}
	return &project_channel_api.ListReplyMsgResponse{
		Code:         project_channel_api.ListReplyMsgResponse_CODE_OK,
		TotalCount:   count,
		ReplyMsgList: infoList,
	}, nil
}
