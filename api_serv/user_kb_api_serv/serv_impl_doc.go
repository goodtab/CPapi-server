package user_kb_api_serv

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
	"jihulab.com/linksaas/proto-gen-go/user_kb_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/user_kb_dao"
)

func (apiImpl *UserKbApiImpl) CreateDoc(ctx context.Context, req *user_kb_api.CreateDocRequest) (*user_kb_api.CreateDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.CreateDocResponse{
			Code:   user_kb_api.CreateDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}

	exist, err := user_kb_dao.UserKbSpaceInfoDao.Exist(ctx, sessionItem.UserId, req.BasicInfo.SpaceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_kb_api.CreateDocResponse{
			Code:   user_kb_api.CreateDocResponse_CODE_NO_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}

	nowTime := time.Now().UnixNano() / 1e6
	docId := uuid.NewString()
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_kb_dao.DocIndexInfoDao.Insert(sessCtx, &user_kb_dao.DocIndexInfoDbItem{
			DocId:      docId,
			SpaceId:    req.BasicInfo.SpaceId,
			Title:      req.BasicInfo.Title,
			CreateTime: nowTime,
			UpdateTime: nowTime,
		})
		if err != nil {
			return nil, err
		}
		err = user_kb_dao.DocContentInfoDao.Insert(sessCtx, &user_kb_dao.DocContentInfoDbItem{
			DocId:   docId,
			Content: req.BasicInfo.Content,
		})
		if err != nil {
			return nil, err
		}
		count, err := user_kb_dao.DocIndexInfoDao.CountBySpace(sessCtx, req.BasicInfo.SpaceId)
		if err != nil {
			return nil, err
		}
		err = user_kb_dao.UserKbSpaceInfoDao.UpdateDocCount(sessCtx, sessionItem.UserId, req.BasicInfo.SpaceId, count)
		if err != nil {
			return nil, err
		}
		return &user_kb_api.CreateDocResponse{
			Code:  user_kb_api.CreateDocResponse_CODE_OK,
			DocId: docId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_kb_api.CreateDocResponse), nil
}

func (apiImpl *UserKbApiImpl) UpdateDoc(ctx context.Context, req *user_kb_api.UpdateDocRequest) (*user_kb_api.UpdateDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.UpdateDocResponse{
			Code:   user_kb_api.UpdateDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	exist, err := user_kb_dao.UserKbSpaceInfoDao.Exist(ctx, sessionItem.UserId, req.BasicInfo.SpaceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_kb_api.UpdateDocResponse{
			Code:   user_kb_api.UpdateDocResponse_CODE_NO_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	exist, err = user_kb_dao.DocIndexInfoDao.Exist(ctx, req.BasicInfo.SpaceId, req.DocId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_kb_api.UpdateDocResponse{
			Code:   user_kb_api.UpdateDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_kb_dao.DocIndexInfoDao.UpdateTitle(sessCtx, req.BasicInfo.SpaceId, req.DocId, req.BasicInfo.Title)
		if err != nil {
			return nil, err
		}
		err = user_kb_dao.DocContentInfoDao.UpdateContent(sessCtx, req.DocId, req.BasicInfo.Content)
		if err != nil {
			return nil, err
		}
		return &user_kb_api.UpdateDocResponse{
			Code: user_kb_api.UpdateDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_kb_api.UpdateDocResponse), nil
}

func (apiImpl *UserKbApiImpl) ListDocIndex(ctx context.Context, req *user_kb_api.ListDocIndexRequest) (*user_kb_api.ListDocIndexResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.ListDocIndexResponse{
			Code:     user_kb_api.ListDocIndexResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			InfoList: []*user_kb_api.DocIndexInfo{},
		}, nil
	}
	exist, err := user_kb_dao.UserKbSpaceInfoDao.Exist(ctx, sessionItem.UserId, req.SpaceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_kb_api.ListDocIndexResponse{
			Code:   user_kb_api.ListDocIndexResponse_CODE_NO_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	indexItemList, err := user_kb_dao.DocIndexInfoDao.List(ctx, req.SpaceId)
	if err != nil {
		return nil, err
	}

	infoList := []*user_kb_api.DocIndexInfo{}
	for _, indexItem := range indexItemList {
		info := indexItem.ToDocIndexInfo()
		info.OwnerUserId = sessionItem.UserId
		info.OwnerDisplayName = sessionItem.DisplayName
		infoList = append(infoList, info)
	}
	return &user_kb_api.ListDocIndexResponse{
		Code:     user_kb_api.ListDocIndexResponse_CODE_OK,
		InfoList: infoList,
	}, nil
}

func (apiImpl *UserKbApiImpl) GetDoc(ctx context.Context, req *user_kb_api.GetDocRequest) (*user_kb_api.GetDocResponse, error) {
	emptyDoc := &user_kb_api.DocInfo{
		BasicInfo: &user_kb_api.BasicDocInfo{},
	}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.GetDocResponse{
			Code:   user_kb_api.GetDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Info:   emptyDoc,
		}, nil
	}
	exist, err := user_kb_dao.UserKbSpaceInfoDao.Exist(ctx, sessionItem.UserId, req.SpaceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_kb_api.GetDocResponse{
			Code:   user_kb_api.GetDocResponse_CODE_NO_SPACE,
			ErrMsg: "文档空间不存在",
			Info:   emptyDoc,
		}, nil
	}
	indexItem, err := user_kb_dao.DocIndexInfoDao.Get(ctx, req.SpaceId, req.DocId)
	if err != nil {
		return &user_kb_api.GetDocResponse{
			Code:   user_kb_api.GetDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			Info:   emptyDoc,
		}, nil
	}
	contentItem, err := user_kb_dao.DocContentInfoDao.Get(ctx, req.DocId)
	if err != nil {
		return &user_kb_api.GetDocResponse{
			Code:   user_kb_api.GetDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
			Info:   emptyDoc,
		}, nil
	}
	return &user_kb_api.GetDocResponse{
		Code: user_kb_api.GetDocResponse_CODE_OK,
		Info: &user_kb_api.DocInfo{
			DocId: indexItem.DocId,
			BasicInfo: &user_kb_api.BasicDocInfo{
				SpaceId: indexItem.SpaceId,
				Title:   indexItem.Title,
				Content: contentItem.Content,
			},
			CreateTime:       indexItem.CreateTime,
			UpdateTime:       indexItem.UpdateTime,
			OwnerUserId:      sessionItem.UserId,
			OwnerDisplayName: sessionItem.DisplayName,
		},
	}, nil
}

func (apiImpl *UserKbApiImpl) RemoveDoc(ctx context.Context, req *user_kb_api.RemoveDocRequest) (*user_kb_api.RemoveDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.RemoveDocResponse{
			Code:   user_kb_api.RemoveDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	exist, err := user_kb_dao.UserKbSpaceInfoDao.Exist(ctx, sessionItem.UserId, req.SpaceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_kb_api.RemoveDocResponse{
			Code:   user_kb_api.RemoveDocResponse_CODE_NO_SPACE,
			ErrMsg: "文档空间不存在",
		}, nil
	}
	exist, err = user_kb_dao.DocIndexInfoDao.Exist(ctx, req.SpaceId, req.DocId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_kb_api.RemoveDocResponse{
			Code:   user_kb_api.RemoveDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_kb_dao.DocIndexInfoDao.Remove(sessCtx, req.SpaceId, req.DocId)
		if err != nil {
			return nil, err
		}
		err = user_kb_dao.DocContentInfoDao.Remove(sessCtx, req.DocId)
		if err != nil {
			return nil, err
		}
		count, err := user_kb_dao.DocIndexInfoDao.CountBySpace(sessCtx, req.SpaceId)
		if err != nil {
			return nil, err
		}
		err = user_kb_dao.UserKbSpaceInfoDao.UpdateDocCount(sessCtx, sessionItem.UserId, req.SpaceId, count)
		if err != nil {
			return nil, err
		}
		return &user_kb_api.RemoveDocResponse{
			Code: user_kb_api.RemoveDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_kb_api.RemoveDocResponse), nil
}

func (apiImpl *UserKbApiImpl) MoveDoc(ctx context.Context, req *user_kb_api.MoveDocRequest) (*user_kb_api.MoveDocResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &user_kb_api.MoveDocResponse{
			Code:   user_kb_api.MoveDocResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	fromSpaceItem, err := user_kb_dao.UserKbSpaceInfoDao.Get(ctx, sessionItem.UserId, req.FromSpaceId)
	if err != nil {
		return &user_kb_api.MoveDocResponse{
			Code:   user_kb_api.MoveDocResponse_CODE_NO_FROM_SPACE,
			ErrMsg: "源头文档空间不存在",
		}, nil
	}
	if fromSpaceItem.KbSpaceType == uint32(user_kb_api.KB_SPACE_TYPE_KB_SPACE_SECURE) {
		return &user_kb_api.MoveDocResponse{
			Code:   user_kb_api.MoveDocResponse_CODE_IN_SECURE_SPACE,
			ErrMsg: "源头文档空间是加密空间",
		}, nil
	}
	toSpaceItem, err := user_kb_dao.UserKbSpaceInfoDao.Get(ctx, sessionItem.UserId, req.ToSpaceId)
	if err != nil {
		return &user_kb_api.MoveDocResponse{
			Code:   user_kb_api.MoveDocResponse_CODE_NO_TO_SPACE,
			ErrMsg: "目标文档空间不存在",
		}, nil
	}
	if toSpaceItem.KbSpaceType == uint32(user_kb_api.KB_SPACE_TYPE_KB_SPACE_SECURE) {
		return &user_kb_api.MoveDocResponse{
			Code:   user_kb_api.MoveDocResponse_CODE_IN_SECURE_SPACE,
			ErrMsg: "目标文档空间是加密空间",
		}, nil
	}
	exist, err := user_kb_dao.DocIndexInfoDao.Exist(ctx, req.FromSpaceId, req.DocId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &user_kb_api.MoveDocResponse{
			Code:   user_kb_api.MoveDocResponse_CODE_NO_DOC,
			ErrMsg: "文档不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = user_kb_dao.DocIndexInfoDao.UpdateSpaceId(sessCtx, req.FromSpaceId, req.DocId, req.ToSpaceId)
		if err != nil {
			return nil, err
		}
		fromCount, err := user_kb_dao.DocIndexInfoDao.CountBySpace(sessCtx, req.FromSpaceId)
		if err != nil {
			return nil, err
		}
		err = user_kb_dao.UserKbSpaceInfoDao.UpdateDocCount(sessCtx, sessionItem.UserId, req.FromSpaceId, fromCount)
		if err != nil {
			return nil, err
		}
		toCount, err := user_kb_dao.DocIndexInfoDao.CountBySpace(sessCtx, req.ToSpaceId)
		if err != nil {
			return nil, err
		}
		err = user_kb_dao.UserKbSpaceInfoDao.UpdateDocCount(sessCtx, sessionItem.UserId, req.ToSpaceId, toCount)
		if err != nil {
			return nil, err
		}
		return &user_kb_api.MoveDocResponse{
			Code: user_kb_api.MoveDocResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*user_kb_api.MoveDocResponse), nil
}
