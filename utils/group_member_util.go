package utils

import (
	"context"
	"errors"

	"jihulab.com/linksaas/server/api-server/dao/group_dao"
)

var ErrNoGroup = errors.New("no group")
var ErrNoGroupMember = errors.New("no group member")

func GetGroupMember(ctx context.Context, groupId, memberUserId string) (*group_dao.GroupInfoDbItem, *group_dao.GroupMemberInfoDbItem, error) {
	groupItem, err := group_dao.GroupInfoDao.Get(ctx, groupId)
	if err != nil {
		return nil, nil, ErrNoGroup
	}
	memberItem, err := group_dao.MemberDao.Get(ctx, groupId, memberUserId)
	if err != nil {
		return nil, nil, ErrNoGroupMember
	}
	return groupItem, memberItem, nil
}
