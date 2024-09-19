//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_appstore_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_auth_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_auth_user_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_client_cfg_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_dev_container_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_docker_template_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_events_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_feedback_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_idea_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_keyword_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_org_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_org_member_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_project_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_project_member_api_serv"
	admin_sw_strore_api_serv "atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_sw_store_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_user_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_user_resume_api_serv"
	"atomgit.com/openlinksaas-org/api-server/admin_api_serv/admin_widget_store_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/api_collection_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/appstore_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/client_cfg_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/data_anno_project_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/data_anno_task_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/dev_container_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/docker_template_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/events_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/events_subscribe_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/external_events_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/feedback_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/fs_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/http_custom_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/idea_store_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/org_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/org_asset_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/org_evaluate_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/org_forum_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/org_member_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/org_okr_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/org_report_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_alarm_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_bulletin_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_chat_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_code_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_comment_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_dataview_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_doc_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_entry_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_git_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_idea_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_issue_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_member_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_recycle_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_requirement_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_server_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_share_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_sprit_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/project_testcase_api_serv"
	project_watch_api_serv "atomgit.com/openlinksaas-org/api-server/api_serv/project_watch_api_srev"
	"atomgit.com/openlinksaas-org/api-server/api_serv/short_note_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/sw_store_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/user_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/user_memo_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/user_notice_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/user_resume_api_serv"
	"atomgit.com/openlinksaas-org/api-server/api_serv/widget_store_api_serv"
	"atomgit.com/openlinksaas-org/api-server/bg_runner"
	"atomgit.com/openlinksaas-org/api-server/config"
	"atomgit.com/openlinksaas-org/api-server/dao"
	"atomgit.com/openlinksaas-org/api-server/metric_serv"
	"atomgit.com/openlinksaas-org/api-server/notice_serv"
	"atomgit.com/openlinksaas-org/api-server/upgrade"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/admin_auth_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/api_collection_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/appstore_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/client_cfg_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/data_anno_project_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/data_anno_task_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/dev_container_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/docker_template_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/events_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/events_subscribe_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/external_events_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/feedback_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/fs_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/http_custom_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/idea_store_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/keyword_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_asset_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_evaluate_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_forum_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_member_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_okr_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/org_report_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_alarm_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_bulletin_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_chat_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_code_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_comment_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_dataview_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_doc_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_entry_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_git_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_idea_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_issue_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_member_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_recycle_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_requirement_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_server_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_share_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_sprit_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_testcase_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/project_watch_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/short_note_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/sw_store_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/user_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/user_memo_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/user_notice_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/user_resume_api"
	"atomgit.com/openlinksaas-org/proto-gen-go.git/widget_store_api"
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_zap "github.com/grpc-ecosystem/go-grpc-middleware/logging/zap"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/mongo/otelmongo"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"gopkg.in/natefinch/lumberjack.v2"
)

var grpcServer *grpc.Server

func connMongoDb(dbUrl, dbName string) (*mongo.Database, error) {
	clientOpts := options.Client().ApplyURI(dbUrl).SetConnectTimeout(10 * time.Second)
	clientOpts.Monitor = otelmongo.NewMonitor()
	client, err := mongo.Connect(context.Background(), clientOpts)
	if err != nil {
		return nil, err
	}
	return client.Database(dbName), nil
}

