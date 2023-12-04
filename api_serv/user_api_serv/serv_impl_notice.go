package user_api_serv

import (
	"context"
	"strings"

	"google.golang.org/protobuf/proto"
	"jihulab.com/linksaas/proto-gen-go/notices/notices_project"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
)

func watchUser() {
	msgChan := dao.CacheDao.GetMsgChan()
	for msg := range msgChan {
		if strings.HasPrefix(msg.Payload, dao.CACHE_PREFIX_USER) {
			userId := msg.Payload[len(dao.CACHE_PREFIX_USER):]
			sendOfflineNotice(userId)
		}
	}
}

func sendOfflineNotice(userId string) {
	notice := notices_project.UserOfflineNotice{
		UserId: userId,
	}
	sendNotice(userId, &notice)
}

func sendOnlineNotice(userId string) {
	notice := notices_project.UserOnlineNotice{
		UserId: userId,
	}
	sendNotice(userId, &notice)
}

func sendNotice(userId string, notice proto.Message) {
	projectIdList, err := project_dao.MemberInfoDao.ListProjectByMember(context.Background(), userId)
	if err != nil {
		return
	}
	memberItemList, err := project_dao.MemberInfoDao.ListMemberByProject(context.Background(), projectIdList)
	if err != nil {
		return
	}
	tmpMap := map[string]bool{}
	for _, memberItem := range memberItemList {
		tmpMap[memberItem.MemberUserId] = true
	}
	for memberUserId := range tmpMap {
		api_common.SendNoticeToUser(context.Background(), memberUserId, notice)
	}
}
