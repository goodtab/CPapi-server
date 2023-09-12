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

	"github.com/elastic/go-elasticsearch/v7"
	"github.com/go-redis/redis/v8"
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_zap "github.com/grpc-ecosystem/go-grpc-middleware/logging/zap"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"gopkg.in/natefinch/lumberjack.v2"
	"jihulab.com/linksaas/proto-gen-go/admin_auth_api"
	"jihulab.com/linksaas/proto-gen-go/api_collection_api"
	"jihulab.com/linksaas/proto-gen-go/appstore_api"
	"jihulab.com/linksaas/proto-gen-go/bookstore_api"
	"jihulab.com/linksaas/proto-gen-go/client_cfg_api"
	"jihulab.com/linksaas/proto-gen-go/data_anno_project_api"
	"jihulab.com/linksaas/proto-gen-go/data_anno_task_api"
	"jihulab.com/linksaas/proto-gen-go/docker_template_api"
	"jihulab.com/linksaas/proto-gen-go/events_api"
	"jihulab.com/linksaas/proto-gen-go/events_subscribe_api"
	"jihulab.com/linksaas/proto-gen-go/external_events_api"
	"jihulab.com/linksaas/proto-gen-go/fs_api"
	"jihulab.com/linksaas/proto-gen-go/http_custom_api"
	"jihulab.com/linksaas/proto-gen-go/link_aux_api"
	"jihulab.com/linksaas/proto-gen-go/org_api"
	"jihulab.com/linksaas/proto-gen-go/project_alarm_api"
	"jihulab.com/linksaas/proto-gen-go/project_api"
	"jihulab.com/linksaas/proto-gen-go/project_app_api"
	"jihulab.com/linksaas/proto-gen-go/project_appraise_api"
	"jihulab.com/linksaas/proto-gen-go/project_award_api"
	"jihulab.com/linksaas/proto-gen-go/project_book_shelf_api"
	"jihulab.com/linksaas/proto-gen-go/project_bulletin_api"
	"jihulab.com/linksaas/proto-gen-go/project_channel_api"
	"jihulab.com/linksaas/proto-gen-go/project_code_api"
	"jihulab.com/linksaas/proto-gen-go/project_doc_api"
	"jihulab.com/linksaas/proto-gen-go/project_expert_qa_api"
	"jihulab.com/linksaas/proto-gen-go/project_idea_api"
	"jihulab.com/linksaas/proto-gen-go/project_issue_api"
	"jihulab.com/linksaas/proto-gen-go/project_member_api"
	"jihulab.com/linksaas/proto-gen-go/project_requirement_api"
	"jihulab.com/linksaas/proto-gen-go/project_sprit_api"
	"jihulab.com/linksaas/proto-gen-go/project_test_case_api"
	"jihulab.com/linksaas/proto-gen-go/pub_search_api"
	"jihulab.com/linksaas/proto-gen-go/robot_api"
	"jihulab.com/linksaas/proto-gen-go/robot_earthly_api"
	"jihulab.com/linksaas/proto-gen-go/robot_metric_api"
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
	"jihulab.com/linksaas/proto-gen-go/rss_api"
	"jihulab.com/linksaas/proto-gen-go/search_api"
	"jihulab.com/linksaas/proto-gen-go/short_note_api"
	"jihulab.com/linksaas/proto-gen-go/user_api"
	"jihulab.com/linksaas/proto-gen-go/user_app_api"
	"jihulab.com/linksaas/proto-gen-go/user_book_shelf_api"
	"jihulab.com/linksaas/proto-gen-go/user_kb_api"
	"jihulab.com/linksaas/proto-gen-go/user_rss_api"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_appstore_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_auth_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_bookstore_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_client_cfg_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_docker_template_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_events_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_org_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_project_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_project_member_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_pub_search_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_rss_api_serv"
	"jihulab.com/linksaas/server/api-server/admin_api_serv/admin_user_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/api_collection_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/appstore_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/bookstore_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/client_cfg_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/data_anno_project_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/data_anno_task_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/docker_template_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/events_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/events_subscribe_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/external_events_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/fs_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/http_custom_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/link_aux_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_alarm_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_app_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_appraise_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_award_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_book_shelf_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_bulletin_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_channel_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_code_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_doc_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_expert_qa_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_idea_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_issue_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_member_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_requirement_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_sprit_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/project_test_case_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/pub_search_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/robot_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/robot_earthly_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/robot_metric_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/robot_script_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/rss_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/search_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/short_note_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/user_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/user_app_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/user_book_shelf_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/user_kb_api_serv"
	"jihulab.com/linksaas/server/api-server/api_serv/user_rss_api_serv"
	"jihulab.com/linksaas/server/api-server/bg_runner"
	"jihulab.com/linksaas/server/api-server/config"
	"jihulab.com/linksaas/server/api-server/dao"
	"jihulab.com/linksaas/server/api-server/metric_serv"
	"jihulab.com/linksaas/server/api-server/notice_serv"
)