func runGrpcServer(servCfg *config.ServerConfig, grpcLogger, errLogger *zap.Logger, exitChan chan error) {
	optionList := []grpc.ServerOption{
		grpc.StreamInterceptor(
			grpc_middleware.ChainStreamServer(
				grpc_zap.StreamServerInterceptor(grpcLogger),
				grpc_recovery.StreamServerInterceptor(),
				metric_serv.StreamServerInterceptor(),
			)),
		grpc.UnaryInterceptor(
			grpc_middleware.ChainUnaryServer(
				grpc_zap.UnaryServerInterceptor(grpcLogger),
				grpc_recovery.UnaryServerInterceptor(),
				metric_serv.UnaryServerInterceptor(),
			)),
	}
	if servCfg.TraceAddr != "" {
		optionList = append(optionList, grpc.StatsHandler(otelgrpc.NewServerHandler()))
	}
	grpcServer = grpc.NewServer(optionList...)

	client_cfg_api.RegisterClientCfgApiServer(grpcServer, client_cfg_api_serv.NewClientCfgApiImpl(servCfg, errLogger))
	user_api.RegisterUserApiServer(grpcServer, user_api_serv.NewUserApiImpl(servCfg))
	user_resume_api.RegisterUserResumeApiServer(grpcServer, &user_resume_api_serv.UserResumeApiImpl{})
	user_notice_api.RegisterUserNoticeApiServer(grpcServer, &user_notice_api_serv.UserNoticeApiImpl{})
	user_memo_api.RegisterUserMemoApiServer(grpcServer, &user_memo_api_serv.UserMemoApiImpl{})
	project_api.RegisterProjectApiServer(grpcServer, &project_api_serv.ProjectApiImpl{})
	project_member_api.RegisterProjectMemberApiServer(grpcServer, &project_member_api_serv.ProjectMemberApiImpl{})
	fs_api.RegisterFsApiServer(grpcServer, fs_api_serv.NewProjectFsApiImpl(servCfg.DataBase.FileStore.RemoteAddr))
	events_api.RegisterEventsApiServer(grpcServer, &events_api_serv.EventsApiImpl{})
	external_events_api.RegisterExternalEventsApiServer(grpcServer, external_events_api_serv.NewExternalEventsApiImpl(servCfg.WebAddr))
	project_issue_api.RegisterProjectIssueApiServer(grpcServer, &project_issue_api_serv.ProjectIssueApiImpl{})
	project_sprit_api.RegisterProjectSpritApiServer(grpcServer, &project_sprit_api_serv.ProjectSpritApiImpl{})
	project_doc_api.RegisterProjectDocApiServer(grpcServer, &project_doc_api_serv.ProjectDocApiImpl{})
	project_entry_api.RegisterProjectEntryApiServer(grpcServer, &project_entry_api_serv.ProjectEntryApiImpl{})
	short_note_api.RegisterShortNoteApiServer(grpcServer, &short_note_api_serv.ShortNoteApiImpl{})
	events_subscribe_api.RegisterEventSubscribeApiServer(grpcServer, &events_subscribe_api_serv.EventSubscribeApiImpl{})
	project_requirement_api.RegisterProjectRequirementApiServer(grpcServer, &project_requirement_api_serv.ProjectRequirementApiImpl{})
	appstore_api.RegisterAppstoreApiServer(grpcServer, &appstore_api_serv.AppstoreApiImpl{})
	project_code_api.RegisterProjectCodeApiServer(grpcServer, &project_code_api_serv.ProjectCodeApiImpl{})
	project_chat_api.RegisterProjectChatApiServer(grpcServer, &project_chat_api_serv.ProjectChatApiImpl{})
	project_idea_api.RegisterProjectIdeaApiServer(grpcServer, &project_idea_api_serv.ProjectIdeaApiImpl{})
	project_alarm_api.RegisterProjectAlarmApiServer(grpcServer, &project_alarm_api_serv.ProjectAlarmApiImpl{})
	project_bulletin_api.RegisterProjectBulletinApiServer(grpcServer, &project_bulletin_api_serv.ProjectBulletinApiImpl{})
	docker_template_api.RegisterDockerTemplateApiServer(grpcServer, &docker_template_api_serv.DockerTemplateImpl{})
	api_collection_api.RegisterApiCollectionApiServer(grpcServer, &api_collection_api_serv.ApiCollectionApiImpl{})
	http_custom_api.RegisterHttpCustomApiServer(grpcServer, &http_custom_api_serv.HttpCustomApiImpl{})
	project_watch_api.RegisterProjectWatchApiServer(grpcServer, &project_watch_api_serv.ProjectWatchApiImpl{})
	project_comment_api.RegisterProjectCommentApiServer(grpcServer, &project_comment_api_serv.ProjectCommentApiImpl{})
	project_testcase_api.RegisterProjectTestCaseApiServer(grpcServer, &project_testcase_api_serv.ProjectTestCaseApiImpl{})
	project_recycle_api.RegisterProjectRecycleApiServer(grpcServer, &project_recycle_api_serv.ProjectRecycleApiImpl{})
	project_git_api.RegisterProjectGitApiServer(grpcServer, &project_git_api_serv.ProjectGitApiImpl{})
	project_server_api.RegisterProjectServerApiServer(grpcServer, &project_server_api_serv.ProjectServerApiImpl{})
	dev_container_api.RegisterDevContainerApiServer(grpcServer, &dev_container_api_serv.DevContainerApiImpl{})
	idea_store_api.RegisterIdeaStoreApiServer(grpcServer, &idea_store_api_serv.IdeaStoreApiImpl{})
	org_api.RegisterOrgApiServer(grpcServer, org_api_serv.NewOrgApiImpl(servCfg.DataBase.FileStore.RemoteAddr))
	org_member_api.RegisterOrgMemberApiServer(grpcServer, &org_member_api_serv.OrgMemberApiImpl{})
	org_okr_api.RegisterOrgOkrApiServer(grpcServer, &org_okr_api_serv.OrgOkrApiImpl{})
	org_report_api.RegisterOrgReportApiServer(grpcServer, &org_report_api_serv.OrgReportApiImpl{})
	org_forum_api.RegisterOrgForumApiServer(grpcServer, org_forum_api_serv.NewOrgForumApiImpl(servCfg.DataBase.FileStore.RemoteAddr))
	org_asset_api.RegisterOrgAssetApiServer(grpcServer, &org_asset_api_serv.OrgAssetApiImpl{})
	org_evaluate_api.RegisterOrgEvaluateApiServer(grpcServer, &org_evaluate_api_serv.OrgEvaluateApiImpl{})
	widget_store_api.RegisterWidgetStoreApiServer(grpcServer, &widget_store_api_serv.WidgetStoreApiImpl{})
	sw_store_api.RegisterSwStoreApiServer(grpcServer, &sw_store_api_serv.SwStoreApiImpl{})
	data_anno_project_api.RegisterDataAnnoProjectApiServer(grpcServer, &data_anno_project_api_serv.DataAnnoProjectApiImpl{})
	data_anno_task_api.RegisterDataAnnoTaskApiServer(grpcServer, &data_anno_task_api_serv.DataAnnoTaskApiImpl{})
	feedback_api.RegisterFeedBackApiServer(grpcServer, &feedback_api_serv.FeedBackApiImpl{})
	project_share_api.RegisterProjectShareApiServer(grpcServer, &project_share_api_serv.ProjectShareApiImpl{})
	project_dataview_api.RegisterProjectDataViewApiServer(grpcServer, &project_dataview_api_serv.ProjectDataViewApiImpl{})

	if servCfg.Admin.Enable {
		admin_auth_api.RegisterAdminAuthApiServer(grpcServer, admin_auth_api_serv.NewAdminAuthApiImpl(&servCfg.Admin, servCfg.GlobalServer))
		admin_auth_api.RegisterAdminAuthAdminApiServer(grpcServer, admin_auth_user_api_serv.NewAdminAuthAdminApiImpl(&servCfg.Admin))
		project_api.RegisterProjectAdminApiServer(grpcServer, admin_project_api_serv.NewProjectAdminApiImpl(&servCfg.Admin))
		project_member_api.RegisterProjectMemberAdminApiServer(grpcServer, admin_project_member_api_serv.NewProjectMemberAdminApiImpl(&servCfg.Admin))
		user_api.RegisterUserAdminApiServer(grpcServer, admin_user_api_serv.NewUserAdminApiImpl(&servCfg.Admin))
		user_resume_api.RegisterUserResumeAdminApiServer(grpcServer, admin_user_resume_api_serv.NewUserResumeAdminApiImpl(&servCfg.Admin))
		client_cfg_api.RegisterClientCfgAdminApiServer(grpcServer, admin_client_cfg_api_serv.NewClientCfgAdminApiImpl(&servCfg.Admin))
		events_api.RegisterEventsAdminApiServer(grpcServer, admin_events_api_serv.NewEventsAdminApiImpl(&servCfg.Admin))
		appstore_api.RegisterAppstoreAdminApiServer(grpcServer, admin_appstore_api_serv.NewAppstoreAdminImpl(&servCfg.Admin))
		docker_template_api.RegisterDockerTemplateAdminApiServer(grpcServer, admin_docker_template_api_serv.NewDockerTemplateAdminImpl(&servCfg.Admin))
		dev_container_api.RegisterDevContainerAdminApiServer(grpcServer, admin_dev_container_api_serv.NewDevContainerAdminApiImpl(&servCfg.Admin))
		idea_store_api.RegisterIdeaStoreAdminApiServer(grpcServer, admin_idea_api_serv.NewIdeaStoreAdminApiImpl(&servCfg.Admin))
		widget_store_api.RegisterWidgetStoreAdminApiServer(grpcServer, admin_widget_store_api_serv.NewWidgetStoreAdminApiImpl(&servCfg.Admin))
		sw_store_api.RegisterSwStoreAdminApiServer(grpcServer, admin_sw_strore_api_serv.NewSwStoreAdminApiImpl(&servCfg.Admin))
		org_api.RegisterOrgAdminApiServer(grpcServer, admin_org_api_serv.NewOrgAdminApiImpl(&servCfg.Admin))
		org_member_api.RegisterOrgMemberAdminApiServer(grpcServer, admin_org_member_api_serv.NewOrgMemberAdminApiImpl(&servCfg.Admin))
		keyword_api.RegisterKeywordAdminApiServer(grpcServer, admin_keyword_api_serv.NewKeywordAdminApiImpl(&servCfg.Admin))
		feedback_api.RegisterFeedBackAdminApiServer(grpcServer, admin_feedback_api_serv.NewFeedBackAdminApiImpl(&servCfg.Admin))
	}

	addr, err := net.ResolveTCPAddr("tcp4", fmt.Sprintf("0.0.0.0:%d", servCfg.GrpcPort))
	if err != nil {
		exitChan <- err
		return
	}
	li, err := net.ListenTCP("tcp4", addr)
	if err != nil {
		exitChan <- err
		return
	}
	fmt.Println("server start......")
	err = grpcServer.Serve(li)
	if err != nil {
		exitChan <- err
		return
	}
}

