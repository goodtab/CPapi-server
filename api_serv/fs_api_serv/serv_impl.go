//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package fs_api_serv

import (
	"context"
	"fmt"
	"io"
	"time"

	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/dao/fs_dao"
	"atomgit.com/openlinksaas-org/api-server/utils"
	"atomgit.com/openlinksaas-org/extension-proto-gen-go.git/extension_fs_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/fs_api"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

type FsApiImpl struct {
	fs_api.UnimplementedFsApiServer
	fsPermCheck *_FsPermCheck
	remoteAddr  string
}

func NewProjectFsApiImpl(remoteAddr string) *FsApiImpl {
	return &FsApiImpl{remoteAddr: remoteAddr, fsPermCheck: &_FsPermCheck{}}
}

func (apiImpl *FsApiImpl) convertFsId(ctx context.Context, fsId string) (string, error) {
	if fsId == "globalAppStore" {
		return fs_dao.GlobalFsDao.GetAppStoreFs(ctx)
	} else if fsId == "globalWidgetStore" {
		return fs_dao.GlobalFsDao.GetWidgetStoreFs(ctx)
	} else if fsId == "globalDockerTemplate" {
		return fs_dao.GlobalFsDao.GetDockerTemplateFs(ctx)
	} else if fsId == "globalSwStore" {
		return fs_dao.GlobalFsDao.GetSwStoreFs(ctx)
	}
	return fsId, nil
}

func (apiImpl *FsApiImpl) StatFile(ctx context.Context, req *fs_api.StatFileRequest) (*fs_api.StatFileResponse, error) {
	emptyFileInfo := &fs_api.FileInfo{}

	fsId, err := apiImpl.convertFsId(ctx, req.FsId)
	if err != nil {
		return nil, err
	}
	_, adminOk := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	var userId = ""
	if !adminOk && fsId == req.FsId {
		sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
		if !ok {
			return &fs_api.StatFileResponse{
				Code:     fs_api.StatFileResponse_CODE_WRONG_SESSION,
				ErrMsg:   "会话不存在",
				FileInfo: emptyFileInfo,
			}, nil
		}
		userId = sessionItem.UserId
	}

	fsItem, err := fs_dao.FsInfoDao.Get(ctx, fsId)
	if err != nil {
		return &fs_api.StatFileResponse{
			Code:     fs_api.StatFileResponse_CODE_NO_FS,
			ErrMsg:   "文件存储不存在",
			FileInfo: emptyFileInfo,
		}, nil
	}
	fileItem, err := fs_dao.FsFileDao.Get(ctx, fsId, req.FileId)
	if err != nil {
		return &fs_api.StatFileResponse{
			Code:     fs_api.StatFileResponse_CODE_NO_FILE,
			ErrMsg:   "文件不存在",
			FileInfo: emptyFileInfo,
		}, nil
	}
	if !adminOk && fsId == req.FsId {
		allow, err := apiImpl.fsPermCheck.CheckAllowRead(ctx, userId, fsItem, fileItem)
		if err != nil {
			return nil, err
		}
		if !allow {
			return &fs_api.StatFileResponse{
				Code:     fs_api.StatFileResponse_CODE_NO_PERMISSION,
				ErrMsg:   "没有权限",
				FileInfo: emptyFileInfo,
			}, nil
		}
	}

	return &fs_api.StatFileResponse{
		Code:     fs_api.StatFileResponse_CODE_OK,
		FileInfo: fileItem.ToFileInfo(),
	}, nil
}

func (apiImpl *FsApiImpl) ReadFile(req *fs_api.ReadFileRequest, s fs_api.FsApi_ReadFileServer) error {
	ctx := s.Context()

	fsId, err := apiImpl.convertFsId(ctx, req.FsId)
	if err != nil {
		return err
	}

	_, adminOk := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	var userId = ""
	if !adminOk && fsId == req.FsId {
		sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
		if !ok {
			return s.Send(&fs_api.ReadFileResponse{
				Code:   fs_api.ReadFileResponse_CODE_WRONG_SESSION,
				ErrMsg: "会话不存在",
			})
		}
		userId = sessionItem.UserId
	}

	fsItem, err := fs_dao.FsInfoDao.Get(ctx, fsId)
	if err != nil {
		return s.Send(&fs_api.ReadFileResponse{
			Code:   fs_api.ReadFileResponse_CODE_NO_FS,
			ErrMsg: "文件存储不存在",
			Data:   []byte{},
		})
	}
	fileItem, err := fs_dao.FsFileDao.Get(ctx, fsId, req.FileId)
	if err != nil {
		return s.Send(&fs_api.ReadFileResponse{
			Code:   fs_api.ReadFileResponse_CODE_NO_FILE,
			ErrMsg: "文件不存在",
			Data:   []byte{},
		})
	}
	if !adminOk && fsId == req.FsId {
		allow, err := apiImpl.fsPermCheck.CheckAllowRead(ctx, userId, fsItem, fileItem)
		if err != nil {
			return err
		}
		if !allow {
			return s.Send(&fs_api.ReadFileResponse{
				Code:   fs_api.ReadFileResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
				Data:   []byte{},
			})
		}
	}
	if apiImpl.remoteAddr == "" {
		return s.Send(&fs_api.ReadFileResponse{
			Code:   fs_api.ReadFileResponse_CODE_NO_STORAGE_SERVER,
			ErrMsg: "未配置存储服务",
			Data:   []byte{},
		})
	}
	conn, err := utils.ConnGrpc(apiImpl.remoteAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := extension_fs_api.NewExtensionFsApiClient(conn)
	rs, err := client.ReadFile(ctx, &extension_fs_api.ReadFileRequest{
		FsId:   fileItem.FsId,
		FileId: fileItem.FileId,
	})
	if err != nil {
		return err
	}
	for {
		res, err := rs.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		s.Send(&fs_api.ReadFileResponse{
			Code: fs_api.ReadFileResponse_CODE_OK,
			Data: res.Data,
		})
	}
	return nil
}

func (apiImpl *FsApiImpl) WriteFile(s fs_api.FsApi_WriteFileServer) error {
	ctx := s.Context()

	fsId := ""
	fileName := ""
	fileId := uuid.NewString()
	var fileSize uint32
	createUserId := ""

	if apiImpl.remoteAddr == "" {
		return s.SendAndClose(&fs_api.WriteFileResponse{
			Code:   fs_api.WriteFileResponse_CODE_NO_STORAGE_SERVER,
			ErrMsg: "未配置存储服务",
		})
	}
	conn, err := utils.ConnGrpc(apiImpl.remoteAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := extension_fs_api.NewExtensionFsApiClient(conn)
	rs, err := client.WriteFile(s.Context())
	if err != nil {
		return err
	}
	for {
		req, err := s.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		// lastReq = req
		if createUserId == "" { //first req
			_, adminOk := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
			var userId = "__ADMIN__"
			if !adminOk {
				sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
				if !ok {
					return s.SendAndClose(&fs_api.WriteFileResponse{
						Code:   fs_api.WriteFileResponse_CODE_WRONG_SESSION,
						ErrMsg: "会话不存在",
					})
				}
				userId = sessionItem.UserId
			}
			fsId, err = apiImpl.convertFsId(ctx, req.FsId)
			if err != nil {
				return err
			}
			fileName = req.FileName
			fsItem, err := fs_dao.FsInfoDao.Get(ctx, fsId)
			if err != nil {
				return s.SendAndClose(&fs_api.WriteFileResponse{
					Code:   fs_api.WriteFileResponse_CODE_NO_FS,
					ErrMsg: "文件存储不存在",
				})
			}
			if !adminOk {
				allow, err := apiImpl.fsPermCheck.CheckAllowWrite(ctx, userId, fsItem)
				if err != nil {
					return err
				}
				if !allow {
					return s.SendAndClose(&fs_api.WriteFileResponse{
						Code:   fs_api.WriteFileResponse_CODE_NO_PERMISSION,
						ErrMsg: "没有权限",
					})
				}
			}
			createUserId = userId
		}
		err = rs.Send(&extension_fs_api.WriteFileRequest{
			FsId:   fsId,
			FileId: fileId,
			Data:   req.Data,
		})
		if err != nil {
			return err
		}
		fileSize += uint32(len(req.Data))
	}
	_, err = rs.CloseAndRecv()
	if err != nil {
		return err
	}

	//写入数据库
	err = apiImpl.AddFileInDb(ctx, fsId, fileId, fileName, fileSize, createUserId)
	if err != nil {
		return err
	}
	return s.SendAndClose(&fs_api.WriteFileResponse{
		Code:   fs_api.WriteFileResponse_CODE_OK,
		FileId: fileId,
	})
}

func (apiImpl *FsApiImpl) AddFileInDb(ctx context.Context, fsId, fileId, fileName string, fileSize uint32, createUserId string) error {
	//更新数据库
	dbSess, err := dao.StartSession()
	if err != nil {
		return err
	}
	defer dao.EndSession(dbSess)
	_, err = dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := fs_dao.FsFileDao.Insert(sessCtx, &fs_dao.FileInfoDbItem{
			FileId:       fileId,
			FileName:     fileName,
			FsId:         fsId,
			FileSize:     fileSize,
			CreateTime:   time.Now().UnixNano() / 1e6,
			CreateUserId: createUserId,
			OwnerType:    int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_NONE),
			OwnerId:      "",
		})
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		err = fs_dao.FsInfoDao.IncStatus(sessCtx, fsId, 1, int64(fileSize))
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		return nil, nil
	})
	return err
}

