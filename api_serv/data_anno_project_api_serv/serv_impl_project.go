package data_anno_project_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/comment_dao"
	"atomgit.com/openlinksaas/api-server/dao/data_anno_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas/api-server/dao/watch_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/data_anno_project_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_comment_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_entry_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_watch_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

func (apiImpl *DataAnnoProjectApiImpl) Create(ctx context.Context, req *data_anno_project_api.CreateRequest) (*data_anno_project_api.CreateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &data_anno_project_api.CreateResponse{
			Code:   data_anno_project_api.CreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &data_anno_project_api.CreateResponse{
			Code:   data_anno_project_api.CreateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &data_anno_project_api.CreateResponse{
			Code:   data_anno_project_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &data_anno_project_api.CreateResponse{
			Code:   data_anno_project_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &data_anno_project_api.CreateResponse{
			Code:   data_anno_project_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	annProjectId := uuid.NewString()

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = data_anno_dao.AnnoProjectDao.Insert(sessCtx, &data_anno_dao.AnnoProjectInfoDbItem{
			AnnoProjectId: annProjectId,
			ProjectId:     req.ProjectId,
			BaseInfo: data_anno_dao.BaseAnnoProjectInfoDbItem{
				Desc:       req.BaseInfo.Desc,
				Config:     req.BaseInfo.Config,
				PredictUrl: req.BaseInfo.PredictUrl,
			},
			ResourceCount: 0,
			AllTaskCount:  0,
			DoneTaskCount: 0,
			MemberCount:   0,
		})
		if err != nil {
			return nil, err
		}
		return &data_anno_project_api.CreateResponse{
			Code:          data_anno_project_api.CreateResponse_CODE_OK,
			AnnoProjectId: annProjectId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*data_anno_project_api.CreateResponse), nil
}

func (apiImpl *DataAnnoProjectApiImpl) Update(ctx context.Context, req *data_anno_project_api.UpdateRequest) (*data_anno_project_api.UpdateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查信息是否存在
	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.AnnoProjectId, req.ProjectId)
	if err != nil {
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DATA_ANNO) {
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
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
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = data_anno_dao.AnnoProjectDao.Update(sessCtx, req.ProjectId, req.AnnoProjectId,
			&data_anno_dao.BaseAnnoProjectInfoDbItem{
				Desc:       req.BaseInfo.Desc,
				Config:     req.BaseInfo.Config,
				PredictUrl: req.BaseInfo.PredictUrl,
			}, sessionItem.UserId, nowTime)
		if err != nil {
			return nil, err
		}
		return &data_anno_project_api.UpdateResponse{
			Code: data_anno_project_api.UpdateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*data_anno_project_api.UpdateResponse), nil
}

func (apiImpl *DataAnnoProjectApiImpl) Remove(ctx context.Context, req *data_anno_project_api.RemoveRequest) (*data_anno_project_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.AnnoProjectId, req.ProjectId)
	if err != nil {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
		}, nil
	}

	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_DATA_ANNO) {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
		}, nil
	}

	if !entryItem.MarkRemove {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "标注项目未关闭",
		}, nil
	}

	//只有管理员和创建者可以删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || entryItem.CreateUserId == sessionItem.UserId) {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_NO_PERMISSION,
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
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.AnnoProjectId, req.ProjectId)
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
		//删除标注成员
		err = data_anno_dao.AnnoMemberDao.RemoveByAnnoProject(sessCtx, req.AnnoProjectId)
		if err != nil {
			return nil, err
		}
		//删除标注资源
		err = data_anno_dao.ResourceDao.RemoveByAnnoProject(sessCtx, req.AnnoProjectId)
		if err != nil {
			return nil, err
		}
		//删除任务
		err = data_anno_dao.AnnoTaskDao.RemoveByAnnoProject(sessCtx, req.AnnoProjectId)
		if err != nil {
			return nil, err
		}
		//删除结果
		err = data_anno_dao.AnnoResultDao.RemoveByAnnoProject(sessCtx, req.AnnoProjectId)
		if err != nil {
			return nil, err
		}
		//删除标注项目
		err = data_anno_dao.AnnoProjectDao.Remove(sessCtx, req.ProjectId, req.AnnoProjectId)
		if err != nil {
			return nil, err
		}
		//删除关注
		err = watch_dao.MyWatchDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_ENTRY), req.AnnoProjectId)
		if err != nil {
			return nil, err
		}
		//删除未读评论通知
		err = comment_dao.UnReadDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY), req.AnnoProjectId)
		if err != nil {
			return nil, err
		}
		return &data_anno_project_api.RemoveResponse{
			Code: data_anno_project_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}

	return ret.(*data_anno_project_api.RemoveResponse), nil
}

func (apiImpl *DataAnnoProjectApiImpl) Get(ctx context.Context, req *data_anno_project_api.GetRequest) (*data_anno_project_api.GetResponse, error) {
	emptyItem := &data_anno_project_api.AnnoProjectInfo{
		BaseInfo: &data_anno_project_api.BaseAnnoProjectInfo{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &data_anno_project_api.GetResponse{
			Code:   data_anno_project_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyItem,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &data_anno_project_api.GetResponse{
			Code:   data_anno_project_api.GetResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Info:   emptyItem,
		}, nil
	} else if err == utils.ErrNoRole {
		return &data_anno_project_api.GetResponse{
			Code:   data_anno_project_api.GetResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Info:   emptyItem,
		}, nil
	} else if err != nil {
		return nil, err
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.AnnoProjectId, req.ProjectId)
	if err != nil {
		return &data_anno_project_api.GetResponse{
			Code:   data_anno_project_api.GetResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
			Info:   emptyItem,
		}, nil
	}

	memberItem, _ := data_anno_dao.AnnoMemberDao.Get(ctx, req.AnnoProjectId, sessionItem.UserId)
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || entryItem.CreateUserId == sessionItem.UserId) {
		if memberItem == nil {
			return &data_anno_project_api.GetResponse{
				Code:   data_anno_project_api.GetResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
				Info:   emptyItem,
			}, nil
		}
	}
	annoProjectItem, err := data_anno_dao.AnnoProjectDao.Get(ctx, req.ProjectId, req.AnnoProjectId)
	if err != nil {
		return &data_anno_project_api.GetResponse{
			Code:   data_anno_project_api.GetResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
			Info:   emptyItem,
		}, nil
	}

	//生成结果
	info := annoProjectItem.ToAnnoProjectInfo()
	if err != nil {
		return nil, err
	}
	if memberItem != nil {
		info.MyTaskCount = memberItem.TaskCount
		info.MyDoneCount = memberItem.DoneCount
	}

	return &data_anno_project_api.GetResponse{
		Code: data_anno_project_api.GetResponse_CODE_OK,
		Info: info,
	}, nil
}