func initLogger(logpath string, lv zapcore.Level) *zap.Logger {
	hook := lumberjack.Logger{
		Filename:   logpath,
		LocalTime:  true,
		MaxSize:    100,
		MaxBackups: 30,
		MaxAge:     30,
		Compress:   false,
	}

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "linenum",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.FullCallerEncoder,
		EncodeName:     zapcore.FullNameEncoder,
	}

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(&hook),
		lv,
	)
	return zap.New(core)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Printf("Usage:%s [config file]\n", os.Args[0])
		return
	}
	servCfg, err := config.ReadConfig(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}

	if servCfg.TraceAddr != "" {
		//init trace
		shutDownFn, err := setupOtel(servCfg.TraceAddr, "linksaasApi", "0.2.14")
		if err != nil {
			fmt.Println(err)
			return
		}

		defer shutDownFn(context.Background())
	}

	//init logger
	grpcLogger := initLogger(servCfg.Logging.Grpc, zap.WarnLevel)
	defer grpcLogger.Sync()
	taskLogger := initLogger(servCfg.Logging.Task, zap.InfoLevel)
	defer taskLogger.Sync()
	webhookLogger := initLogger(servCfg.Logging.Webhook, zap.InfoLevel)
	defer taskLogger.Sync()
	errLogger := initLogger(servCfg.Logging.Error, zap.InfoLevel)
	defer errLogger.Sync()
	go func() {
		for {
			time.Sleep(30 * time.Second)
			grpcLogger.Sync()
			taskLogger.Sync()
			taskLogger.Sync()
			errLogger.Sync()
		}
	}()

	mongoDb, err := connMongoDb(servCfg.DataBase.Mongo.Url, servCfg.DataBase.Mongo.DataBase)
	if err != nil {
		fmt.Println(err)
		return
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     servCfg.DataBase.Redis.Addr,
		Password: servCfg.DataBase.Redis.PassWord,
	})

	err = dao.InitDao(mongoDb, rdb)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = upgrade.UpgradeDb()
	if err != nil {
		fmt.Println(err)
		return
	}

	err = notice_serv.Init(rdb)
	if err != nil {
		fmt.Println(err)
		return
	}

	exitChan := make(chan error, 10)
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
		<-sigChan
		exitChan <- errors.New("catch signal")
	}()
	bg_runner.StartBgRunner(4, taskLogger)
	go metric_serv.RunServer(servCfg.MetricPort, exitChan)
	go runGrpcServer(servCfg, grpcLogger, errLogger, exitChan)
	go runWebServer(servCfg.HttpPort, webhookLogger, exitChan)
	err = <-exitChan
	fmt.Println(err)
	if grpcServer != nil {
		fmt.Println("graceful stop server")
		grpcServer.GracefulStop()
		fmt.Println("wait exiting.....")
		time.Sleep(3 * time.Second)
	}
}
