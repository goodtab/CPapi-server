package api_common

import (
	"context"

	"jihulab.com/linksaas/server/api-server/dao/appraise_dao"
	"jihulab.com/linksaas/server/api-server/dao/bulletin_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
	"jihulab.com/linksaas/server/api-server/dao/short_note_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
)

func AddMember(ctx context.Context, nowTime int64, projectItem *project_dao.ProjectInfoDbItem, memberUserId, adminRoleId string) error {
	_, err := user_dao.UserInfoDao.Get(ctx, memberUserId)
	if err != nil {
		return err
	}
	exist, err := project_dao.MemberInfoDao.Exist(ctx, projectItem.ProjectId, memberUserId, false, false)
	if err != nil {
		return err
	}
	if exist {
		memberInfo, err := project_dao.MemberInfoDao.Get(ctx, projectItem.ProjectId, memberUserId, false, false)
		if err != nil {
			return err
		}
		if memberInfo.Leaved {
			project_dao.MemberInfoDao.UpdateLeaveFlag(ctx, projectItem.ProjectId, memberUserId, false, projectItem.DefaultRoleId)
		}
	} else {
		roleId := projectItem.DefaultRoleId
		if projectItem.OwnerUserId == memberUserId && adminRoleId != "" {
			roleId = adminRoleId
		}

		err = project_dao.MemberInfoDao.Insert(ctx, &project_dao.MemberInfoDbItem{
			ProjectId:      projectItem.ProjectId,
			MemberUserId:   memberUserId,
			RoleId:         roleId,
			CreateTime:     nowTime,
			UpdateTime:     nowTime,
			Leaved:         false,
			ExtraStateInfo: project_dao.ExtraStateInfoDbItem{},
		})
		if err != nil {
			return err
		}
	}

	//处理成员状态
	exist, err = project_dao.MemberStateDao.Exit(ctx, projectItem.ProjectId, memberUserId)
	if err != nil {
		return err
	}
	if !exist {
		err = project_dao.MemberStateDao.Insert(ctx, &project_dao.MemberStateDbItem{
			ProjectId:    projectItem.ProjectId,
			MemberUserId: memberUserId,
			TaskIssueState: project_dao.IssueStateDbItem{
				Dirty: false,
			},
			BugIssueState: project_dao.IssueStateDbItem{
				Dirty: false,
			},
		})
		if err != nil {
			return err
		}
	}
	//增加互评项目维度记录
	exist, err = appraise_dao.AppraiseScoreDao.Exist(ctx, projectItem.ProjectId, "", memberUserId)
	if err != nil {
		return err
	}
	if !exist {
		err = appraise_dao.AppraiseScoreDao.Insert(ctx, &appraise_dao.AppraiseScoreDbItem{
			ProjectId:  projectItem.ProjectId,
			AppraiseId: "",
			UserId:     memberUserId,
			MinScore:   99,
			MaxScore:   0,
			TotalScore: 0,
			VoteCount:  0,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

type CommonMemberInfo struct {
	MemberUserId string
	DisplayName  string
	LogoUri      string
	Leaved       bool
}

func ListMemberInfo(ctx context.Context, projectId string, filterLeave, leaveFlag bool) ([]CommonMemberInfo, error) {
	memberItemList, err := project_dao.MemberInfoDao.ListMember(ctx, projectId, filterLeave, leaveFlag)
	if err != nil {
		return nil, err
	}
	userIdList := []string{}
	for _, memberItem := range memberItemList {
		userIdList = append(userIdList, memberItem.MemberUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	retList := []CommonMemberInfo{}
	for _, memberItem := range memberItemList {
		userItem, ok := userItemMap[memberItem.MemberUserId]
		if !ok {
			continue
		}
		retList = append(retList, CommonMemberInfo{
			MemberUserId: memberItem.MemberUserId,
			DisplayName:  userItem.BasicInfo.DisplayName,
			LogoUri:      userItem.BasicInfo.LogoUri,
			Leaved:       memberItem.Leaved,
		})
	}
	return retList, nil
}

func RemoveMember(ctx context.Context, projectId, memberUserId, defaultRoleId string) error {
	//标记为离开状态
	err := project_dao.MemberInfoDao.UpdateLeaveFlag(ctx, projectId, memberUserId, true, defaultRoleId)
	if err != nil {
		return err
	}
	//删除相关的桌面便签
	err = short_note_dao.ShortNoteDao.RemoveByProject(ctx, memberUserId, projectId)
	if err != nil {
		return err
	}
	//删除公告相关数据
	err = bulletin_dao.UnReadInfoDao.RemoveByMember(ctx, projectId, memberUserId)
	if err != nil {
		return err
	}
	//取消所有工单关注
	err = issue_dao.IssueWatchDao.RemoveByUser(ctx, projectId, memberUserId)
	if err != nil {
		return err
	}
	//取消所有入口关注
	err = project_entry_dao.WatchInfoDao.RemoveByUser(ctx, memberUserId, projectId)
	if err != nil {
		return err
	}
	return nil
}

func ListMemberInfoById(ctx context.Context, projectId string, memberUserIdList []string) ([]CommonMemberInfo, error) {
	if len(memberUserIdList) == 0 {
		return []CommonMemberInfo{}, nil
	}
	memberItemList, err := project_dao.MemberInfoDao.ListMemberById(ctx, projectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, memberUserIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	retList := []CommonMemberInfo{}
	for _, memberItem := range memberItemList {
		userItem, ok := userItemMap[memberItem.MemberUserId]
		if !ok {
			continue
		}

		retList = append(retList, CommonMemberInfo{
			MemberUserId: memberItem.MemberUserId,
			DisplayName:  userItem.BasicInfo.DisplayName,
			LogoUri:      userItem.BasicInfo.LogoUri,
			Leaved:       memberItem.Leaved,
		})
	}
	return retList, nil
}

func ListMemberInfoByUserId(ctx context.Context, userIdList []string) ([]CommonMemberInfo, error) {
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	retList := []CommonMemberInfo{}
	for _, userItem := range userItemList {
		retList = append(retList, CommonMemberInfo{
			MemberUserId: userItem.UserId,
			DisplayName:  userItem.BasicInfo.DisplayName,
			LogoUri:      userItem.BasicInfo.LogoUri,
		})
	}
	return retList, nil
}
