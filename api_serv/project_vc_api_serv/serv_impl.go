package project_vc_api_serv

import (
	"context"
	"math"

	"jihulab.com/linksaas/proto-gen-go/project_vc_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/project_vc_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type ProjectVcApiImpl struct {
	project_vc_api.UnimplementedProjectVcApiServer
	webAddr string
}

func NewProjectVcApiImpl(webAddr string) *ProjectVcApiImpl {
	return &ProjectVcApiImpl{
		webAddr: webAddr,
	}
}

func (apiImpl *ProjectVcApiImpl) ListAll(ctx context.Context, req *project_vc_api.ListAllRequest) (*project_vc_api.ListAllResponse, error) {
	emptyList := []*project_vc_api.SimpleBlockColl{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_vc_api.ListAllResponse{
			Code:     project_vc_api.ListAllResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			CollList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_vc_api.ListAllResponse{
			Code:     project_vc_api.ListAllResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			CollList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_vc_api.ListAllResponse{
			Code:     project_vc_api.ListAllResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			CollList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}
	blockItemList, err := project_vc_dao.BlockDao.ListByProjectId(ctx, req.ProjectId, true, false)
	if err != nil {
		return nil, err
	}
	blockItemMap := map[string][]*project_vc_dao.BlockDbItem{}
	for _, blockItem := range blockItemList {
		tmpList, ok := blockItemMap[blockItem.BlockCollId]
		if !ok {
			tmpList = []*project_vc_dao.BlockDbItem{}
		}
		tmpList = append(tmpList, blockItem)
		blockItemMap[blockItem.BlockCollId] = tmpList
	}
	collItemList, err := project_vc_dao.BlockCollDao.List(ctx, req.ProjectId, true, false, 0, math.MaxInt64)
	if err != nil {
		return nil, err
	}
	infoList := []*project_vc_api.SimpleBlockColl{}
	for _, collItem := range collItemList {
		blockItemList, ok := blockItemMap[collItem.BlockCollId]
		if !ok {
			continue
		}
		info := &project_vc_api.SimpleBlockColl{
			BlockCollId: collItem.BlockCollId,
			Title:       collItem.BaseInfo.Title,
			BlockList:   []*project_vc_api.SimpleBlock{},
		}
		for _, blockItem := range blockItemList {
			info.BlockList = append(info.BlockList, &project_vc_api.SimpleBlock{
				BlockId: blockItem.BlockId,
				Title:   blockItem.BaseInfo.Title,
			})
		}
		infoList = append(infoList, info)
	}
	return &project_vc_api.ListAllResponse{
		Code:     project_vc_api.ListAllResponse_CODE_OK,
		CollList: infoList,
	}, nil
}
