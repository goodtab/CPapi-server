package fs_api_serv

import (
	"context"

	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/server/api-server/dao/api_coll_dao"
	"jihulab.com/linksaas/server/api-server/dao/bulletin_dao"
	"jihulab.com/linksaas/server/api-server/dao/channel_dao"
	"jihulab.com/linksaas/server/api-server/dao/data_anno_dao"
	"jihulab.com/linksaas/server/api-server/dao/fs_dao"
	"jihulab.com/linksaas/server/api-server/dao/idea_dao"
	"jihulab.com/linksaas/server/api-server/dao/issue_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_app_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_book_shelf_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_dao"
	"jihulab.com/linksaas/server/api-server/dao/project_doc_dao"
	"jihulab.com/linksaas/server/api-server/dao/requirement_dao"
	"jihulab.com/linksaas/server/api-server/dao/test_case_dao"
)

type _FsPermCheck struct{}

func (fpc *_FsPermCheck) CheckAllowRead(ctx context.Context, userId string, fsItem *fs_dao.FsInfoDbItem, fileItem *fs_dao.FileInfoDbItem) (bool, error) {
	if fpc == nil || fsItem == nil || fileItem == nil {
		return false, nil
	}
	if fsItem.OwnerType == int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT) {
		return fpc.checkProjectRead(ctx, userId, fsItem.OwnerId, fileItem)
	} else if fsItem.OwnerType == int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_USER) {
		return fpc.checkUserRead(ctx, userId, fsItem.OwnerId, fileItem)
	} else if fsItem.OwnerType == int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_GLOBAL) {
		return true, nil
	}
	return false, nil
}

func (fpc *_FsPermCheck) checkProjectRead(ctx context.Context, userId, projectId string, fileItem *fs_dao.FileInfoDbItem) (bool, error) {
	if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_CHANNEL) {
		return channel_dao.ChannelMemberInfoDao.Exist(ctx, projectId, fileItem.OwnerId, userId)
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_ISSUE) || fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT) {
		return project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT_DOC) {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
		if err != nil {
			return false, err
		}
		if !exist {
			return false, nil
		}
		docItem, err := project_doc_dao.DocDao.Get(ctx, projectId, "", fileItem.OwnerId)
		if err != nil {
			return false, err
		}
		if docItem.BaseInfo.DocPerm.ReadForAll {
			return true, nil
		}
		for _, readUserId := range docItem.BaseInfo.DocPerm.ExtraReadUserIdList {
			if readUserId == userId {
				return true, nil
			}
		}
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT_BOOK) {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
		if err != nil {
			return false, err
		}
		if !exist {
			return false, nil
		}
		exist, err = project_book_shelf_dao.BookDao.Exist(ctx, projectId, fileItem.OwnerId)
		if err != nil {
			return false, err
		}
		return exist, nil
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT_ARTIFACT) {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
		if err != nil {
			return false, err
		}
		if !exist {
			return false, nil
		}
		//TODO
		return true, nil
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_TEST_CASE) || fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_TEST_CASE_RESULT) {
		return project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_MIN_APP) {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
		if err != nil {
			return false, err
		}
		if !exist {
			return false, nil
		}
		return project_app_dao.AppDao.Exist(ctx, projectId, fileItem.OwnerId)
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_REQUIRE_MENT) {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
		if err != nil {
			return false, err
		}
		if !exist {
			return false, nil
		}
		return requirement_dao.RequirementInfoDao.Exist(ctx, projectId, fileItem.OwnerId)
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_IDEA) {
		return project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_BULLETIN) {
		return project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_DATA_ANNO) {
		memberItem, err := project_dao.MemberInfoDao.Get(ctx, projectId, userId, true, false)
		if err != nil {
			return false, err
		}
		roleItem, err := project_dao.MemberRoleDao.Get(ctx, projectId, memberItem.RoleId)
		if err != nil {
			return false, err
		}
		if roleItem.BasicInfo.Admin {
			return true, nil
		}
		//非管理员判断是否在标注项目中
		resourceItem, err := data_anno_dao.ResourceDao.Get(ctx, fileItem.OwnerId, "")
		if err != nil {
			return false, err
		}
		return data_anno_dao.AnnoMemberDao.Exist(ctx, resourceItem.AnnoProjectId, userId)
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_API_COLL) {
		exist, err := project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
		if err != nil {
			return false, err
		}
		if !exist {
			return false, nil
		}
		return api_coll_dao.InfoDao.Exist(ctx, projectId, fileItem.OwnerId)
	}
	return false, nil
}

