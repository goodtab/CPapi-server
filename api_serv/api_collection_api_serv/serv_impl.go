package api_collection_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/api_coll_dao"
	"atomgit.com/openlinksaas/api-server/dao/comment_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas/api-server/dao/watch_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/api_collection_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/notices/notices_entry"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_comment_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_entry_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_watch_api"
	"go.mongodb.org/mongo-driver/mongo"
)

type ApiCollectionApiImpl struct {
	api_collection_api.UnimplementedApiCollectionApiServer
}

func (apiImpl *ApiCollectionApiImpl) Remove(ctx context.Context, req *api_collection_api.RemoveRequest) (*api_collection_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.ApiCollId, req.ProjectId)
	if err != nil {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_API,
			ErrMsg: "API定义不存在",
		}, nil
	}

	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_API_COLL) {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_API,
			ErrMsg: "API定义不存在",
		}, nil
	}

	if !entryItem.MarkRemove {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "API定义未关闭",
		}, nil
	}

	//只有管理员和文档创建者可以删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || entryItem.CreateUserId == sessionItem.UserId) {
		return &api_collection_api.RemoveResponse{
			Code:   api_collection_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除入口
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.ApiCollId, req.ProjectId)
		if err != nil {
			return nil, err
		}
		//处理父目录状态
		if entryItem.ParentFolderId != "" {
			count, err := project_entry_dao.EntryDao.CountByParentFolder(sessCtx, req.ProjectId, entryItem.ParentFolderId)
			if err != nil {
				return nil, err
			}
			err = project_entry_dao.FolderDao.UpdateSubEntryCount(sessCtx, req.ProjectId, entryItem.ParentFolderId, count)
			if err != nil {
				return nil, err
			}
		}
		//删除内容
		if entryItem.ExtraApiCollInfo.ApiCollType == uint32(project_entry_api.API_COLL_TYPE_API_COLL_GRPC) {
			err = api_coll_dao.GrpcExtraDao.Remove(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
		} else if entryItem.ExtraApiCollInfo.ApiCollType == uint32(project_entry_api.API_COLL_TYPE_API_COLL_OPENAPI) {
			err = api_coll_dao.OpenApiExtraDao.Remove(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
		} else if entryItem.ExtraApiCollInfo.ApiCollType == uint32(project_entry_api.API_COLL_TYPE_API_COLL_CUSTOM) {
			err = api_coll_dao.CustomExtraDao.Remove(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
			err = api_coll_dao.ApiGroupDao.RemoveByColl(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
			err = api_coll_dao.ApiItemDao.RemoveByColl(sessCtx, req.ApiCollId)
			if err != nil {
				return nil, err
			}
		}
		//删除关注
		err = watch_dao.MyWatchDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_ENTRY), req.ApiCollId)
		if err != nil {
			return nil, err
		}
		//删除未读评论通知
		err = comment_dao.UnReadDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY), req.ApiCollId)
		if err != nil {
			return nil, err
		}
		return &api_collection_api.RemoveResponse{
			Code: api_collection_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//发送通知
	go api_common.SendNoticeToProjectScope(context.Background(), req.ProjectId, &notices_entry.RemoveEntryNotice{
		ProjectId: req.ProjectId,
		EntryId:   req.ApiCollId,
	})
	return ret.(*api_collection_api.RemoveResponse), nil
}