func (apiImpl *FsApiImpl) SetFileOwner(ctx context.Context, req *fs_api.SetFileOwnerRequest) (*fs_api.SetFileOwnerResponse, error) {
	fsId, err := apiImpl.convertFsId(ctx, req.FsId)
	if err != nil {
		return nil, err
	}
	_, adminOk := dao.CacheDao.GetAdminSession(ctx, req.SessionId)
	var userId = ""
	if !adminOk {
		sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
		if !ok {
			return &fs_api.SetFileOwnerResponse{
				Code:   fs_api.SetFileOwnerResponse_CODE_WRONG_SESSION,
				ErrMsg: "会话不存在",
			}, nil
		}
		userId = sessionItem.UserId
	}

	fsItem, err := fs_dao.FsInfoDao.Get(ctx, fsId)
	if err != nil {
		return &fs_api.SetFileOwnerResponse{
			Code:   fs_api.SetFileOwnerResponse_CODE_NO_FS,
			ErrMsg: "文件存储不存在",
		}, nil
	}
	fileItem, err := fs_dao.FsFileDao.Get(ctx, fsId, req.FileId)
	if err != nil {
		return &fs_api.SetFileOwnerResponse{
			Code:   fs_api.SetFileOwnerResponse_CODE_NO_FILE,
			ErrMsg: "文件不存在",
		}, nil
	}
	if !adminOk {
		allow, err := apiImpl.fsPermCheck.CheckAllowSetOwner(ctx, userId, fsItem, fileItem, req.OwnerType, req.OwnerId)
		if err != nil {
			return nil, err
		}
		if !allow {
			return &fs_api.SetFileOwnerResponse{
				Code:   fs_api.SetFileOwnerResponse_CODE_NO_PERMISSION,
				ErrMsg: "没有权限",
			}, nil
		}
	}

	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err = fs_dao.FsFileDao.SetOwner(sessCtx, fsId, req.FileId, int32(req.OwnerType), req.OwnerId)
		if err != nil {
			return nil, err
		}
		return &fs_api.SetFileOwnerResponse{
			Code: fs_api.SetFileOwnerResponse_CODE_OK,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*fs_api.SetFileOwnerResponse), nil
}

