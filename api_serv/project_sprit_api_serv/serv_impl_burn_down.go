package project_sprit_api_serv

import (
	"context"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_entry_api"
	"jihulab.com/linksaas/proto-gen-go/project_sprit_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_entry_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectSpritApiImpl) UpdateBurnDown(ctx context.Context, req *project_sprit_api.UpdateBurnDownRequest) (*project_sprit_api.UpdateBurnDownResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || sessionItem.UserId == req.MemberUserId) {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	spritItem, err := issue_dao.SpritDao.Get(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.SpritId, req.ProjectId)
	if err != nil {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_SPRIT) {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_NO_SPRIT,
			ErrMsg: "迭代不存在",
		}, nil
	}

	hasUpdatePerm := false
	if entryItem.EntryPerm.UpdateForAll || projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || entryItem.CreateUserId == sessionItem.UserId {
		hasUpdatePerm = true
	}
	for _, userId := range entryItem.EntryPerm.ExtraUpdateUserIdList {
		if userId == sessionItem.UserId {
			hasUpdatePerm = true
			break
		}
	}
	if entryItem.MarkRemove {
		hasUpdatePerm = false
	}

	if !hasUpdatePerm {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	startDayStr := time.UnixMilli(spritItem.BasicInfo.StartTime).Format("20060102")
	endDayStr := time.UnixMilli(spritItem.BasicInfo.EndTime).Format("20060102")
	startDay, err := strconv.Atoi(startDayStr)
	if err != nil {
		return nil, err
	}
	endDay, err := strconv.Atoi(endDayStr)
	if err != nil {
		return nil, err
	}
	if req.Day < uint32(startDay) || req.Day > uint32(endDay) {
		return &project_sprit_api.UpdateBurnDownResponse{
			Code:   project_sprit_api.UpdateBurnDownResponse_CODE_OUT_OF_DAY,
			ErrMsg: "不在迭代时间区间",
		}, nil
	}
	//检查休息日
	for _, nonWorkDayTime := range spritItem.BasicInfo.NonWorkDayList {
		nonWorkDayStr := time.UnixMilli(nonWorkDayTime).Format("20060102")
		nonWorkDay, err := strconv.Atoi(nonWorkDayStr)
		if err != nil {
			return nil, err
		}
		if nonWorkDay == int(req.Day) {
			return &project_sprit_api.UpdateBurnDownResponse{
				Code:   project_sprit_api.UpdateBurnDownResponse_CODE_OUT_OF_DAY,
				ErrMsg: "命中非工作日",
			}, nil
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = issue_dao.BurnDownInfoDao.Set(sessCtx, &issue_dao.BurnDownInfoDbItem{
			SpritId:       req.SpritId,
			Day:           req.Day,
			MemberUserId:  req.MemberUserId,
			RemainMinutes: req.RemainMinutes,
		})
		if err != nil {
			return nil, err
		}
		return &project_sprit_api.UpdateBurnDownResponse{
			Code: project_sprit_api.UpdateBurnDownResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_sprit_api.UpdateBurnDownResponse), nil
}

func (apiImpl *ProjectSpritApiImpl) ListBurnDown(ctx context.Context, req *project_sprit_api.ListBurnDownRequest) (*project_sprit_api.ListBurnDownResponse, error) {
	emptyList := []*project_sprit_api.BurnDownInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_sprit_api.ListBurnDownResponse{
			Code:     project_sprit_api.ListBurnDownResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_sprit_api.ListBurnDownResponse{
			Code:     project_sprit_api.ListBurnDownResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_sprit_api.ListBurnDownResponse{
			Code:     project_sprit_api.ListBurnDownResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	exist, err := issue_dao.SpritDao.Exist(ctx, req.ProjectId, req.SpritId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &project_sprit_api.ListBurnDownResponse{
			Code:     project_sprit_api.ListBurnDownResponse_CODE_NO_SPRIT,
			ErrMsg:   "迭代不存在",
			InfoList: emptyList,
		}, nil
	}
	itemList, err := issue_dao.BurnDownInfoDao.ListBySprit(ctx, req.SpritId)
	if err != nil {
		return nil, err
	}
	infoList := []*project_sprit_api.BurnDownInfo{}
	for _, item := range itemList {
		infoList = append(infoList, item.ToBurnDownInfo())
	}
	return &project_sprit_api.ListBurnDownResponse{
		Code:     project_sprit_api.ListBurnDownResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}
