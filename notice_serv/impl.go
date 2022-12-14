package notice_serv

import (
	"context"
	"fmt"
	"time"

	emitter "github.com/emitter-io/go"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"jihulab.com/linksaas/server/api-server/dao"
)

var _client emitter.Emitter
var _secret string
var _logger *zap.Logger

func Init(addrs []string, secret string, logger *zap.Logger) error {
	cfg := emitter.NewClientOptions()
	for _, addr := range addrs {
		cfg.AddBroker(addr)
	}
	cfg.SetOnKeyGenHandler(func(c emitter.Emitter, resp emitter.KeyGenResponse) {
		if resp.Status == 200 {
			dao.CacheDao.SetNoticeKey(context.Background(), resp.Channel, resp.Key)
		}
	})
	_client = emitter.NewClient(cfg)
	token := _client.Connect()
	if token.Wait() && token.Error() != nil {
		fmt.Println(token.Error())
		return token.Error()
	}
	_secret = secret
	_logger = logger
	return nil
}

func GetUserKey(userId string) (string, bool) {
	channelPath := fmt.Sprintf("user/%s/", userId)
	value, ok := dao.CacheDao.GetNoticeKey(context.Background(), channelPath)
	if ok {
		return value, true
	}
	token := _client.GenerateKey(&emitter.KeyGenRequest{
		Key:     _secret,
		Channel: channelPath,
		Type:    "rw",
	})
	if token.Wait() && token.Error() != nil {
		fmt.Println(token.Error())
		return "", false
	}
	for i := 0; i < 10; i++ {
		value, ok = dao.CacheDao.GetNoticeKey(context.Background(), channelPath)
		if ok {
			return value, true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return "", false
}

func GetRobotKey(robotId string) (string, bool) {
	channelPath := fmt.Sprintf("robot/%s/", robotId)
	value, ok := dao.CacheDao.GetNoticeKey(context.Background(), channelPath)
	if ok {
		return value, true
	}
	token := _client.GenerateKey(&emitter.KeyGenRequest{
		Key:     _secret,
		Channel: channelPath,
		Type:    "rw",
	})
	if token.Wait() && token.Error() != nil {
		fmt.Println(token.Error())
		return "", false
	}
	for i := 0; i < 10; i++ {
		value, ok = dao.CacheDao.GetNoticeKey(context.Background(), channelPath)
		if ok {
			return value, true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return "", false
}

func PublishToUser(userId string, notice proto.Message) error {
	key, ok := GetUserKey(userId)
	if !ok {
		err := fmt.Errorf("no key")
		if _logger != nil {
			_logger.Error("publish notice error", zap.Error(err))
		}
		return err
	}
	any, err := anypb.New(notice)
	if err != nil {
		if _logger != nil {
			_logger.Error("publish notice error", zap.Error(err))
		}
		return err
	}
	data, err := proto.Marshal(any)
	if err != nil {
		if _logger != nil {
			_logger.Error("publish notice error", zap.Error(err))
		}
		return err
	}
	channelPath := fmt.Sprintf("user/%s/", userId)
	token := _client.Publish(key, channelPath, data)
	if token.Wait() && token.Error() != nil {
		if _logger != nil {
			_logger.Error("publish notice error", zap.Error(token.Error()))
		}
		return token.Error()
	}
	return nil
}

func PublishToRobot(robotId string, notice proto.Message) error {
	key, ok := GetRobotKey(robotId)
	if !ok {
		err := fmt.Errorf("no key")
		if _logger != nil {
			_logger.Error("publish notice error", zap.Error(err))
		}
		return err
	}
	any, err := anypb.New(notice)
	if err != nil {
		if _logger != nil {
			_logger.Error("publish notice error", zap.Error(err))
		}
		return err
	}
	data, err := proto.Marshal(any)
	if err != nil {
		if _logger != nil {
			_logger.Error("publish notice error", zap.Error(err))
		}
		return err
	}
	channelPath := fmt.Sprintf("robot/%s/", robotId)
	token := _client.Publish(key, channelPath, data)
	if token.Wait() && token.Error() != nil {
		if _logger != nil {
			_logger.Error("publish notice error", zap.Error(token.Error()))
		}
		return token.Error()
	}
	return nil
}
