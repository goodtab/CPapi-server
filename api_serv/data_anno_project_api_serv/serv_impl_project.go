package data_anno_project_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/proto"
	"jihulab.com/linksaas/proto-gen-go/data_anno_project_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/data_anno_dao"
	"jihulab.com/linksaas/server/api-server/dao/user_dao"
	"jihulab.com/linksaas/server/api-server/utils"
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

	configData, err := proto.Marshal(req.BaseInfo.Config)
	if err != nil {
		return nil, err
	}

	annProjectId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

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
				Name:       req.BaseInfo.Name,
				AnnoType:   uint32(req.BaseInfo.Config.AnnoType),
				ConfigData: configData,
			},
			ResourceCount: 0,
			AllTaskCount:  0,
			DoneTaskCount: 0,
			MemberCount:   0,
			CreateTime:    nowTime,
			CreateUserId:  sessionItem.UserId,
			UpdateTime:    nowTime,
			UpdateUserId:  sessionItem.UserId,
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
	//记录事件
	apiImpl.addCreateAnnoProjectEvent(sessionItem, req, projectItem, annProjectId, nowTime)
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
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	//检查标注项目是否存在
	annoProjectItem, err := data_anno_dao.AnnoProjectDao.Get(ctx, req.ProjectId, req.AnnoProjectId)
	if err != nil {
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
		}, nil
	}
	annoProject, err := annoProjectItem.ToAnnoProjectInfo()
	if err != nil {
		return nil, err
	}
	if annoProject.BaseInfo.Config.AnnoType != req.BaseInfo.Config.AnnoType {
		return &data_anno_project_api.UpdateResponse{
			Code:   data_anno_project_api.UpdateResponse_CODE_NOT_ALLOW,
			ErrMsg: "不能修改标注类型",
		}, nil
	}

	configData, err := proto.Marshal(req.BaseInfo.Config)
	if err != nil {
		return nil, err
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
				Name:       req.BaseInfo.Name,
				AnnoType:   uint32(req.BaseInfo.Config.AnnoType),
				ConfigData: configData,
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
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	//检查标注项目是否存在
	annoProjectItem, err := data_anno_dao.AnnoProjectDao.Get(ctx, req.ProjectId, req.AnnoProjectId)
	if err != nil {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
		}, nil
	}
	if annoProjectItem.ResourceCount > 0 {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_HAS_RESOURCE,
			ErrMsg: "请先清空标注资源",
		}, nil
	}
	if annoProjectItem.MemberCount > 0 {
		return &data_anno_project_api.RemoveResponse{
			Code:   data_anno_project_api.RemoveResponse_CODE_HAS_MEMBER,
			ErrMsg: "请先清空标注成员",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = data_anno_dao.AnnoProjectDao.Remove(sessCtx, req.ProjectId, req.AnnoProjectId)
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
	//记录事件
	apiImpl.addRemoveAnnoProjectEvent(sessionItem, projectItem, annoProjectItem)
	return ret.(*data_anno_project_api.RemoveResponse), nil
}

func (apiImpl *DataAnnoProjectApiImpl) List(ctx context.Context, req *data_anno_project_api.ListRequest) (*data_anno_project_api.ListResponse, error) {
	emptyList := []*data_anno_project_api.AnnoProjectInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &data_anno_project_api.ListResponse{
			Code:     data_anno_project_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &data_anno_project_api.ListResponse{
			Code:     data_anno_project_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &data_anno_project_api.ListResponse{
			Code:     data_anno_project_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	count := uint32(0)
	annoProjectItemList := []*data_anno_dao.AnnoProjectInfoDbItem{}
	if projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin {
		count, err = data_anno_dao.AnnoProjectDao.Count(ctx, req.ProjectId)
		if err != nil {
			return nil, err
		}
		annoProjectItemList, err = data_anno_dao.AnnoProjectDao.List(ctx, req.ProjectId, int64(req.Offset), int64(req.Limit))
		if err != nil {
			return nil, err
		}
	} else {
		annoProjectIdList, err := data_anno_dao.AnnoMemberDao.DistinctProjectByMember(ctx, req.ProjectId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		count = uint32(len(annoProjectIdList))
		annoProjectItemList, err = data_anno_dao.AnnoProjectDao.ListById(ctx, req.ProjectId, annoProjectIdList, int64(req.Offset), int64(req.Limit))
		if err != nil {
			return nil, err
		}
	}
	//补充用户任务量
	annoProjectIdList := []string{}
	for _, annoProjectItem := range annoProjectItemList {
		annoProjectIdList = append(annoProjectIdList, annoProjectItem.AnnoProjectId)
	}
	memberItemList, err := data_anno_dao.AnnoMemberDao.ListByMember(ctx, annoProjectIdList, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	memberItemMap := map[string]*data_anno_dao.MemberInfoDbItem{}
	for _, memberItem := range memberItemList {
		memberItemMap[memberItem.AnnoProjectId] = memberItem
	}
	//补充用户信息
	userIdList := []string{}
	for _, annoProjectItem := range annoProjectItemList {
		userIdList = append(userIdList, annoProjectItem.CreateUserId)
		userIdList = append(userIdList, annoProjectItem.UpdateUserId)
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//生成结果
	infoList := []*data_anno_project_api.AnnoProjectInfo{}
	for _, annoProjectItem := range annoProjectItemList {
		info, err := annoProjectItem.ToAnnoProjectInfo()
		if err != nil {
			return nil, err
		}
		createUser, ok := userItemMap[info.CreateUserId]
		if ok {
			info.CreateDisplayName = createUser.BasicInfo.DisplayName
			info.CreateLogoUri = createUser.BasicInfo.LogoUri
		}
		updateUser, ok := userItemMap[info.UpdateUserId]
		if ok {
			info.UpdateDisplayName = updateUser.BasicInfo.DisplayName
			info.UpdateLogoUri = updateUser.BasicInfo.LogoUri
		}
		memberItem, ok := memberItemMap[info.AnnoProjectId]
		if ok {
			info.MyTaskCount = memberItem.TaskCount
			info.MyDoneCount = memberItem.DoneCount
		}
		infoList = append(infoList, info)
	}
	return &data_anno_project_api.ListResponse{
		TotalCount: count,
		Code:       data_anno_project_api.ListResponse_CODE_OK,
		InfoList:   infoList,
	}, nil
}

func (apiImpl *DataAnnoProjectApiImpl) Get(ctx context.Context, req *data_anno_project_api.GetRequest) (*data_anno_project_api.GetResponse, error) {
	emptyItem := &data_anno_project_api.AnnoProjectInfo{
		BaseInfo: &data_anno_project_api.BaseAnnoProjectInfo{
			Config: &data_anno_project_api.AnnoConfig{
				Config: &data_anno_project_api.AnnoConfig_AudioEntityIdenti{
					AudioEntityIdenti: &data_anno_project_api.AudioEntityIdentiConfig{
						LabelList: []*data_anno_project_api.AnnoLabel{},
					},
				},
			},
		},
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

	memberItem, _ := data_anno_dao.AnnoMemberDao.Get(ctx, req.AnnoProjectId, sessionItem.UserId)
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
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
	//补充用户信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{annoProjectItem.CreateUserId, annoProjectItem.UpdateUserId})
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}
	//生成结果
	info, err := annoProjectItem.ToAnnoProjectInfo()
	if err != nil {
		return nil, err
	}
	createUser, ok := userItemMap[info.CreateUserId]
	if ok {
		info.CreateDisplayName = createUser.BasicInfo.DisplayName
		info.CreateLogoUri = createUser.BasicInfo.LogoUri
	}
	updateUser, ok := userItemMap[info.UpdateUserId]
	if ok {
		info.UpdateDisplayName = updateUser.BasicInfo.DisplayName
		info.UpdateLogoUri = updateUser.BasicInfo.LogoUri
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
