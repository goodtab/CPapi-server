package project_board_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/api_common"
	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/comment_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_board_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_entry_dao"
	"atomgit.com/openlinksaas/api-server/dao/watch_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_board_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_comment_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_entry_api"
	"atomgit.com/openlinksaas/proto-gen-go.git/project_watch_api"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProjectBoardApiImpl struct {
	project_board_api.UnimplementedProjectBoardApiServer
}

func (apiImpl *ProjectBoardApiImpl) checkCanUpdate(userId string, projectItem *project_dao.ProjectInfoDbItem, roleItem *project_dao.RoleInfoDbItem, entryItem *project_entry_dao.EntryInfoDbItem) bool {
	if projectItem.Closed {
		return false
	}
	if userId == projectItem.OwnerUserId || roleItem.BasicInfo.Admin || userId == entryItem.CreateUserId {
		return true
	}
	if entryItem.EntryPerm.UpdateForAll {
		return true
	}
	canUpdate := false
	for _, cmpUserId := range entryItem.EntryPerm.ExtraUpdateUserIdList {
		if cmpUserId == userId {
			canUpdate = true
		}
	}
	return canUpdate
}

func (apiImpl *ProjectBoardApiImpl) RemoveBoard(ctx context.Context, req *project_board_api.RemoveBoardRequest) (*project_board_api.RemoveBoardResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_board_api.RemoveBoardResponse{
			Code:   project_board_api.RemoveBoardResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_board_api.RemoveBoardResponse{
			Code:   project_board_api.RemoveBoardResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_board_api.RemoveBoardResponse{
			Code:   project_board_api.RemoveBoardResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &project_board_api.RemoveBoardResponse{
			Code:   project_board_api.RemoveBoardResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	entryItem, err := project_entry_dao.EntryDao.Get(ctx, req.BoardId, req.ProjectId)
	if err != nil {
		return &project_board_api.RemoveBoardResponse{
			Code:   project_board_api.RemoveBoardResponse_CODE_NO_BOARD,
			ErrMsg: "信息面板不存在",
		}, nil
	}
	if entryItem.EntryType != uint32(project_entry_api.ENTRY_TYPE_ENTRY_TYPE_BOARD) {
		return &project_board_api.RemoveBoardResponse{
			Code:   project_board_api.RemoveBoardResponse_CODE_NO_BOARD,
			ErrMsg: "信息面板不存在",
		}, nil
	}
	if !entryItem.MarkRemove {
		return &project_board_api.RemoveBoardResponse{
			Code:   project_board_api.RemoveBoardResponse_CODE_NO_PERMISSION,
			ErrMsg: "信息面板未关闭",
		}, nil
	}

	//只有管理员和信息面板创建者可以删除
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin || entryItem.CreateUserId == sessionItem.UserId) {
		return &project_board_api.RemoveBoardResponse{
			Code:   project_board_api.RemoveBoardResponse_CODE_NO_PERMISSION,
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
		err = project_entry_dao.EntryDao.Remove(sessCtx, req.BoardId, req.ProjectId)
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
		err = project_board_dao.NodeDao.RemoveByBoard(sessCtx, req.ProjectId, req.BoardId)
		if err != nil {
			return nil, err
		}
		err = project_board_dao.EdgeDao.RemoveByBoard(sessCtx, req.BoardId)
		if err != nil {
			return nil, err
		}
		//删除关注
		err = watch_dao.MyWatchDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_watch_api.WATCH_TARGET_TYPE_WATCH_TARGET_ENTRY), req.BoardId)
		if err != nil {
			return nil, err
		}
		//删除未读评论通知
		err = comment_dao.UnReadDao.RemoveByTarget(sessCtx, req.ProjectId, uint32(project_comment_api.COMMENT_TARGET_TYPE_COMMENT_TARGET_ENTRY), req.BoardId)
		if err != nil {
			return nil, err
		}
		return &project_board_api.RemoveBoardResponse{
			Code: project_board_api.RemoveBoardResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	api_common.AddRemoveEntryEvent(sessionItem, projectItem, entryItem, time.Now().UnixNano()/1e6)
	return ret.(*project_board_api.RemoveBoardResponse), nil
}
