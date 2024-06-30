package user_resume_api_serv

import (
	"context"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/dao/org_dao"
	"atomgit.com/openlinksaas/api-server/dao/project_dao"
	"atomgit.com/openlinksaas/api-server/dao/user_dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"atomgit.com/openlinksaas/proto-gen-go.git/user_resume_api"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserResumeApiImpl struct {
	user_resume_api.UnimplementedUserResumeApiServer
}

func (apiImpl *UserResumeApiImpl) Set(ctx context.Context, req *user_resume_api.SetRequest) (*user_resume_api.SetResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_resume_api.SetResponse{
			Code:   user_resume_api.SetResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		basicInfo := user_dao.BasicInfoDbItem{
			TrueName:               req.ResumeInfo.BasicInfo.TrueName,
			TrueNameAccessScope:    int32(req.ResumeInfo.BasicInfo.TrueNameAccessScope),
			Gender:                 int32(req.ResumeInfo.BasicInfo.Gender),
			GenderAccessScope:      int32(req.ResumeInfo.BasicInfo.GenderAccessScope),
			Birthday:               req.ResumeInfo.BasicInfo.Birthday,
			HasBirthDay:            req.ResumeInfo.BasicInfo.HasBirthDay,
			BirthdayAccessScope:    int32(req.ResumeInfo.BasicInfo.BirthdayAccessScope),
			Province:               req.ResumeInfo.BasicInfo.Province,
			ProvinceAccessScope:    int32(req.ResumeInfo.BasicInfo.ProvinceAccessScope),
			City:                   req.ResumeInfo.BasicInfo.City,
			CityAccessScope:        int32(req.ResumeInfo.BasicInfo.CityAccessScope),
			MobilePhone:            req.ResumeInfo.BasicInfo.MobilePhone,
			MobilePhoneAccessScope: int32(req.ResumeInfo.BasicInfo.MobilePhoneAccessScope),
			Email:                  req.ResumeInfo.BasicInfo.Email,
			EmailAccessScope:       int32(req.ResumeInfo.BasicInfo.EmailAccessScope),
			SelfIntro:              req.ResumeInfo.BasicInfo.SelfIntro,
			SelfIntroAccessScope:   int32(req.ResumeInfo.BasicInfo.SelfIntroAccessScope),
		}
		workExpList := []user_dao.WorkExpDbItem{}
		for _, workExpItem := range req.ResumeInfo.WorkExpItemList {
			workExpList = append(workExpList, user_dao.WorkExpDbItem{
				AccessScope: int32(workExpItem.AccessScope),
				FromTime:    workExpItem.FromTime,
				HasFromTime: workExpItem.HasFromTime,
				ToTime:      workExpItem.ToTime,
				HasToTime:   workExpItem.HasToTime,
				Positon:     workExpItem.Positon,
				WorkDesc:    workExpItem.WorkDesc,
			})
		}
		eduExpList := []user_dao.EduExpDbItem{}
		for _, eduExpItem := range req.ResumeInfo.EduExpItemList {
			eduExpList = append(eduExpList, user_dao.EduExpDbItem{
				AccessScope: int32(eduExpItem.AccessScope),
				FromTime:    eduExpItem.FromTime,
				HasFromTime: eduExpItem.HasFromTime,
				ToTime:      eduExpItem.ToTime,
				HasToTime:   eduExpItem.HasToTime,
				SchoolName:  eduExpItem.SchoolName,
				MajorName:   eduExpItem.MajorName,
			})
		}
		err = user_dao.UserResumeDao.Set(sessCtx, &user_dao.UserResumeInfoDbItem{
			UserId:          sessionItem.UserId,
			BasicInfo:       basicInfo,
			WorkExpItemList: workExpList,
			EduExpItemList:  eduExpList,
		})
		if err != nil {
			return nil, err
		}
		return &user_resume_api.SetResponse{
			Code: user_resume_api.SetResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_resume_api.SetResponse), nil
}

func (apiImpl *UserResumeApiImpl) Get(ctx context.Context, req *user_resume_api.GetRequest) (*user_resume_api.GetResponse, error) {
	emptyInfo := &user_resume_api.UserResumeInfo{
		WorkExpItemList: []*user_resume_api.WorkExpItem{},
		EduExpItemList:  []*user_resume_api.EduExpItem{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_resume_api.GetResponse{
			Code:       user_resume_api.GetResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			ResumeInfo: emptyInfo,
		}, nil
	}
	resumeItem, err := user_dao.UserResumeDao.Get(ctx, sessionItem.UserId)
	if err != nil {
		return &user_resume_api.GetResponse{
			Code:       user_resume_api.GetResponse_CODE_OK,
			ResumeInfo: emptyInfo,
		}, nil
	}

	return &user_resume_api.GetResponse{
		Code:       user_resume_api.GetResponse_CODE_OK,
		ResumeInfo: resumeItem.ToUserResumeInfo(),
	}, nil
}

func (apiImpl *UserResumeApiImpl) GetFromProject(ctx context.Context, req *user_resume_api.GetFromProjectRequest) (*user_resume_api.GetFromProjectResponse, error) {
	emptyInfo := &user_resume_api.UserResumeInfo{
		WorkExpItemList: []*user_resume_api.WorkExpItem{},
		EduExpItemList:  []*user_resume_api.EduExpItem{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_resume_api.GetFromProjectResponse{
			Code:       user_resume_api.GetFromProjectResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			ResumeInfo: emptyInfo,
		}, nil
	}

	exist, err := project_dao.ProjectInfoDao.Exist(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_resume_api.GetFromProjectResponse{
			Code:       user_resume_api.GetFromProjectResponse_CODE_NO_PROJECT,
			ErrMsg:     "项目不存在",
			ResumeInfo: emptyInfo,
		}, nil
	}
	exist, err = project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, sessionItem.UserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_resume_api.GetFromProjectResponse{
			Code:       user_resume_api.GetFromProjectResponse_CODE_NO_PERMISSION,
			ErrMsg:     "没有权限",
			ResumeInfo: emptyInfo,
		}, nil
	}
	if sessionItem.UserId != req.MemberUserId {
		exist, err = project_dao.MemberInfoDao.Exist(ctx, req.ProjectId, req.MemberUserId)
		if err != nil {
			return nil, err
		}
		if !exist {
			return &user_resume_api.GetFromProjectResponse{
				Code:       user_resume_api.GetFromProjectResponse_CODE_NO_MEMBER,
				ErrMsg:     "项目成员不存在",
				ResumeInfo: emptyInfo,
			}, nil
		}
	}
	resumeItem, err := user_dao.UserResumeDao.Get(ctx, req.MemberUserId)
	if err != nil {
		return &user_resume_api.GetFromProjectResponse{
			Code:       user_resume_api.GetFromProjectResponse_CODE_OK,
			ResumeInfo: emptyInfo,
		}, nil
	}
	if sessionItem.UserId != req.MemberUserId { //非当前用户，调整数据
		if !(resumeItem.BasicInfo.TrueNameAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
			resumeItem.BasicInfo.TrueNameAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.TrueName = ""
		}
		if !(resumeItem.BasicInfo.GenderAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
			resumeItem.BasicInfo.GenderAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Gender = int32(user_resume_api.GENDER_TYPE_GENDER_TYPE_UNKNOWN)
		}
		if !(resumeItem.BasicInfo.BirthdayAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
			resumeItem.BasicInfo.BirthdayAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Birthday = 0
			resumeItem.BasicInfo.HasBirthDay = false
		}
		if !(resumeItem.BasicInfo.ProvinceAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
			resumeItem.BasicInfo.ProvinceAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Province = ""
		}
		if !(resumeItem.BasicInfo.CityAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
			resumeItem.BasicInfo.CityAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.City = ""
		}
		if !(resumeItem.BasicInfo.MobilePhoneAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
			resumeItem.BasicInfo.MobilePhoneAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.MobilePhone = ""
		}
		if !(resumeItem.BasicInfo.EmailAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
			resumeItem.BasicInfo.EmailAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Email = ""
		}
		if !(resumeItem.BasicInfo.SelfIntroAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
			resumeItem.BasicInfo.SelfIntroAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Email = ""
		}
		tmpWorkExpList := []user_dao.WorkExpDbItem{}
		for _, workExpItem := range resumeItem.WorkExpItemList {
			if workExpItem.AccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
				workExpItem.AccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL) {
				tmpWorkExpList = append(tmpWorkExpList, workExpItem)
			}
		}
		tmpEduExpList := []user_dao.EduExpDbItem{}
		for _, eduExpItem := range resumeItem.EduExpItemList {
			if eduExpItem.AccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_PROJECT) ||
				eduExpItem.AccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL) {
				tmpEduExpList = append(tmpEduExpList, eduExpItem)
			}
		}
		resumeItem.WorkExpItemList = tmpWorkExpList
		resumeItem.EduExpItemList = tmpEduExpList
	}
	return &user_resume_api.GetFromProjectResponse{
		Code:       user_resume_api.GetFromProjectResponse_CODE_OK,
		ResumeInfo: resumeItem.ToUserResumeInfo(),
	}, nil
}

