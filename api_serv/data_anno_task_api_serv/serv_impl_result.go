package data_anno_task_api_serv

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/proto"
	"jihulab.com/linksaas/proto-gen-go/data_anno_task_api"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/dao/data_anno_dao"
	"jihulab.com/linksaas/server/api-server/utils"
)

func (apiImpl *DataAnnoTaskApiImpl) SetResult(ctx context.Context, req *data_anno_task_api.SetResultRequest) (*data_anno_task_api.SetResultResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &data_anno_task_api.SetResultResponse{
			Code:   data_anno_task_api.SetResultResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &data_anno_task_api.SetResultResponse{
			Code:   data_anno_task_api.SetResultResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &data_anno_task_api.SetResultResponse{
			Code:   data_anno_task_api.SetResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &data_anno_task_api.SetResultResponse{
			Code:   data_anno_task_api.SetResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if sessionItem.UserId != req.Result.MemberUserId {
		if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
			return &data_anno_task_api.SetResultResponse{
				Code:   data_anno_task_api.SetResultResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}
	//检查标注项目是否存在
	exist, err := data_anno_dao.AnnoProjectDao.Exist(ctx, req.ProjectId, req.Result.AnnoProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &data_anno_task_api.SetResultResponse{
			Code:   data_anno_task_api.SetResultResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
		}, nil
	}
	//检查标注用户是否存在
	exist, err = data_anno_dao.AnnoMemberDao.Exist(ctx, req.Result.AnnoProjectId, req.Result.MemberUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &data_anno_task_api.SetResultResponse{
			Code:   data_anno_task_api.SetResultResponse_CODE_NO_MEMBER,
			ErrMsg: "标注成员不存在",
		}, nil
	}
	//检查标注任务是否存在
	exist, err = data_anno_dao.AnnoTaskDao.Exist(ctx, req.Result.AnnoProjectId, req.Result.MemberUserId, req.Result.ResourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &data_anno_task_api.SetResultResponse{
			Code:   data_anno_task_api.SetResultResponse_CODE_NO_TASK,
			ErrMsg: "标注任务不存在",
		}, nil
	}

	resultData, err := proto.Marshal(req.Result)
	if err != nil {
		return nil, err
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		exist, err = data_anno_dao.AnnoResultDao.Exist(sessCtx, req.Result.AnnoProjectId, req.Result.MemberUserId, req.Result.ResourceId)
		if err != nil {
			return nil, err
		}
		if exist {
			err = data_anno_dao.AnnoResultDao.Update(sessCtx, req.Result.AnnoProjectId, req.Result.MemberUserId, req.Result.ResourceId, resultData)
			if err != nil {
				return nil, err
			}
		} else {
			err = data_anno_dao.AnnoResultDao.Insert(sessCtx, &data_anno_dao.AnnoResultDbItem{
				AnnoProjectId: req.Result.AnnoProjectId,
				MemberUserId:  req.Result.MemberUserId,
				ResourceId:    req.Result.ResourceId,
				ResultType:    uint32(req.Result.ResultType),
				ResultData:    resultData,
			})
			if err != nil {
				return nil, err
			}
		}
		return &data_anno_task_api.SetResultResponse{
			Code: data_anno_task_api.SetResultResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*data_anno_task_api.SetResultResponse), nil
}

func (apiImpl *DataAnnoTaskApiImpl) SetResultState(ctx context.Context, req *data_anno_task_api.SetResultStateRequest) (*data_anno_task_api.SetResultStateResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &data_anno_task_api.SetResultStateResponse{
			Code:   data_anno_task_api.SetResultStateResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	if req.MemberUserId == "" {
		req.MemberUserId = sessionItem.UserId
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &data_anno_task_api.SetResultStateResponse{
			Code:   data_anno_task_api.SetResultStateResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
		}, nil
	} else if err == utils.ErrNoRole {
		return &data_anno_task_api.SetResultStateResponse{
			Code:   data_anno_task_api.SetResultStateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &data_anno_task_api.SetResultStateResponse{
			Code:   data_anno_task_api.SetResultStateResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}

	if sessionItem.UserId != req.MemberUserId {
		if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
			return &data_anno_task_api.SetResultStateResponse{
				Code:   data_anno_task_api.SetResultStateResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}
	//检查标注项目是否存在
	exist, err := data_anno_dao.AnnoProjectDao.Exist(ctx, req.ProjectId, req.AnnoProjectId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &data_anno_task_api.SetResultStateResponse{
			Code:   data_anno_task_api.SetResultStateResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
		}, nil
	}
	//检查标注用户是否存在
	exist, err = data_anno_dao.AnnoMemberDao.Exist(ctx, req.AnnoProjectId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &data_anno_task_api.SetResultStateResponse{
			Code:   data_anno_task_api.SetResultStateResponse_CODE_NO_MEMBER,
			ErrMsg: "标注成员不存在",
		}, nil
	}
	//检查标注任务是否存在
	exist, err = data_anno_dao.AnnoTaskDao.Exist(ctx, req.AnnoProjectId, req.MemberUserId, req.ResourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &data_anno_task_api.SetResultStateResponse{
			Code:   data_anno_task_api.SetResultStateResponse_CODE_NO_TASK,
			ErrMsg: "标注任务不存在",
		}, nil
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)

	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = data_anno_dao.AnnoResultDao.UpdateDone(sessCtx, req.AnnoProjectId, req.MemberUserId, req.ResourceId, req.Done)
		if err != nil {
			return nil, err
		}
		return &data_anno_task_api.SetResultStateResponse{
			Code: data_anno_task_api.SetResultStateResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*data_anno_task_api.SetResultStateResponse), nil
}

func (apiImpl *DataAnnoTaskApiImpl) GetResult(ctx context.Context, req *data_anno_task_api.GetResultRequest) (*data_anno_task_api.GetResultResponse, error) {
	emptyResult := &data_anno_task_api.AnnoResult{
		BaseInfo: &data_anno_task_api.BaseAnnoResult{
			ResultType:    data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_AUDIO_TRANS,
			AnnoProjectId: req.AnnoProjectId,
			MemberUserId:  req.MemberUserId,
			ResourceId:    req.ResourceId,
			Result:        &data_anno_task_api.BaseAnnoResult_AudioTrans{},
		},
	}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &data_anno_task_api.GetResultResponse{
			Code:   data_anno_task_api.GetResultResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
			Result: emptyResult,
		}, nil
	}
	if req.MemberUserId == "" {
		req.MemberUserId = sessionItem.UserId
	}
	//检查权限
	projectItem, _, roleItem, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &data_anno_task_api.GetResultResponse{
			Code:   data_anno_task_api.GetResultResponse_CODE_NO_PROJECT,
			ErrMsg: "项目不存在",
			Result: emptyResult,
		}, nil
	} else if err == utils.ErrNoRole {
		return &data_anno_task_api.GetResultResponse{
			Code:   data_anno_task_api.GetResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Result: emptyResult,
		}, nil
	} else if err != nil {
		return nil, err
	}
	if projectItem.Closed {
		return &data_anno_task_api.GetResultResponse{
			Code:   data_anno_task_api.GetResultResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
			Result: emptyResult,
		}, nil
	}

	if sessionItem.UserId != req.MemberUserId {
		if !(projectItem.OwnerUserId == sessionItem.UserId || roleItem.BasicInfo.Admin) {
			return &data_anno_task_api.GetResultResponse{
				Code:   data_anno_task_api.GetResultResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
				Result: emptyResult,
			}, nil
		}
	}
	//检查标注项目是否存在
	annoProjectItem, err := data_anno_dao.AnnoProjectDao.Get(ctx, req.ProjectId, req.AnnoProjectId)
	if err != nil {
		return &data_anno_task_api.GetResultResponse{
			Code:   data_anno_task_api.GetResultResponse_CODE_NO_ANNO_PROJECT,
			ErrMsg: "标注项目不存在",
			Result: emptyResult,
		}, nil
	}
	//检查标注用户是否存在
	exist, err := data_anno_dao.AnnoMemberDao.Exist(ctx, req.AnnoProjectId, req.MemberUserId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &data_anno_task_api.GetResultResponse{
			Code:   data_anno_task_api.GetResultResponse_CODE_NO_MEMBER,
			ErrMsg: "标注成员不存在",
			Result: emptyResult,
		}, nil
	}
	//检查标注任务是否存在
	exist, err = data_anno_dao.AnnoTaskDao.Exist(ctx, req.AnnoProjectId, req.MemberUserId, req.ResourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		return &data_anno_task_api.GetResultResponse{
			Code:   data_anno_task_api.GetResultResponse_CODE_NO_TASK,
			ErrMsg: "标注任务不存在",
			Result: emptyResult,
		}, nil
	}
	//检查结果是否存在
	exist, err = data_anno_dao.AnnoResultDao.Exist(ctx, req.AnnoProjectId, req.MemberUserId, req.ResourceId)
	if err != nil {
		return nil, err
	}
	if !exist {
		annoType := data_anno_task_api.ANNO_RESULT_TYPE(annoProjectItem.BaseInfo.AnnoType)
		result := &data_anno_task_api.AnnoResult{
			BaseInfo: &data_anno_task_api.BaseAnnoResult{
				ResultType:    data_anno_task_api.ANNO_RESULT_TYPE(annoProjectItem.BaseInfo.AnnoType), //任务类型和结果类型一一对应
				AnnoProjectId: req.AnnoProjectId,
				MemberUserId:  req.MemberUserId,
				ResourceId:    req.ResourceId,
			},
		}
		if annoType == data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_AUDIO_ENTITY_IDENTI {
			result.BaseInfo.Result = &data_anno_task_api.BaseAnnoResult_AudioEntityIdenti{
				AudioEntityIdenti: &data_anno_task_api.AudioEntityIdentiResult{
					AudioEntityList: []*data_anno_task_api.AudioEntity{},
				},
			}
		} else if annoType == data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_AUDIO_TRANS {
			result.BaseInfo.Result = &data_anno_task_api.BaseAnnoResult_AudioTrans{}
		} else if annoType == data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_IMAGE_CLASSIFI {
			result.BaseInfo.Result = &data_anno_task_api.BaseAnnoResult_ImageClassifi{}
		} else if annoType == data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_IMAGE_LANDMARK {
			result.BaseInfo.Result = &data_anno_task_api.BaseAnnoResult_ImageLandmark{
				ImageLandmark: &data_anno_task_api.ImageLandmarkResult{
					LandMarkList: []*data_anno_task_api.LandMark{},
				},
			}
		} else if annoType == data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_IMAGE_PIXEL_SEG {
			result.BaseInfo.Result = &data_anno_task_api.BaseAnnoResult_ImagePixelSeg{
				ImagePixelSeg: &data_anno_task_api.ImagePixelSegResult{
					RectList:    []*data_anno_task_api.ShapeRect{},
					PointList:   []*data_anno_task_api.ShapePoint{},
					PolygonList: []*data_anno_task_api.ShapePolygon{},
				},
			}
		} else if annoType == data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_IMAGE_SEG {
			result.BaseInfo.Result = &data_anno_task_api.BaseAnnoResult_ImageSeg{
				ImageSeg: &data_anno_task_api.ImageSegResult{
					RectList:    []*data_anno_task_api.ShapeRect{},
					PointList:   []*data_anno_task_api.ShapePoint{},
					PolygonList: []*data_anno_task_api.ShapePolygon{},
				},
			}
		} else if annoType == data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_TEXT_CLASSIFI {
			result.BaseInfo.Result = &data_anno_task_api.BaseAnnoResult_TextClassifi{}
		} else if annoType == data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_TEXT_ENTITY_REC {
			result.BaseInfo.Result = &data_anno_task_api.BaseAnnoResult_TextEntityRec{
				TextEntityRec: &data_anno_task_api.TextEntityRecResult{
					EntityList: []*data_anno_task_api.TextEntity{},
				},
			}
		} else if annoType == data_anno_task_api.ANNO_RESULT_TYPE_ANNO_RESULT_TEXT_ENTITY_REL {
			result.BaseInfo.Result = &data_anno_task_api.BaseAnnoResult_TextEntityRel{
				TextEntityRel: &data_anno_task_api.TextEntityRelResult{
					EntityList: []*data_anno_task_api.TextEntity{},
					RelList:    []*data_anno_task_api.TextEntityRel{},
				},
			}
		}
		return &data_anno_task_api.GetResultResponse{
			Code:   data_anno_task_api.GetResultResponse_CODE_OK,
			Result: result,
		}, nil
	} else {
		resultItem, err := data_anno_dao.AnnoResultDao.Get(ctx, req.AnnoProjectId, req.MemberUserId, req.ResourceId)
		if err != nil {
			return nil, err
		}
		result, err := resultItem.ToAnnoResult()
		if err != nil {
			return nil, err
		}
		return &data_anno_task_api.GetResultResponse{
			Code:   data_anno_task_api.GetResultResponse_CODE_OK,
			Result: result,
		}, nil
	}
}