func (fpc *_FsPermCheck) checkUserRead(ctx context.Context, userId, ownerUserId string, fileItem *fs_dao.FileInfoDbItem) (bool, error) {
	if userId == ownerUserId {
		return true, nil
	}
	if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_USER_PHOTO) {
		return true, nil
	} else if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_USER_DOC) {
		if userId == ownerUserId {
			return true, nil
		}
		//TODO 检查文档是否是公开的
	}

	return false, nil
}

func (fpc *_FsPermCheck) CheckAllowWrite(ctx context.Context, userId string, fsItem *fs_dao.FsInfoDbItem) (bool, error) {
	if fsItem.OwnerType == int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT) {
		return project_dao.MemberInfoDao.Exist(ctx, fsItem.OwnerId, userId, true, false)
	} else if fsItem.OwnerType == int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_USER) {
		return userId == fsItem.OwnerId, nil
	}
	return false, nil
}

func (fpc *_FsPermCheck) CheckAllowSetOwner(ctx context.Context, userId string, fsItem *fs_dao.FsInfoDbItem,
	fileItem *fs_dao.FileInfoDbItem, ownerType fs_api.FILE_OWNER_TYPE, ownerId string) (bool, error) {
	if fsItem.OwnerType == int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT) {
		if fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_NONE) ||
			fileItem.OwnerType == int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT) {
			return fpc.checkAllowProjectSetOwner(ctx, userId, fsItem.OwnerId, ownerType, ownerId)
		}
		return false, nil
	} else if fsItem.OwnerType == int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_USER) {
		if fileItem.OwnerType != int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_NONE) {
			return false, nil
		}
		if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_USER_PHOTO || ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_USER_DOC {
			return userId == fsItem.OwnerId, nil
		}
		return fpc.checkAllowUserSetOwner(ctx, userId, fsItem.OwnerId, ownerType, ownerId)
	}
	return false, nil
}

func (fpc *_FsPermCheck) checkAllowProjectSetOwner(ctx context.Context, userId, projectId string, ownerType fs_api.FILE_OWNER_TYPE, ownerId string) (bool, error) {
	memberExist, err := project_dao.MemberInfoDao.Exist(ctx, projectId, userId, true, false)
	if err != nil {
		return false, err
	}
	if !memberExist {
		return false, nil
	}
	if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_CHANNEL {
		return channel_dao.ChannelMemberInfoDao.Exist(ctx, projectId, ownerId, userId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_ISSUE {
		return issue_dao.IssueDao.Exist(ctx, projectId, ownerId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT {
		return true, nil
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT_DOC {
		return project_doc_dao.DocDao.Exist(ctx, projectId, "", ownerId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT_BOOK {
		return project_book_shelf_dao.BookDao.Exist(ctx, projectId, ownerId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_PROJECT_ARTIFACT {
		//无法通过接口设置
		return false, nil
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_TEST_CASE {
		return test_case_dao.EntryDao.Exist(ctx, projectId, ownerId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_TEST_CASE_RESULT {
		return test_case_dao.ResultDao.Exist(ctx, projectId, "", ownerId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_MIN_APP {
		return project_app_dao.AppDao.Exist(ctx, projectId, ownerId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_REQUIRE_MENT {
		return requirement_dao.RequirementInfoDao.Exist(ctx, projectId, ownerId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_IDEA {
		return idea_dao.IdeaDao.Exist(ctx, projectId, ownerId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_BULLETIN {
		return bulletin_dao.BulletinInfoDao.Exist(ctx, ownerId, projectId)
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_DATA_ANNO {
		return data_anno_dao.ResourceDao.Exist(ctx, ownerId, "")
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_API_COLL {
		return api_coll_dao.InfoDao.Exist(ctx, projectId, ownerId)
	}
	return false, nil
}

func (fpc *_FsPermCheck) checkAllowUserSetOwner(ctx context.Context, userId, ownerUserId string, ownerType fs_api.FILE_OWNER_TYPE, ownerId string) (bool, error) {
	if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_USER_DOC {
		if userId == ownerUserId {
			return true, nil
		}
		//TODO 检查是否存在
	} else if ownerType == fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_USER_PHOTO {
		return userId == ownerUserId, nil
	}
	return false, nil
}

func (fpc *_FsPermCheck) CheckAllowStatFs(ctx context.Context, userId string, fsItem *fs_dao.FsInfoDbItem) (bool, error) {
	if fsItem.OwnerType == int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_PROJECT) {
		return project_dao.MemberInfoDao.Exist(ctx, fsItem.OwnerId, userId, true, false)
	} else if fsItem.OwnerType == int32(fs_api.FS_OWNER_TYPE_FS_OWNER_TYPE_USER) {
		return userId == fsItem.OwnerId, nil
	}
	return false, nil
}