func (apiImpl *UserResumeApiImpl) GetFromOrg(ctx context.Context, req *user_resume_api.GetFromOrgRequest) (*user_resume_api.GetFromOrgResponse, error) {
	emptyInfo := &user_resume_api.UserResumeInfo{
		WorkExpItemList: []*user_resume_api.WorkExpItem{},
		EduExpItemList:  []*user_resume_api.EduExpItem{},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_resume_api.GetFromOrgResponse{
			Code:       user_resume_api.GetFromOrgResponse_CODE_WRONG_SESSION,
			ErrMsg:     "会话不存在",
			ResumeInfo: emptyInfo,
		}, nil
	}
	orgItem, err := org_dao.OrgInfoDao.Get(ctx, req.OrgId)
	if err != nil {
		return &user_resume_api.GetFromOrgResponse{
			Code:       user_resume_api.GetFromOrgResponse_CODE_NO_ORG,
			ErrMsg:     "组织不存在",
			ResumeInfo: emptyInfo,
		}, nil
	}
	targetMemberItem, err := org_dao.MemberDao.Get(ctx, req.OrgId, req.MemberUserId)
	if err != nil {
		return &user_resume_api.GetFromOrgResponse{
			Code:       user_resume_api.GetFromOrgResponse_CODE_NO_MEMBER,
			ErrMsg:     "团队成员不存在",
			ResumeInfo: emptyInfo,
		}, nil
	}
	if orgItem.OwnerUserId != sessionItem.UserId {
		curMemberItem, err := org_dao.MemberDao.Get(ctx, req.OrgId, sessionItem.UserId)
		if err != nil {
			return &user_resume_api.GetFromOrgResponse{
				Code:       user_resume_api.GetFromOrgResponse_CODE_NO_PERMISSION,
				ErrMsg:     "没有权限",
				ResumeInfo: emptyInfo,
			}, nil
		}

		ok, err := utils.CheckIncludeDepartMent(ctx, req.OrgId, targetMemberItem.ParentDepartMentId, curMemberItem.ParentDepartMentId)
		if err != nil {
			return nil, err
		}
		if !ok {
			return &user_resume_api.GetFromOrgResponse{
				Code:       user_resume_api.GetFromOrgResponse_CODE_NO_PERMISSION,
				ErrMsg:     "没有权限",
				ResumeInfo: emptyInfo,
			}, nil
		}
	}

	resumeItem, err := user_dao.UserResumeDao.Get(ctx, req.MemberUserId)
	if err != nil {
		return &user_resume_api.GetFromOrgResponse{
			Code:       user_resume_api.GetFromOrgResponse_CODE_OK,
			ResumeInfo: emptyInfo,
		}, nil
	}
	if sessionItem.UserId != req.MemberUserId { //非当前用户，调整数据
		if !(resumeItem.BasicInfo.TrueNameAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
			resumeItem.BasicInfo.TrueNameAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.TrueName = ""
		}
		if !(resumeItem.BasicInfo.GenderAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
			resumeItem.BasicInfo.GenderAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Gender = int32(user_resume_api.GENDER_TYPE_GENDER_TYPE_UNKNOWN)
		}
		if !(resumeItem.BasicInfo.BirthdayAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
			resumeItem.BasicInfo.BirthdayAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Birthday = 0
			resumeItem.BasicInfo.HasBirthDay = false
		}
		if !(resumeItem.BasicInfo.ProvinceAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
			resumeItem.BasicInfo.ProvinceAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Province = ""
		}
		if !(resumeItem.BasicInfo.CityAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
			resumeItem.BasicInfo.CityAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.City = ""
		}
		if !(resumeItem.BasicInfo.MobilePhoneAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
			resumeItem.BasicInfo.MobilePhoneAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.MobilePhone = ""
		}
		if !(resumeItem.BasicInfo.EmailAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
			resumeItem.BasicInfo.EmailAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Email = ""
		}
		if !(resumeItem.BasicInfo.SelfIntroAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
			resumeItem.BasicInfo.SelfIntroAccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL)) {
			resumeItem.BasicInfo.Email = ""
		}
		tmpWorkExpList := []user_dao.WorkExpDbItem{}
		for _, workExpItem := range resumeItem.WorkExpItemList {
			if workExpItem.AccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
				workExpItem.AccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL) {
				tmpWorkExpList = append(tmpWorkExpList, workExpItem)
			}
		}
		tmpEduExpList := []user_dao.EduExpDbItem{}
		for _, eduExpItem := range resumeItem.EduExpItemList {
			if eduExpItem.AccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ORG) ||
				eduExpItem.AccessScope == int32(user_resume_api.ACCESS_SCOPE_ACCESS_SCOPE_ALL) {
				tmpEduExpList = append(tmpEduExpList, eduExpItem)
			}
		}
		resumeItem.WorkExpItemList = tmpWorkExpList
		resumeItem.EduExpItemList = tmpEduExpList
	}
	return &user_resume_api.GetFromOrgResponse{
		Code:       user_resume_api.GetFromOrgResponse_CODE_OK,
		ResumeInfo: resumeItem.ToUserResumeInfo(),
	}, nil
}