var grpcServer *grpc.Server
var fsRemoteAddr string
var fsServ *fs_api_serv.FsApiImpl

func connMongoDb(dbUrl, dbName string) (*mongo.Database, error) {
	clientOpts := options.Client().ApplyURI(dbUrl).SetConnectTimeout(10 * time.Second)
	client, err := mongo.Connect(context.Background(), clientOpts)
	if err != nil {
		return nil, err
	}
	return client.Database(dbName), nil
}

func runGrpcServer(servCfg *config.ServerConfig, grpcLogger, regLogger, searchLogger *zap.Logger, exitChan chan error) {
	grpcServer = grpc.NewServer(grpc.StreamInterceptor(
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
	)
	client_cfg_api.RegisterClientCfgApiServer(grpcServer, client_cfg_api_serv.NewClientCfgApiImpl(servCfg.Admin.Enable, len(servCfg.DataBase.Es.Addrs) > 0, &servCfg.ClientCfg))
	user_api.RegisterUserApiServer(grpcServer, user_api_serv.NewUserApiImpl(servCfg.ClientCfg.BrokerAddr, servCfg.DataBase.Mail.RemoteAddr, servCfg.DataBase.Sms.RemoteAddr, regLogger))
	project_api.RegisterProjectApiServer(grpcServer, &project_api_serv.ProjectApiImpl{})
	project_channel_api.RegisterProjectChannelApiServer(grpcServer, &project_channel_api_serv.ProjectChannelApiImpl{})
	project_member_api.RegisterProjectMemberApiServer(grpcServer, &project_member_api_serv.ProjectMemberApiImpl{})
	var err error
	fsServ, err = fs_api_serv.NewProjectFsApiImpl(servCfg.DataBase.FileStore.RemoteAddr)
	if err != nil {
		exitChan <- err
		return
	}
	fs_api.RegisterFsApiServer(grpcServer, fsServ)
	events_api.RegisterEventsApiServer(grpcServer, &events_api_serv.EventsApiImpl{})
	external_events_api.RegisterExternalEventsApiServer(grpcServer, external_events_api_serv.NewExternalEventsApiImpl(servCfg.WebAddr))
	project_issue_api.RegisterProjectIssueApiServer(grpcServer, &project_issue_api_serv.ProjectIssueApiImpl{})
	project_sprit_api.RegisterProjectSpritApiServer(grpcServer, &project_sprit_api_serv.ProjectSpritApiImpl{})
	project_appraise_api.RegisterProjectAppraiseApiServer(grpcServer, &project_appraise_api_serv.ProjectAppraiseApiImpl{})
	project_doc_api.RegisterProjectDocApiServer(grpcServer, &project_doc_api_serv.ProjectDocApiImpl{})
	project_app_api.RegisterProjectAppApiServer(grpcServer, project_app_api_serv.NewProjectAppApiImpl(servCfg.WebAddr))
	project_expert_qa_api.RegisterProjectExpertQaApiServer(grpcServer, &project_expert_qa_api_serv.ProjectExpertQaApiImpl{})
	project_award_api.RegisterProjectAwardApiServer(grpcServer, &project_award_api_serv.ProjectAwardApiImpl{})
	user_kb_api.RegisterUserKbApiServer(grpcServer, &user_kb_api_serv.UserKbApiImpl{})
	link_aux_api.RegisterLinkAuxApiServer(grpcServer, &link_aux_api_serv.LinkAuxApiImpl{})
	search_api.RegisterSearchApiServer(grpcServer, &search_api_serv.SearchApiImpl{})
	short_note_api.RegisterShortNoteApiServer(grpcServer, &short_note_api_serv.ShortNoteApiImpl{})
	robot_api.RegisterRobotApiServer(grpcServer, robot_api_serv.NewRobotApiImpl(servCfg.ClientCfg.BrokerAddr, servCfg.ClientCfg.ServerAddr))
	robot_metric_api.RegisterRobotMetricApiServer(grpcServer, &robot_metric_api_serv.RobotMetricApiImpl{})
	robot_earthly_api.RegisterRobotEarthlyApiServer(grpcServer, robot_earthly_api_serv.NewRobotEarthlyApiImpl(servCfg.WebAddr))
	robot_script_api.RegisterRobotScriptApiServer(grpcServer, robot_script_api_serv.NewRobotScriptApiImpl())
	project_book_shelf_api.RegisterProjectBookShelfApiServer(grpcServer, &project_book_shelf_api_serv.ProjectBookShelfApiImpl{})
	user_book_shelf_api.RegisterUserBookShelfApiServer(grpcServer, &user_book_shelf_api_serv.UserBookShelfApiImpl{})
	project_test_case_api.RegisterProjectTestCaseApiServer(grpcServer, project_test_case_api_serv.NewProjectTestCaseApiImpl(servCfg.DataBase.GenTestCode.RemoteAddr))
	events_subscribe_api.RegisterEventSubscribeApiServer(grpcServer, &events_subscribe_api_serv.EventSubscribeApiImpl{})
	project_requirement_api.RegisterProjectRequirementApiServer(grpcServer, &project_requirement_api_serv.ProjectRequirementApiImpl{})
	appstore_api.RegisterAppstoreApiServer(grpcServer, &appstore_api_serv.AppstoreApiImpl{})
	bookstore_api.RegisterBookstoreApiServer(grpcServer, &bookstore_api_serv.BookstoreApiImpl{})
	user_app_api.RegisterUserAppApiServer(grpcServer, &user_app_api_serv.UserAppApiImpl{})
	project_code_api.RegisterProjectCodeApiServer(grpcServer, &project_code_api_serv.ProjectCodeApiImpl{})
	project_idea_api.RegisterProjectIdeaApiServer(grpcServer, &project_idea_api_serv.ProjectIdeaApiImpl{})
	project_alarm_api.RegisterProjectAlarmApiServer(grpcServer, &project_alarm_api_serv.ProjectAlarmApiImpl{})
	project_bulletin_api.RegisterProjectBulletinApiServer(grpcServer, &project_bulletin_api_serv.ProjectBulletinApiImpl{})
	data_anno_project_api.RegisterDataAnnoProjectApiServer(grpcServer, &data_anno_project_api_serv.DataAnnoProjectApiImpl{})
	data_anno_task_api.RegisterDataAnnoTaskApiServer(grpcServer, &data_anno_task_api_serv.DataAnnoTaskApiImpl{})
	docker_template_api.RegisterDockerTemplateApiServer(grpcServer, &docker_template_api_serv.DockerTemplateImpl{})
	api_collection_api.RegisterApiCollectionApiServer(grpcServer, &api_collection_api_serv.ApiCollectionApiImpl{})
	http_custom_api.RegisterHttpCustomApiServer(grpcServer, &http_custom_api_serv.HttpCustomApiImpl{})
	rss_api.RegisterRssApiServer(grpcServer, rss_api_serv.NewRssApiImpl(servCfg.DataBase.FileStore.RemoteAddr))
	user_rss_api.RegisterUserRssApiServer(grpcServer, &user_rss_api_serv.UserRssApiImpl{})
	pub_search_api.RegisterPubSearchApiServer(grpcServer, pub_search_api_serv.NewPubSearchApiImpl(searchLogger))

	if servCfg.Admin.Enable {
		admin_auth_api.RegisterAdminAuthApiServer(grpcServer, admin_auth_api_serv.NewAdminAuthApiImpl(servCfg.Admin.UserFile))
		org_api.RegisterOrgAdminApiServer(grpcServer, admin_org_api_serv.NewOrgAdminApiImpl(servCfg.Admin.UserFile))
		project_api.RegisterProjectAdminApiServer(grpcServer, admin_project_api_serv.NewProjectAdminApiImpl(servCfg.Admin.UserFile))
		project_member_api.RegisterProjectMemberAdminApiServer(grpcServer, admin_project_member_api_serv.NewProjectMemberAdminApiImpl(servCfg.Admin.UserFile))
		user_api.RegisterUserAdminApiServer(grpcServer, admin_user_api_serv.NewUserAdminApiImpl(servCfg.Admin.UserFile))
		client_cfg_api.RegisterClientCfgAdminApiServer(grpcServer, admin_client_cfg_api_serv.NewClientCfgAdminApiImpl(servCfg.Admin.UserFile))
		events_api.RegisterEventsAdminApiServer(grpcServer, admin_events_api_serv.NewEventsAdminApiImpl(servCfg.Admin.UserFile))
		appstore_api.RegisterAppstoreAdminApiServer(grpcServer, admin_appstore_api_serv.NewAppstoreAdminImpl(servCfg.Admin.UserFile))
		bookstore_api.RegisterBookstoreAdminApiServer(grpcServer, admin_bookstore_api_serv.NewBookstoreAdminImpl(servCfg.Admin.UserFile))
		docker_template_api.RegisterDockerTemplateAdminApiServer(grpcServer, admin_docker_template_api_serv.NewDockerTemplateAdminImpl(servCfg.Admin.UserFile))
		rss_api.RegisterRssAdminApiServer(grpcServer, admin_rss_api_serv.NewRssAdminApiImpl(servCfg.Admin.UserFile))
		pub_search_api.RegisterPubSearchAdminApiServer(grpcServer, admin_pub_search_api_serv.NewPubSearchAdminApiImpl(servCfg.Admin.UserFile))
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
	fsRemoteAddr = servCfg.DataBase.FileStore.RemoteAddr

	//init logger
	grpcLogger := initLogger(servCfg.Logging.Grpc, zap.WarnLevel)
	defer grpcLogger.Sync()
	taskLogger := initLogger(servCfg.Logging.Task, zap.InfoLevel)
	defer taskLogger.Sync()
	webhookLogger := initLogger(servCfg.Logging.Webhook, zap.InfoLevel)
	defer taskLogger.Sync()
	searchLogger := initLogger(servCfg.Logging.Search, zap.InfoLevel)
	defer searchLogger.Sync()
	regLogger := initLogger(servCfg.Logging.Reg, zap.InfoLevel)
	defer regLogger.Sync()
	mqttLogger := initLogger(servCfg.Logging.Mqtt, zap.WarnLevel)
	defer mqttLogger.Sync()
	go func() {
		for {
			time.Sleep(30 * time.Second)
			grpcLogger.Sync()
			taskLogger.Sync()
			taskLogger.Sync()
			searchLogger.Sync()
			regLogger.Sync()
			mqttLogger.Sync()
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
	var esClient *elasticsearch.Client
	if len(servCfg.DataBase.Es.Addrs) > 0 {
		esClient, err = elasticsearch.NewClient(elasticsearch.Config{
			Addresses: servCfg.DataBase.Es.Addrs,
			Username:  servCfg.DataBase.Es.UserName,
			Password:  servCfg.DataBase.Es.Password,
		})
		if err != nil {
			fmt.Println(err)
			return
		}
	}
	err = dao.InitDao(mongoDb, rdb, esClient, searchLogger)
	if err != nil {
		fmt.Println(err)
		return
	}
	err = notice_serv.Init(servCfg.DataBase.Emitter.Urls, servCfg.DataBase.Emitter.SecretKey, mqttLogger)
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
	bg_runner.StartBgRunner(4, taskLogger, exitChan)
	go metric_serv.RunServer(servCfg.MetricPort, exitChan)
	go runGrpcServer(servCfg, grpcLogger, regLogger, searchLogger, exitChan)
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