func (apiImpl *FsApiImpl) CopyFile(ctx context.Context, req *fs_api.CopyFileRequest) (*fs_api.CopyFileResponse, error) {
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &fs_api.CopyFileResponse{
			Code:   fs_api.CopyFileResponse_CODE_WRONG_SESSION,
			ErrMsg: "会话不存在",
		}, nil
	}
	fromFsItem, err := fs_dao.FsInfoDao.Get(ctx, req.FromFsId)
	if err != nil {
		return &fs_api.CopyFileResponse{
			Code:   fs_api.CopyFileResponse_CODE_NO_FROM_FS,
			ErrMsg: "文件存储不存在",
		}, nil
	}
	fromFileItem, err := fs_dao.FsFileDao.Get(ctx, req.FromFsId, req.FromFileId)
	if err != nil {
		return &fs_api.CopyFileResponse{
			Code:   fs_api.CopyFileResponse_CODE_NO_FROM_FILE,
			ErrMsg: "文件不存在",
		}, nil
	}
	allow, err := apiImpl.fsPermCheck.CheckAllowRead(ctx, sessionItem.UserId, fromFsItem, fromFileItem)
	if err != nil {
		return nil, err
	}
	if !allow {
		return &fs_api.CopyFileResponse{
			Code:   fs_api.CopyFileResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	toFsItem, err := fs_dao.FsInfoDao.Get(ctx, req.ToFsId)
	if err != nil {
		return &fs_api.CopyFileResponse{
			Code:   fs_api.CopyFileResponse_CODE_NO_FROM_FS,
			ErrMsg: "文件存储不存在",
		}, nil
	}
	allow, err = apiImpl.fsPermCheck.CheckAllowWrite(ctx, sessionItem.UserId, toFsItem)
	if err != nil {
		return nil, err
	}
	if !allow {
		return &fs_api.CopyFileResponse{
			Code:   fs_api.CopyFileResponse_CODE_NO_PERMISSION,
			ErrMsg: "没有权限",
		}, nil
	}
	toFileId := uuid.NewString()

	if apiImpl.remoteAddr == "" {
		return &fs_api.CopyFileResponse{
			Code:   fs_api.CopyFileResponse_CODE_NO_STORAGE_SERVER,
			ErrMsg: "未配置存储服务",
		}, nil
	}
	conn, err := utils.ConnGrpc(apiImpl.remoteAddr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := extension_fs_api.NewExtensionFsApiClient(conn)

	_, err = client.CopyFile(ctx, &extension_fs_api.CopyFileRequest{
		FromFsId:   req.FromFsId,
		FromFileId: req.FromFileId,
		ToFsId:     req.ToFsId,
		ToFileId:   toFileId,
	})
	if err != nil {
		return nil, err
	}

	//更新数据库
	dbSess, err := dao.StartSession()
	if err != nil {
		return nil, err
	}
	defer dao.EndSession(dbSess)
	ret, err := dbSess.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		err := fs_dao.FsFileDao.Insert(sessCtx, &fs_dao.FileInfoDbItem{
			FileId:       toFileId,
			FileName:     fromFileItem.FileName,
			FsId:         req.ToFsId,
			FileSize:     fromFileItem.FileSize,
			CreateTime:   time.Now().UnixNano() / 1e6,
			CreateUserId: sessionItem.UserId,
			OwnerType:    int32(fs_api.FILE_OWNER_TYPE_FILE_OWNER_TYPE_NONE),
			OwnerId:      "",
		})
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		err = fs_dao.FsInfoDao.IncStatus(sessCtx, req.ToFsId, 1, int64(fromFileItem.FileSize))
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		return &fs_api.CopyFileResponse{
			Code:     fs_api.CopyFileResponse_CODE_OK,
			ToFileId: toFileId,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return ret.(*fs_api.CopyFileResponse), nil
}

func (apiImpl *FsApiImpl) GetFsStatus(ctx context.Context, req *fs_api.GetFsStatusRequest) (*fs_api.GetFsStatusResponse, error) {
	fsId, err := apiImpl.convertFsId(ctx, req.FsId)
	if err != nil {
		return nil, err
	}
	emptyFsStatus := &fs_api.FsStatus{}
	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &fs_api.GetFsStatusResponse{
			Code:     fs_api.GetFsStatusResponse_CODE_WRONG_SESSION,
			ErrMsg:   "会话不存在",
			FsStatus: emptyFsStatus,
		}, nil
	}
	fsItem, err := fs_dao.FsInfoDao.Get(ctx, fsId)
	if err != nil {
		return &fs_api.GetFsStatusResponse{
			Code:     fs_api.GetFsStatusResponse_CODE_NO_FS,
			ErrMsg:   "文件存储不存在",
			FsStatus: emptyFsStatus,
		}, nil
	}
	allow, err := apiImpl.fsPermCheck.CheckAllowStatFs(ctx, sessionItem.UserId, fsItem)
	if err != nil {
		return nil, err
	}
	if !allow {
		return &fs_api.GetFsStatusResponse{
			Code:     fs_api.GetFsStatusResponse_CODE_NO_PERMISSION,
			ErrMsg:   "没有权限",
			FsStatus: emptyFsStatus,
		}, nil
	}
	return &fs_api.GetFsStatusResponse{
		Code:     fs_api.GetFsStatusResponse_CODE_OK,
		FsStatus: fsItem.ToFsStatus(),
	}, nil
}

func (apiImpl *FsApiImpl) ListProjectFsStatus(ctx context.Context, req *fs_api.ListProjectFsStatusRequest) (*fs_api.ListProjectFsStatusResponse, error) {
	emptyList := []*fs_api.FsStatus{}

	sessionItem, ok := dao.CacheDao.GetSession(ctx, req.SessionId)
	if !ok {
		return &fs_api.ListProjectFsStatusResponse{
			Code:         fs_api.ListProjectFsStatusResponse_CODE_WRONG_SESSION,
			ErrMsg:       "会话不存在",
			FsStatusList: emptyList,
		}, nil
	}
	//检查权限
	projectItem, _, _, err := utils.GetProjectMemberRole(ctx, req.ProjectId, sessionItem.UserId)
	if err == utils.ErrNoProject {
		return &fs_api.ListProjectFsStatusResponse{
			Code:         fs_api.ListProjectFsStatusResponse_CODE_NO_PROJECT,
			ErrMsg:       "项目不存在",
			FsStatusList: emptyList,
		}, nil
	} else if err == utils.ErrNoRole {
		return &fs_api.ListProjectFsStatusResponse{
			Code:         fs_api.ListProjectFsStatusResponse_CODE_NO_PERMISSION,
			ErrMsg:       "没有权限",
			FsStatusList: emptyList,
		}, nil
	} else if err != nil {
		return nil, err
	}

	fsItemList, err := fs_dao.FsInfoDao.ListById(ctx, []string{
		projectItem.ProjectFsId,
		projectItem.IssueFsId,
		projectItem.DocFsId,
		projectItem.RequireMentFsId,
		projectItem.IdeaFsId,
		projectItem.BulletinFsId,
		projectItem.ApiCollFsId,
		projectItem.DataAnnoFsId,
		projectItem.PagesFsId,
		projectItem.BoardFsId,
		projectItem.FileFsId,
		projectItem.TestCaseFsId,
		projectItem.TestResultFsId,
	})
	if err != nil {
		return nil, err
	}

	//生成结果
	fsStatusList := []*fs_api.FsStatus{}
	for _, fsItem := range fsItemList {
		fsStatusList = append(fsStatusList, fsItem.ToFsStatus())
	}

	return &fs_api.ListProjectFsStatusResponse{
		Code:         fs_api.ListProjectFsStatusResponse_CODE_OK,
		FsStatusList: fsStatusList,
	}, nil
}
