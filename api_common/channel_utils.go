package api_common

import (
	"context"
	"time"

	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

func AddChannel(ctx context.Context, systemChan, readOnly bool, nowTime int64,
	userId, channelId, projectId string,
	basicInfo *project_channel_api.BasicChannelInfo, extraUserIdList []string) error {
	memberUserIdList := []string{userId}
	if !basicInfo.PubChannel {
		memberUserIdList = append(memberUserIdList, extraUserIdList...)
	}

	err := channel_dao.ChannelInfoDao.Insert(ctx, &channel_dao.ChannelInfoDbItem{
		ChannelId: channelId,
		ProjectId: projectId,
		BasicInfo: channel_dao.BasicChannelInfoDbItem{
			ChannelName: basicInfo.ChannelName,
			PubChannel:  basicInfo.PubChannel,
		},

		CreateTime:    nowTime,
		UpdateTime:    nowTime,
		Closed:        false,
		OwnerUserId:   userId,
		SystemChannel: systemChan,
		ReadOnly:      readOnly,
	})
	if err != nil {
		return err
	}
	//增加频道状态
	err = channel_dao.ChannelStateDao.Insert(ctx, &channel_dao.ChannelStateDbItem{
		ChannelId: channelId,
		LastMsgId: "",
	})
	if err != nil {
		return err
	}
	if basicInfo.PubChannel {
		//增加全体成员
		memberItemList, err := project_dao.MemberInfoDao.ListMember(ctx, projectId, true, false)
		if err != nil {
			return err
		}
		for _, memberItem := range memberItemList {
			err = channel_dao.ChannelMemberInfoDao.Insert(ctx, &channel_dao.ChannelMemberInfoDbItem{
				ChannelId:      channelId,
				MemberUserId:   memberItem.MemberUserId,
				ProjectId:      projectId,
				JoinTime:       nowTime,
				UnReadMsgCount: 0,
			})
			if err != nil {
				return err
			}
		}
	} else {
		//增加频道成员
		for _, memberUserId := range memberUserIdList {
			exist, err := channel_dao.ChannelMemberInfoDao.Exist(ctx, projectId, channelId, memberUserId)
			if err != nil {
				return err
			}
			if exist {
				continue
			}
			exist, err = project_dao.MemberInfoDao.Exist(ctx, projectId, memberUserId, true, false)
			if err != nil {
				return err
			}
			if exist {
				err = channel_dao.ChannelMemberInfoDao.Insert(ctx, &channel_dao.ChannelMemberInfoDbItem{
					ChannelId:      channelId,
					MemberUserId:   memberUserId,
					ProjectId:      projectId,
					JoinTime:       nowTime,
					UnReadMsgCount: 0,
				})
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func AddReminderMsg(ctx context.Context, msgId, sendUserId string,
	memberInfoList []*project_dao.MemberInfoDbItem, remindInfo channel_dao.MsgReminderInfoDbItem,
	linkType project_channel_api.MSG_LINK_TYPE, linkDestId string, skipChangeState bool) error {
	nowTime := time.Now().UnixNano() / 1e6
	for _, memberInfo := range memberInfoList {
		err := channel_dao.MsgDao.Insert(ctx, &channel_dao.MsgDbItem{
			MsgId:     msgId,
			ChannelId: memberInfo.ReminderChannelId,
			ProjectId: memberInfo.ProjectId,
			BasicMsg: channel_dao.BasicMsgDbItem{
				RefMsgId:   "",
				RemindInfo: remindInfo,
				LinkType:   int32(linkType),
				LinkDestId: linkDestId,
			},
			SenderUserId:  sendUserId,
			SenderType:    int32(project_channel_api.SENDER_TYPE_SENDER_TYPE_MEMBER),
			SendTime:      nowTime,
			HasUpdateTime: false,
			UpdateTime:    0,
		})
		if err != nil {
			return err
		}
		if !skipChangeState {
			//增加未读数量
			err = channel_dao.ChannelMemberInfoDao.IncUnReadMsgCount(ctx, memberInfo.ProjectId, memberInfo.ReminderChannelId)
			if err != nil {
				return err
			}
			//设置最新信息ID
			err = channel_dao.ChannelStateDao.UpdateLastMsgId(ctx, memberInfo.ReminderChannelId, msgId)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func RemoveReminderMsg(ctx context.Context, msgId string, memberInfoList []*project_dao.MemberInfoDbItem) error {
	for _, memberInfo := range memberInfoList {
		removed, err := channel_dao.MsgDao.Remove(ctx, memberInfo.ProjectId, memberInfo.ReminderChannelId, msgId)
		if err != nil {
			return err
		}
		if removed {
			//减少未读数量
			err = channel_dao.ChannelMemberInfoDao.DecUnReadMsgCount(ctx, memberInfo.ProjectId, memberInfo.ReminderChannelId)
			if err != nil {
				return err
			}
			//获取最新msgId
			lastMsgId, err := channel_dao.MsgDao.GetLastMsgId(ctx, memberInfo.ProjectId, memberInfo.ReminderChannelId)
			if err != nil {
				return err
			}
			err = channel_dao.ChannelStateDao.UpdateLastMsgId(ctx, memberInfo.ReminderChannelId, lastMsgId)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
