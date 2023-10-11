package project_cicd_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/project_cicd_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/cicd_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *ProjectCiCdApiImpl) CreateCredential(ctx context.Context, req *project_cicd_api.CreateCredentialRequest) (*project_cicd_api.CreateCredentialResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.CreateCredentialResponse{
			Code:   project_cicd_api.CreateCredentialResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.CreateCredentialResponse{
			Code:   project_cicd_api.CreateCredentialResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.CreateCredentialResponse{
			Code:   project_cicd_api.CreateCredentialResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_cicd_api.CreateCredentialResponse{
			Code:   project_cicd_api.CreateCredentialResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	credId := uuid.NewString()
	nowTime := time.Now().UnixNano() / 1e6

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		var keyCred *cicd_dao.KeyCredDbItem
		var passwordCred *cicd_dao.PasswordCredDbItem
		if req.CredentialType == project_cicd_api.CREDENTIAL_TYPE_CREDENTIAL_TYPE_KEY {
			reqCred := req.Cred.(*project_cicd_api.CreateCredentialRequest_KeyCred)
			keyCred = &cicd_dao.KeyCredDbItem{
				PrivateKey: reqCred.KeyCred.PrivateKey,
			}
		} else if req.CredentialType == project_cicd_api.CREDENTIAL_TYPE_CREDENTIAL_TYPE_PASSWORD {
			reqCred := req.Cred.(*project_cicd_api.CreateCredentialRequest_PasswordCred)
			passwordCred = &cicd_dao.PasswordCredDbItem{
				UserName: reqCred.PasswordCred.UserName,
				Password: reqCred.PasswordCred.Password,
			}
		}
		err = cicd_dao.CredDao.Insert(sessCtx, &cicd_dao.CredentialDbItem{
			CredentialId:   credId,
			ProjectId:      req.ProjectId,
			CredentialName: req.CredentialName,
			CredentialType: uint32(req.CredentialType),
			KeyCred:        keyCred,
			PasswordCred:   passwordCred,
			TimeStamp:      nowTime,
		})
		if err != nil {
			return nil, err
		}
		return &project_cicd_api.CreateCredentialResponse{
			Code:         project_cicd_api.CreateCredentialResponse_CODE_OK,
			CredentialId: credId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*project_cicd_api.CreateCredentialResponse), nil
}

func (apiImpl *ProjectCiCdApiImpl) ListCredential(ctx context.Context, req *project_cicd_api.ListCredentialRequest) (*project_cicd_api.ListCredentialResponse, error) {
	emptyList := []*project_cicd_api.SimpleCredential{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.ListCredentialResponse{
			Code:           project_cicd_api.ListCredentialResponse_CODE_WRONG_SESSION,
			ErrMsg:         "会话不存在",
			CredentialList: emptyList,
		}, nil
	}
	//检查权限
	_, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.ListCredentialResponse{
			Code:           project_cicd_api.ListCredentialResponse_CODE_NO_PROJECT,
			ErrMsg:         "项目不存在",
			CredentialList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.ListCredentialResponse{
			Code:           project_cicd_api.ListCredentialResponse_CODE_NO_PERMISSION,
			ErrMsg:         "没有权限",
			CredentialList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	credItemList, err := cicd_dao.CredDao.List(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	credList := []*project_cicd_api.SimpleCredential{}
	for _, credItem := range credItemList {
		credList = append(credList, credItem.ToSimpleCredential())
	}
	return &project_cicd_api.ListCredentialResponse{
		Code:           project_cicd_api.ListCredentialResponse_CODE_NO_PERMISSION,
		ErrMsg:         "没有权限",
		CredentialList: credList,
	}, nil
}

func (apiImpl *ProjectCiCdApiImpl) RemoveCredential(ctx context.Context, req *project_cicd_api.RemoveCredentialRequest) (*project_cicd_api.RemoveCredentialResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &project_cicd_api.RemoveCredentialResponse{
			Code:   project_cicd_api.RemoveCredentialResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &project_cicd_api.RemoveCredentialResponse{
			Code:   project_cicd_api.RemoveCredentialResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &project_cicd_api.RemoveCredentialResponse{
			Code:   project_cicd_api.RemoveCredentialResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}

	if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
		return &project_cicd_api.RemoveCredentialResponse{
			Code:   project_cicd_api.RemoveCredentialResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = cicd_dao.CredDao.Remove(sessCtx, req.ProjectId, req.CredentialId)
		if err != nil {
			return nil, err
		}
		return &project_cicd_api.RemoveCredentialResponse{
			Code: project_cicd_api.RemoveCredentialResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}

	return ret.(*project_cicd_api.RemoveCredentialResponse), nil
}
