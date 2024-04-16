package skill_learn_api_serv

import (
	"context"
	"time"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/org_dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_center_dao"
	"atomgit.com/openlinksaas/api-server/dao/skill_learn_dao"
	"atomgit.com/openlinksaas/api-server/dao/user_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/skill_learn_api"
	"go.mongodb.org/mongo-driver/mongo"
)

type SkillLearnApiImpl struct {
	skill_learn_api.UnimplementedSkillLearnApiServer
}

func (apiImpl *SkillLearnApiImpl) AddLearnRecord(ctx context.Context, req *skill_learn_api.AddLearnRecordRequest) (*skill_learn_api.AddLearnRecordResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.AddLearnRecordResponse{
			Code:   skill_learn_api.AddLearnRecordResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查技能点是否存在
	exist, err := skill_center_dao.PointDao.Exist(ctx, req.CateId, req.PointId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_learn_api.AddLearnRecordResponse{
			Code:   skill_learn_api.AddLearnRecordResponse_CODE_NO_POINT,
			ErrMsg: "技能点不存在",
		}, nil
	}
	//检查是否已经学习
	exist, err = skill_learn_dao.UserLearnIndexDao.Exist(ctx, sessionItem.UserId, req.PointId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &skill_learn_api.AddLearnRecordResponse{
			Code:   skill_learn_api.AddLearnRecordResponse_CODE_HAS_LEARN,
			ErrMsg: "已学习当前技能点",
		}, nil
	}

	//检查上次学习时间点
	nowTime := time.Now().UnixNano() / 1e6
	userStateItem, err := skill_learn_dao.UserLearnStateDao.Get(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if (nowTime - userStateItem.LastLearnTime) < (2 * 3600 * 1000) {
		return &skill_learn_api.AddLearnRecordResponse{
			Code:   skill_learn_api.AddLearnRecordResponse_CODE_NO_POINT,
			ErrMsg: "必须间隔两小时以上",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//写入学习记录
		err = skill_learn_dao.LearnRecordDao.Insert(sessCtx, &skill_learn_dao.LearnRecordInfoDbItem{
			UserId:               sessionItem.UserId,
			PointId:              req.PointId,
			LearnMaterialContent: req.LearnMaterialContent,
			LearnMaterialLen:     req.LearnMaterialLen,
			MyLearnedContent:     req.MyLearnedContent,
			MyLearnedLen:         req.MyLearnedLen,
			LearnHour:            req.LearnHour,
			VoteCount:            0,
			CreateTime:           nowTime,
			UpdateTime:           nowTime,
		})
		if err != nil {
			return nil, err
		}
		//更新知识点学习索引
		err = skill_learn_dao.PointLearnIndexDao.Insert(sessCtx, &skill_learn_dao.PointLearnIndexDbItem{
			UserId:    sessionItem.UserId,
			PointId:   req.PointId,
			SortValue: 0,
			TimeStamp: nowTime,
		})
		if err != nil {
			return nil, err
		}
		//设置知识点学习记录数量
		count, err := skill_learn_dao.PointLearnIndexDao.Count(sessCtx, req.PointId)
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.PointDao.UpdateTotalLearnCount(sessCtx, req.CateId, req.PointId, count)
		if err != nil {
			return nil, err
		}
		//更新用户学习索引
		err = skill_learn_dao.UserLearnIndexDao.Insert(sessCtx, &skill_learn_dao.UserLearnIndexDbItem{
			UserId:    sessionItem.UserId,
			CateId:    req.CateId,
			PointId:   req.PointId,
			TimeStamp: nowTime,
		})
		if err != nil {
			return nil, err
		}
		//更新用户学习状态
		count, err = skill_learn_dao.UserLearnIndexDao.Count(sessCtx, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		err = skill_learn_dao.UserLearnStateDao.Update(sessCtx, sessionItem.UserId, count, nowTime)
		if err != nil {
			return nil, err
		}
		return &skill_learn_api.AddLearnRecordResponse{
			Code: skill_learn_api.AddLearnRecordResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_learn_api.AddLearnRecordResponse), nil
}

func (apiImpl *SkillLearnApiImpl) UpdateLearnRecord(ctx context.Context, req *skill_learn_api.UpdateLearnRecordRequest) (*skill_learn_api.UpdateLearnRecordResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.UpdateLearnRecordResponse{
			Code:   skill_learn_api.UpdateLearnRecordResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查技能点是否存在
	exist, err := skill_center_dao.PointDao.Exist(ctx, req.CateId, req.PointId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_learn_api.UpdateLearnRecordResponse{
			Code:   skill_learn_api.UpdateLearnRecordResponse_CODE_NO_POINT,
			ErrMsg: "技能点不存在",
		}, nil
	}
	//检查学习记录是否存在
	exist, err = skill_learn_dao.LearnRecordDao.Exist(ctx, req.PointId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_learn_api.UpdateLearnRecordResponse{
			Code:   skill_learn_api.UpdateLearnRecordResponse_CODE_NO_RECORD,
			ErrMsg: "学习记录不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//更新学习记录
		err = skill_learn_dao.LearnRecordDao.Update(sessCtx, req.PointId, sessionItem.UserId, req.LearnMaterialContent, req.LearnMaterialLen,
			req.MyLearnedContent, req.MyLearnedLen, req.LearnHour, nowTime)
		if err != nil {
			return nil, err
		}
		//清空投票记录
		err = skill_learn_dao.VotedDao.RemoveByLearnUser(sessCtx, req.PointId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		err = skill_learn_dao.LearnRecordDao.UpdateVoteCount(sessCtx, req.PointId, sessionItem.UserId, 0)
		if err != nil {
			return nil, err
		}
		return &skill_learn_api.UpdateLearnRecordResponse{
			Code: skill_learn_api.UpdateLearnRecordResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_learn_api.UpdateLearnRecordResponse), nil
}

func (apiImpl *SkillLearnApiImpl) RemoveLearnRecord(ctx context.Context, req *skill_learn_api.RemoveLearnRecordRequest) (*skill_learn_api.RemoveLearnRecordResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.RemoveLearnRecordResponse{
			Code:   skill_learn_api.RemoveLearnRecordResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查技能点是否存在
	exist, err := skill_center_dao.PointDao.Exist(ctx, req.CateId, req.PointId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_learn_api.RemoveLearnRecordResponse{
			Code:   skill_learn_api.RemoveLearnRecordResponse_CODE_NO_POINT,
			ErrMsg: "技能点不存在",
		}, nil
	}
	//检查学习记录是否存在
	exist, err = skill_learn_dao.LearnRecordDao.Exist(ctx, req.PointId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_learn_api.RemoveLearnRecordResponse{
			Code: skill_learn_api.RemoveLearnRecordResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除学习记录
		err = skill_learn_dao.LearnRecordDao.Remove(sessCtx, req.PointId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		//从技能点索引删除
		err = skill_learn_dao.PointLearnIndexDao.Remove(sessCtx, req.PointId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		//从用户索引删除
		err = skill_learn_dao.UserLearnIndexDao.Remove(sessCtx, sessionItem.UserId, req.PointId)
		if err != nil {
			return nil, err
		}
		//更新用户状态
		count, err := skill_learn_dao.UserLearnIndexDao.Count(sessCtx, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		lastLearnTime := int64(0)
		indexItemList, err := skill_learn_dao.UserLearnIndexDao.List(sessCtx, sessionItem.UserId, 0, 1)
		if err != nil {
			return nil, err
		}
		if len(indexItemList) > 0 {
			lastLearnTime = indexItemList[0].TimeStamp
		}
		err = skill_learn_dao.UserLearnStateDao.Update(sessCtx, sessionItem.UserId, count, lastLearnTime)
		if err != nil {
			return nil, err
		}
		//清除投票记录
		err = skill_learn_dao.VotedDao.RemoveByLearnUser(sessCtx, req.PointId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		//更新技能点学习记录数量
		count, err = skill_learn_dao.PointLearnIndexDao.Count(sessCtx, req.PointId)
		if err != nil {
			return nil, err
		}
		err = skill_center_dao.PointDao.UpdateTotalLearnCount(sessCtx, req.CateId, req.PointId, count)
		if err != nil {
			return nil, err
		}
		return &skill_learn_api.RemoveLearnRecordResponse{
			Code: skill_learn_api.RemoveLearnRecordResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_learn_api.RemoveLearnRecordResponse), nil
}

func (apiImpl *SkillLearnApiImpl) ListLearnRecord(ctx context.Context, req *skill_learn_api.ListLearnRecordRequest) (*skill_learn_api.ListLearnRecordResponse, error) {
	emptyList := []*skill_learn_api.LearnRecordInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.ListLearnRecordResponse{
			Code:       skill_learn_api.ListLearnRecordResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			RecordList: emptyList,
		}, nil
	}
	//检查技能点是否存在
	pointItem, err := skill_center_dao.PointDao.Get(ctx, req.CateId, req.PointId)
	if err != nil {
		return &skill_learn_api.ListLearnRecordResponse{
			Code:       skill_learn_api.ListLearnRecordResponse_CODE_NO_POINT,
			ErrMsg:     "技能点不存在",
			RecordList: emptyList,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return nil, err
	}

	count, err := skill_learn_dao.PointLearnIndexDao.Count(ctx, req.PointId)
	if err != nil {
		return nil, err
	}

	indexItemList, err := skill_learn_dao.PointLearnIndexDao.List(ctx, req.PointId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}
	recordIdList := []string{}
	userIdList := []string{}
	for _, indexItem := range indexItemList {
		userIdList = append(userIdList, indexItem.UserId)
		recordIdList = append(recordIdList, skill_learn_dao.LearnRecordDao.GenRecordId(req.PointId, indexItem.UserId))
	}
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, userIdList)
	if err != nil {
		return nil, err
	}
	userItemMap := map[string]*user_dao.UserInfoDbItem{}
	for _, userItem := range userItemList {
		userItemMap[userItem.UserId] = userItem
	}

	//获取我的投票
	learnUserIdList, err := skill_learn_dao.VotedDao.DistinctByVoteUser(ctx, req.PointId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	learnUserIdMap := map[string]bool{}
	for _, learnUserId := range learnUserIdList {
		learnUserIdMap[learnUserId] = true
	}

	recordItemList, err := skill_learn_dao.LearnRecordDao.ListById(ctx, recordIdList)
	if err != nil {
		return nil, err
	}

	//生成结果
	recordList := []*skill_learn_api.LearnRecordInfo{}
	for _, recordItem := range recordItemList {
		record := recordItem.ToLearnRecordInfo()
		userItem, ok := userItemMap[recordItem.UserId]
		if ok {
			record.UserDisplayName = userItem.BasicInfo.DisplayName
			record.UserLogoUri = userItem.BasicInfo.LogoUri
		}
		record.PointName = pointItem.PointName
		record.FullPointName = pointItem.FullPointName
		record.CateId = req.CateId
		record.CateName = cateItem.CateName
		record.MyVote = learnUserIdMap[recordItem.UserId]
		recordList = append(recordList, record)
	}

	return &skill_learn_api.ListLearnRecordResponse{
		Code:       skill_learn_api.ListLearnRecordResponse_CODE_OK,
		TotalCount: count,
		RecordList: recordList,
	}, nil
}

func (apiImpl *SkillLearnApiImpl) ListLearnRecordInOrg(ctx context.Context, req *skill_learn_api.ListLearnRecordInOrgRequest) (*skill_learn_api.ListLearnRecordInOrgResponse, error) {
	emptyList := []*skill_learn_api.LearnRecordInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.ListLearnRecordInOrgResponse{
			Code:       skill_learn_api.ListLearnRecordInOrgResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			RecordList: emptyList,
		}, nil
	}
	orgItem, err := org_dao.OrgInfoDao.Get(ctx, req.OrgId)
	if err != nil {
		return &skill_learn_api.ListLearnRecordInOrgResponse{
			Code:       skill_learn_api.ListLearnRecordInOrgResponse_CODE_NO_ORG,
			ErrMsg:     "组织不存在",
			RecordList: emptyList,
		}, nil
	}
	curMemberItem, err := org_dao.MemberDao.Get(ctx, req.OrgId, sessionItem.UserId)
	if err != nil {
		return &skill_learn_api.ListLearnRecordInOrgResponse{
			Code:       skill_learn_api.ListLearnRecordInOrgResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			RecordList: emptyList,
		}, nil
	}
	targetMemberItem, err := org_dao.MemberDao.Get(ctx, req.OrgId, req.MemberUserId)
	if err != nil {
		return &skill_learn_api.ListLearnRecordInOrgResponse{
			Code:       skill_learn_api.ListLearnRecordInOrgResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			RecordList: emptyList,
		}, nil
	}
	//检查部门层级关系
	if !(orgItem.OwnerUserId == sessionItem.UserId || req.MemberUserId == sessionItem.UserId || curMemberItem.ParentDepartMentId == "") {
		include, err := utils.CheckIncludeDepartMent(ctx, req.OrgId, targetMemberItem.ParentDepartMentId, curMemberItem.ParentDepartMentId)
		if err != nil {
			return nil, err
		}
		if !include {
			return &skill_learn_api.ListLearnRecordInOrgResponse{
				Code:       skill_learn_api.ListLearnRecordInOrgResponse_CODE_NO_PERMISSION,
				ErrMsg:     "没有权限",
				RecordList: emptyList,
			}, nil
		}
	}

	userStateItem, err := skill_learn_dao.UserLearnStateDao.Get(ctx, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	indexItemList, err := skill_learn_dao.UserLearnIndexDao.List(ctx, req.MemberUserId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	recordIdList := []string{}
	pointIdList := []string{}
	cateIdList := []string{}
	for _, indexItem := range indexItemList {
		recordIdList = append(recordIdList, skill_learn_dao.LearnRecordDao.GenRecordId(indexItem.PointId, indexItem.UserId))
		pointIdList = append(pointIdList, indexItem.PointId)
		cateIdList = append(cateIdList, indexItem.CateId)
	}

	recordItemList, err := skill_learn_dao.LearnRecordDao.ListById(ctx, recordIdList)
	if err != nil {
		return nil, err
	}

	//获取知识点信息
	pointItemList, err := skill_center_dao.PointDao.ListById(ctx, pointIdList)
	if err != nil {
		return nil, err
	}
	pointItemMap := map[string]*skill_center_dao.SkillPointInfoDbItem{}
	for _, pointItem := range pointItemList {
		pointItemMap[pointItem.PointId] = pointItem
	}

	//获取分类信息
	cateItemList, err := skill_center_dao.CateDao.ListById(ctx, cateIdList)
	if err != nil {
		return nil, err
	}
	cateNameMap := map[string]string{}
	for _, cateItem := range cateItemList {
		cateNameMap[cateItem.CateId] = cateItem.CateName
	}
	//获取用户信息
	userItemList, err := user_dao.UserInfoDao.ListById(ctx, []string{req.MemberUserId})
	if err != nil {
		return nil, err
	}
	//生成结果
	recordList := []*skill_learn_api.LearnRecordInfo{}
	for _, recordItem := range recordItemList {
		record := recordItem.ToLearnRecordInfo()
		if len(userItemList) > 0 {
			record.UserDisplayName = userItemList[0].BasicInfo.DisplayName
			record.UserLogoUri = userItemList[0].BasicInfo.LogoUri
		}
		pointItem, ok := pointItemMap[recordItem.PointId]
		if ok {
			record.PointName = pointItem.PointName
			record.FullPointName = pointItem.FullPointName
			record.CateId = pointItem.CateId
			record.CateName = cateNameMap[pointItem.CateId]
		}
		//XXX 没有计算是否点赞
		recordList = append(recordList, record)
	}
	return &skill_learn_api.ListLearnRecordInOrgResponse{
		Code:       skill_learn_api.ListLearnRecordInOrgResponse_CODE_OK,
		TotalCount: userStateItem.LearnPointCount,
		RecordList: recordList,
	}, nil
}

func (apiImpl *SkillLearnApiImpl) GetMySkillState(ctx context.Context, req *skill_learn_api.GetMySkillStateRequest) (*skill_learn_api.GetMySkillStateResponse, error) {
	emptyInfo := &skill_learn_api.MyLearnStateInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.GetMySkillStateResponse{
			Code:      skill_learn_api.GetMySkillStateResponse_CODE_WRONG_SESSION,
			ErrMsg:    "会话不存在",
			StateInfo: emptyInfo,
		}, nil
	}

	stateItem, err := skill_learn_dao.UserLearnStateDao.Get(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	return &skill_learn_api.GetMySkillStateResponse{
		Code:      skill_learn_api.GetMySkillStateResponse_CODE_OK,
		StateInfo: stateItem.ToMyLearnStateInfo(),
	}, nil
}

func (apiImpl *SkillLearnApiImpl) ListMyLearnRecord(ctx context.Context, req *skill_learn_api.ListMyLearnRecordRequest) (*skill_learn_api.ListMyLearnRecordResponse, error) {
	emptyList := []*skill_learn_api.LearnRecordInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.ListMyLearnRecordResponse{
			Code:       skill_learn_api.ListMyLearnRecordResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			RecordList: emptyList,
		}, nil
	}

	userStateItem, err := skill_learn_dao.UserLearnStateDao.Get(ctx, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	indexItemList, err := skill_learn_dao.UserLearnIndexDao.List(ctx, sessionItem.UserId, int64(req.Offset), int64(req.Limit))
	if err != nil {
		return nil, err
	}

	recordIdList := []string{}
	pointIdList := []string{}
	cateIdList := []string{}
	for _, indexItem := range indexItemList {
		recordIdList = append(recordIdList, skill_learn_dao.LearnRecordDao.GenRecordId(indexItem.PointId, indexItem.UserId))
		pointIdList = append(pointIdList, indexItem.PointId)
		cateIdList = append(cateIdList, indexItem.CateId)
	}

	recordItemList, err := skill_learn_dao.LearnRecordDao.ListById(ctx, recordIdList)
	if err != nil {
		return nil, err
	}

	//获取知识点信息
	pointItemList, err := skill_center_dao.PointDao.ListById(ctx, pointIdList)
	if err != nil {
		return nil, err
	}
	pointItemMap := map[string]*skill_center_dao.SkillPointInfoDbItem{}
	for _, pointItem := range pointItemList {
		pointItemMap[pointItem.PointId] = pointItem
	}

	//获取分类信息
	cateItemList, err := skill_center_dao.CateDao.ListById(ctx, cateIdList)
	if err != nil {
		return nil, err
	}
	cateNameMap := map[string]string{}
	for _, cateItem := range cateItemList {
		cateNameMap[cateItem.CateId] = cateItem.CateName
	}

	//生成结果
	recordList := []*skill_learn_api.LearnRecordInfo{}
	for _, recordItem := range recordItemList {
		record := recordItem.ToLearnRecordInfo()
		record.UserDisplayName = sessionItem.DisplayName
		record.UserLogoUri = sessionItem.LogoUri
		pointItem, ok := pointItemMap[recordItem.PointId]
		if ok {
			record.PointName = pointItem.PointName
			record.FullPointName = pointItem.FullPointName
			record.CateId = pointItem.CateId
			record.CateName = cateNameMap[pointItem.CateId]
		}
		recordList = append(recordList, record)
	}
	return &skill_learn_api.ListMyLearnRecordResponse{
		Code:       skill_learn_api.ListMyLearnRecordResponse_CODE_OK,
		TotalCount: userStateItem.LearnPointCount,
		RecordList: recordList,
	}, nil
}

func (apiImpl *SkillLearnApiImpl) GetMyLearnRecord(ctx context.Context, req *skill_learn_api.GetMyLearnRecordRequest) (*skill_learn_api.GetMyLearnRecordResponse, error) {
	emptyInfo := &skill_learn_api.LearnRecordInfo{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.GetMyLearnRecordResponse{
			Code:       skill_learn_api.GetMyLearnRecordResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			RecordInfo: emptyInfo,
		}, nil
	}
	//检查知识点是否存在
	pointItem, err := skill_center_dao.PointDao.Get(ctx, req.CateId, req.PointId)
	if err != nil {
		return &skill_learn_api.GetMyLearnRecordResponse{
			Code:       skill_learn_api.GetMyLearnRecordResponse_CODE_NO_POINT,
			ErrMsg:     "技能点不存在",
			RecordInfo: emptyInfo,
		}, nil
	}

	cateItem, err := skill_center_dao.CateDao.Get(ctx, req.CateId)
	if err != nil {
		return nil, err
	}

	recordItem, err := skill_learn_dao.LearnRecordDao.Get(ctx, req.PointId, sessionItem.UserId)
	if err != nil {
		return &skill_learn_api.GetMyLearnRecordResponse{
			Code:       skill_learn_api.GetMyLearnRecordResponse_CODE_NO_RECORD,
			ErrMsg:     "学习记录不存在",
			RecordInfo: emptyInfo,
		}, nil
	}

	record := recordItem.ToLearnRecordInfo()
	record.UserDisplayName = sessionItem.DisplayName
	record.UserLogoUri = sessionItem.LogoUri
	record.PointName = pointItem.PointName
	record.CateId = req.CateId
	record.CateName = cateItem.CateName
	record.FullPointName = pointItem.FullPointName

	return &skill_learn_api.GetMyLearnRecordResponse{
		Code:       skill_learn_api.GetMyLearnRecordResponse_CODE_OK,
		RecordInfo: record,
	}, nil
}

func (apiImpl *SkillLearnApiImpl) Vote(ctx context.Context, req *skill_learn_api.VoteRequest) (*skill_learn_api.VoteResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.VoteResponse{
			Code:   skill_learn_api.VoteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查知识点是否存在
	exist, err := skill_center_dao.PointDao.Exist(ctx, req.CateId, req.PointId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_learn_api.VoteResponse{
			Code:   skill_learn_api.VoteResponse_CODE_NO_POINT,
			ErrMsg: "技能点不存在",
		}, nil
	}
	//检查是否已经关注
	exist, err = skill_learn_dao.VotedDao.Exist(ctx, req.PointId, req.LearnUserId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if exist {
		return &skill_learn_api.VoteResponse{
			Code: skill_learn_api.VoteResponse_CODE_OK,
		}, nil
	}
	if req.LearnUserId == sessionItem.UserId { //不能给自己投票
		return &skill_learn_api.VoteResponse{
			Code:   skill_learn_api.VoteResponse_CODE_FORBID,
			ErrMsg: "不能给自己投票",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//增加投票记录
		err = skill_learn_dao.VotedDao.Insert(sessCtx, &skill_learn_dao.VoteDbItem{
			PointId:     req.PointId,
			LearnUserId: req.LearnUserId,
			VoteUserId:  sessionItem.UserId,
			TimeStamp:   nowTime,
		})
		if err != nil {
			return nil, err
		}
		//更新学习记录的投票数
		count, err := skill_learn_dao.VotedDao.CountByLearnUser(sessCtx, req.PointId, req.LearnUserId)
		if err != nil {
			return nil, err
		}
		err = skill_learn_dao.LearnRecordDao.UpdateVoteCount(sessCtx, req.PointId, req.LearnUserId, count)
		if err != nil {
			return nil, err
		}
		//更新排序值
		err = skill_learn_dao.PointLearnIndexDao.UpdateSortValue(sessCtx, req.PointId, req.LearnUserId, count)
		if err != nil {
			return nil, err
		}
		return &skill_learn_api.VoteResponse{
			Code: skill_learn_api.VoteResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_learn_api.VoteResponse), nil
}

func (apiImpl *SkillLearnApiImpl) CancelVote(ctx context.Context, req *skill_learn_api.CancelVoteRequest) (*skill_learn_api.CancelVoteResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &skill_learn_api.CancelVoteResponse{
			Code:   skill_learn_api.CancelVoteResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查知识点是否存在
	exist, err := skill_center_dao.PointDao.Exist(ctx, req.CateId, req.PointId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_learn_api.CancelVoteResponse{
			Code:   skill_learn_api.CancelVoteResponse_CODE_NO_POINT,
			ErrMsg: "技能点不存在",
		}, nil
	}
	//检查是否已经关注
	exist, err = skill_learn_dao.VotedDao.Exist(ctx, req.PointId, req.LearnUserId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &skill_learn_api.CancelVoteResponse{
			Code: skill_learn_api.CancelVoteResponse_CODE_OK,
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		//删除投票记录
		err = skill_learn_dao.VotedDao.Remove(sessCtx, req.PointId, req.LearnUserId, sessionItem.UserId)
		if err != nil {
			return nil, err
		}
		//更新学习记录的投票数
		count, err := skill_learn_dao.VotedDao.CountByLearnUser(sessCtx, req.PointId, req.LearnUserId)
		if err != nil {
			return nil, err
		}
		err = skill_learn_dao.LearnRecordDao.UpdateVoteCount(sessCtx, req.PointId, req.LearnUserId, count)
		if err != nil {
			return nil, err
		}
		//更新排序值
		err = skill_learn_dao.PointLearnIndexDao.UpdateSortValue(sessCtx, req.PointId, req.LearnUserId, count)
		if err != nil {
			return nil, err
		}
		return &skill_learn_api.CancelVoteResponse{
			Code: skill_learn_api.CancelVoteResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*skill_learn_api.CancelVoteResponse), nil
}
