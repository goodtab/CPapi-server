package project_vc_api_serv

import (
	"context"
	"time"

	"github.com/dchest/uniuri"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_vc_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_vc_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectVcApiImpl) CreateBlockColl(ctx context.Context, req *project_vc_api.CreateBlockCollRequest) (*project_vc_api.CreateBlockCollResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.CreateBlockCollResponse{
			Code:   project_vc_api.CreateBlockCollResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.CreateBlockCollResponse{
			Code:   project_vc_api.CreateBlockCollResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.CreateBlockCollResponse{
			Code:   project_vc_api.CreateBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_vc_api.CreateBlockCollResponse{
			Code:   project_vc_api.CreateBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//管理员才有权限
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_vc_api.CreateBlockCollResponse{
			Code:   project_vc_api.CreateBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	blockCollId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_vc_dao.BlockCollDao.Insert(sessCtx, &project_vc_dao.BlockCollDbItem{
			BlockCollId: blockCollId,
			BaseInfo: project_vc_dao.BaseBlockCollDbItem{
				Title: req.BaseInfo.Title,
			},
			ProjectId:    req.ProjectId,
			AccessToken:  uniuri.NewLenChars(32, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")),
			CreateTime:   nowTime,
			UpdateTime:   nowTime,
			CreateUserId: sessionItem.UserId,
			BlockCount:   0,
			Removed:      false,
		})
		if err != nil {
			return nil, err
		}
		return &project_vc_api.CreateBlockCollResponse{
			Code:        project_vc_api.CreateBlockCollResponse_CODE_OK,
			BlockCollId: blockCollId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_vc_api.CreateBlockCollResponse), nil
}

func (apiImpl *ProjectVcApiImpl) UpdateBlockColl(ctx context.Context, req *project_vc_api.UpdateBlockCollRequest) (*project_vc_api.UpdateBlockCollResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.UpdateBlockCollResponse{
			Code:   project_vc_api.UpdateBlockCollResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.UpdateBlockCollResponse{
			Code:   project_vc_api.UpdateBlockCollResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.UpdateBlockCollResponse{
			Code:   project_vc_api.UpdateBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_vc_api.UpdateBlockCollResponse{
			Code:   project_vc_api.UpdateBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	blockCollItem, err := project_vc_dao.BlockCollDao.Get(ctx, req.ProjectId, req.BlockCollId)
	if err != nil {
		return &project_vc_api.UpdateBlockCollResponse{
			Code:   project_vc_api.UpdateBlockCollResponse_CODE_NO_BLOCK_COLL,
			ErrMsg: "可变内容集合不存在",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || blockCollItem.CreateUserId == sessionItem.UserId) {
		return &project_vc_api.UpdateBlockCollResponse{
			Code:   project_vc_api.UpdateBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_vc_dao.BlockCollDao.UpdateBaseInfo(sessCtx, req.ProjectId, req.BlockCollId, &project_vc_dao.BaseBlockCollDbItem{
			Title: req.BaseInfo.Title,
		})
		if err != nil {
			return nil, err
		}
		return &project_vc_api.UpdateBlockCollResponse{
			Code: project_vc_api.UpdateBlockCollResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_vc_api.UpdateBlockCollResponse), nil
}

func (apiImpl *ProjectVcApiImpl) RenewBlockCollToken(ctx context.Context, req *project_vc_api.RenewBlockCollTokenRequest) (*project_vc_api.RenewBlockCollTokenResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.RenewBlockCollTokenResponse{
			Code:   project_vc_api.RenewBlockCollTokenResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.RenewBlockCollTokenResponse{
			Code:   project_vc_api.RenewBlockCollTokenResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.RenewBlockCollTokenResponse{
			Code:   project_vc_api.RenewBlockCollTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_vc_api.RenewBlockCollTokenResponse{
			Code:   project_vc_api.RenewBlockCollTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	blockCollItem, err := project_vc_dao.BlockCollDao.Get(ctx, req.ProjectId, req.BlockCollId)
	if err != nil {
		return &project_vc_api.RenewBlockCollTokenResponse{
			Code:   project_vc_api.RenewBlockCollTokenResponse_CODE_NO_BLOCK_COLL,
			ErrMsg: "可变内容集合不存在",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || blockCollItem.CreateUserId == sessionItem.UserId) {
		return &project_vc_api.RenewBlockCollTokenResponse{
			Code:   project_vc_api.RenewBlockCollTokenResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		accessToken := uniuri.NewLenChars(32, []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"))
		err = project_vc_dao.BlockCollDao.UpdateAccessToken(sessCtx, req.ProjectId, req.BlockCollId, accessToken)
		if err != nil {
			return nil, err
		}
		return &project_vc_api.RenewBlockCollTokenResponse{
			Code:        project_vc_api.RenewBlockCollTokenResponse_CODE_OK,
			AccessToken: accessToken,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_vc_api.RenewBlockCollTokenResponse), nil
}

func (apiImpl *ProjectVcApiImpl) ListBlockColl(ctx context.Context, req *project_vc_api.ListBlockCollRequest) (*project_vc_api.ListBlockCollResponse, error) {
	emptyList := []*project_vc_api.BlockColl{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.ListBlockCollResponse{
			Code:          project_vc_api.ListBlockCollResponse_CODE_WRONG_SESSION,
			ErrMsg:        "会话不存在",
			BlockCollList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.ListBlockCollResponse{
			Code:          project_vc_api.ListBlockCollResponse_CODE_NO_PROJECT,
			ErrMsg:        "项目不存在",
			BlockCollList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.ListBlockCollResponse{
			Code:          project_vc_api.ListBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg:        "没有权限",
			BlockCollList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	count, err := project_vc_dao.BlockCollDao.Count(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	blockCollItemList, err := project_vc_dao.BlockCollDao.List(ctx, req.ProjectId, true, false, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	memberUserIdList := []string{}
	for _, blockCollItem := range blockCollItemList {
		memberUserIdList = append(memberUserIdList, blockCollItem.CreateUserId)
	}
	//补充成员信息
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	blockCollList := []*project_vc_api.BlockColl{}
	for _, blockCollItem := range blockCollItemList {
		info := blockCollItem.ToBlockColl()
		memberInfo, ok := memberInfoMap[info.CreateUserId]
		if ok {
			info.CreateDisplayName = memberInfo.DisplayName
		}
		if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
			info.AccessToken = ""
		}
		blockCollList = append(blockCollList, info)
	}
	return &project_vc_api.ListBlockCollResponse{
		Code:          project_vc_api.ListBlockCollResponse_CODE_OK,
		TotalCount:    count,
		BlockCollList: blockCollList,
	}, nil
}

func (apiImpl *ProjectVcApiImpl) RemoveBlockColl(ctx context.Context, req *project_vc_api.RemoveBlockCollRequest) (*project_vc_api.RemoveBlockCollResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.RemoveBlockCollResponse{
			Code:   project_vc_api.RemoveBlockCollResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.RemoveBlockCollResponse{
			Code:   project_vc_api.RemoveBlockCollResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.RemoveBlockCollResponse{
			Code:   project_vc_api.RemoveBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_vc_api.RemoveBlockCollResponse{
			Code:   project_vc_api.RemoveBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	blockCollItem, err := project_vc_dao.BlockCollDao.Get(ctx, req.ProjectId, req.BlockCollId)
	if err != nil {
		return &project_vc_api.RemoveBlockCollResponse{
			Code:   project_vc_api.RemoveBlockCollResponse_CODE_NO_BLOCK_COLL,
			ErrMsg: "可变内容集合不存在",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || blockCollItem.CreateUserId == sessionItem.UserId) {
		return &project_vc_api.RemoveBlockCollResponse{
			Code:   project_vc_api.RemoveBlockCollResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if blockCollItem.BlockCount != 0 {
		return &project_vc_api.RemoveBlockCollResponse{
			Code:   project_vc_api.RemoveBlockCollResponse_CODE_EXIST_BLOCK,
			ErrMsg: "含有可变内容",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = project_vc_dao.BlockCollDao.UpdateRemoveFlag(sessCtx, req.ProjectId, req.BlockCollId, true)
		if err != nil {
			return nil, err
		}
		return &project_vc_api.RemoveBlockCollResponse{
			Code: project_vc_api.RemoveBlockCollResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_vc_api.RemoveBlockCollResponse), nil
}
