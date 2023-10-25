package events_subscribe_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/proto"
	"jihulab.com/linksaas/proto-gen-go/events_subscribe_api"
	"jihulab.com/linksaas/server/api-server/api_common"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/event_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

type EventSubscribeApiImpl struct {
	events_subscribe_api.UnimplementedEventSubscribeApiServer
}

func (apiImpl *EventSubscribeApiImpl) Create(ctx context.Context, req *events_subscribe_api.CreateRequest) (*events_subscribe_api.CreateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &events_subscribe_api.CreateResponse{
			Code:   events_subscribe_api.CreateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &events_subscribe_api.CreateResponse{
			Code:   events_subscribe_api.CreateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &events_subscribe_api.CreateResponse{
			Code:   events_subscribe_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if projectItem.Closed {
		return &events_subscribe_api.CreateResponse{
			Code:   events_subscribe_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &events_subscribe_api.CreateResponse{
			Code:   events_subscribe_api.CreateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if req.ChatBotType == events_subscribe_api.CHAT_BOT_TYPE_CHAT_BOT_DING || req.ChatBotType == events_subscribe_api.CHAT_BOT_TYPE_CHAT_BOT_FS {
		if req.ChatBotSignCode == "" {
			return &events_subscribe_api.CreateResponse{
				Code:   events_subscribe_api.CreateResponse_CODE_NEED_SIGN_CODE,
				ErrMsg: "签名令牌不能为空",
			}, nil
		}
	}
	req.EventCfg = apiImpl.adjustEventCfg(req.EventCfg)
	evCfgData, err := proto.Marshal(req.EventCfg)
	if err != nil {
		return nil, err
	}

	subscribeId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = event_dao.SubscribeDao.Insert(sessCtx, &event_dao.SubscribeInfoDbItem{
			SubscribeId:     subscribeId,
			ProjectId:       req.ProjectId,
			ChatBotName:     req.ChatBotName,
			ChatBotType:     uint32(req.ChatBotType),
			ChatBotAddr:     req.ChatBotAddr,
			ChatBotSignCode: req.ChatBotSignCode,
			EventCfgData:    evCfgData,
			CreateTime:      nowTime,
			CreateUserId:    sessionItem.UserId,
			UpdateTime:      nowTime,
			UpdateUserId:    sessionItem.UserId,
		})
		if err != nil {
			return nil, err
		}
		return &events_subscribe_api.CreateResponse{
			Code:        events_subscribe_api.CreateResponse_CODE_OK,
			SubscribeId: subscribeId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addCreateEventSubscribeEvent(sessionItem, req, projectItem, subscribeId, nowTime)
	return ret.(*events_subscribe_api.CreateResponse), nil
}

func (apiImpl *EventSubscribeApiImpl) Update(ctx context.Context, req *events_subscribe_api.UpdateRequest) (*events_subscribe_api.UpdateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &events_subscribe_api.UpdateResponse{
			Code:   events_subscribe_api.UpdateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &events_subscribe_api.UpdateResponse{
			Code:   events_subscribe_api.UpdateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &events_subscribe_api.UpdateResponse{
			Code:   events_subscribe_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if projectItem.Closed {
		return &events_subscribe_api.UpdateResponse{
			Code:   events_subscribe_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &events_subscribe_api.UpdateResponse{
			Code:   events_subscribe_api.UpdateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	subItem, err := event_dao.SubscribeDao.Get(ctx, req.ProjectId, req.SubscribeId)
	if err != nil {
		return &events_subscribe_api.UpdateResponse{
			Code:   events_subscribe_api.UpdateResponse_CODE_NO_SUBSCRIBE,
			ErrMsg: "事件订阅不存在",
		}, nil
	}

	req.EventCfg = apiImpl.adjustEventCfg(req.EventCfg)
	evCfgData, err := proto.Marshal(req.EventCfg)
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
		err = event_dao.SubscribeDao.Update(sessCtx, req.ProjectId, req.SubscribeId, req.ChatBotName, evCfgData, nowTime, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		return &events_subscribe_api.UpdateResponse{
			Code: events_subscribe_api.UpdateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addUpdateEventSubscribeEvent(sessionItem, req, projectItem, subItem, nowTime)
	return ret.(*events_subscribe_api.UpdateResponse), nil
}

func (apiImpl *EventSubscribeApiImpl) adjustEventCfg(evCfg *events_subscribe_api.EventCfg) *events_subscribe_api.EventCfg {
	//保证所有配置非空(客户端版本差异造成)
	if evCfg.CodeEvCfg == nil {
		evCfg.CodeEvCfg = &events_subscribe_api.CodeEvCfg{}
	}
	if evCfg.IdeaEvCfg == nil {
		evCfg.IdeaEvCfg = &events_subscribe_api.IdeaEvCfg{}
	}
	if evCfg.DataAnnoEvCfg == nil {
		evCfg.DataAnnoEvCfg = &events_subscribe_api.DataAnnoEvCfg{}
	}
	if evCfg.ApiCollectionEvCfg == nil {
		evCfg.ApiCollectionEvCfg = &events_subscribe_api.ApiCollectionEvCfg{}
	}
	if evCfg.AtomgitEvCfg == nil {
		evCfg.AtomgitEvCfg = &events_subscribe_api.AtomgitEvCfg{}
	}
	if evCfg.CiCdEvCfg == nil {
		evCfg.CiCdEvCfg = &events_subscribe_api.CiCdEvCfg{}
	}
	if evCfg.EntryEvCfg == nil {
		evCfg.EntryEvCfg = &events_subscribe_api.EntryEvCfg{}
	}
	return evCfg
}

func (apiImpl *EventSubscribeApiImpl) List(ctx context.Context, req *events_subscribe_api.ListRequest) (*events_subscribe_api.ListResponse, error) {
	emptyList := []*events_subscribe_api.SubscribeInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &events_subscribe_api.ListResponse{
			Code:     events_subscribe_api.ListResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &events_subscribe_api.ListResponse{
			Code:     events_subscribe_api.ListResponse_CODE_NO_PROJECT,
			ErrMsg:   "项目不存在",
			InfoList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &events_subscribe_api.ListResponse{
			Code:     events_subscribe_api.ListResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			InfoList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	subItemList, err := event_dao.SubscribeDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	//补充成员信息
	memberUserIdList := []string{}
	for _, subItem := range subItemList {
		memberUserIdList = append(memberUserIdList, subItem.CreateUserId)
		if subItem.UpdateUserId != subItem.CreateUserId {
			memberUserIdList = append(memberUserIdList, subItem.UpdateUserId)
		}
	}
	memberInfoList, err := api_common.ListMemberInfoById(ctx, req.ProjectId, memberUserIdList)
	if err != nil {
		return nil, err
	}
	memberInfoMap := map[string]api_common.CommonMemberInfo{}
	for _, memberInfo := range memberInfoList {
		memberInfoMap[memberInfo.MemberUserId] = memberInfo
	}
	//生成结果
	infoList := []*events_subscribe_api.SubscribeInfo{}
	for _, subItem := range subItemList {
		info, err := subItem.ToSubscribeInfo()
		if err != nil {
			continue
		}
		info.EventCfg = apiImpl.adjustEventCfg(info.EventCfg)
		createMember, ok := memberInfoMap[subItem.CreateUserId]
		if ok {
			info.CreateDisplayName = createMember.DisplayName
			info.CreateLogoUri = createMember.LogoUri
		}
		updateMember, ok := memberInfoMap[subItem.UpdateUserId]
		if ok {
			info.UpdateDisplayName = updateMember.DisplayName
			info.UpdateLogoUri = updateMember.LogoUri
		}
		infoList = append(infoList, info)
	}

	return &events_subscribe_api.ListResponse{
		Code:     events_subscribe_api.ListResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *EventSubscribeApiImpl) Remove(ctx context.Context, req *events_subscribe_api.RemoveRequest) (*events_subscribe_api.RemoveResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &events_subscribe_api.RemoveResponse{
			Code:   events_subscribe_api.RemoveResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &events_subscribe_api.RemoveResponse{
			Code:   events_subscribe_api.RemoveResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &events_subscribe_api.RemoveResponse{
			Code:   events_subscribe_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if projectItem.Closed {
		return &events_subscribe_api.RemoveResponse{
			Code:   events_subscribe_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &events_subscribe_api.RemoveResponse{
			Code:   events_subscribe_api.RemoveResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	subItem, err := event_dao.SubscribeDao.Get(ctx, req.ProjectId, req.SubscribeId)
	if err != nil {
		return &events_subscribe_api.RemoveResponse{
			Code:   events_subscribe_api.RemoveResponse_CODE_NO_SUBSCRIBE,
			ErrMsg: "事件订阅不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = event_dao.SubscribeDao.Remove(sessCtx, req.ProjectId, req.SubscribeId)
		if err != nil {
			return nil, err
		}
		return &events_subscribe_api.RemoveResponse{
			Code: events_subscribe_api.RemoveResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	//记录事件
	apiImpl.addRemoveEventSubscribeEvent(sessionItem, projectItem, subItem)
	return ret.(*events_subscribe_api.RemoveResponse), nil
}
