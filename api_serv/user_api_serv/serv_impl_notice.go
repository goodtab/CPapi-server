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
	tmpMap := map[string]bool{}
	for _, projectId := range projectIdList {
		memberItemList, err := project_dao.MemberInfoDao.ListMember(context.Background(), projectId, true, false)
		if err != nil {
			continue
		}
		for _, mmemberItem := range memberItemList {
			tmpMap[mmemberItem.MemberUserId] = true
		}
	}
	for memberUserId, _ := range tmpMap {
		api_common.SendNoticeToUser(context.Background(), memberUserId, notice)
	}
}
