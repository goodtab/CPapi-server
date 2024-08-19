//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package notice_serv

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"atomgit.com/openlinksaas/api-server/dao"
	"atomgit.com/openlinksaas/api-server/utils"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
)

var _client *utils.MqttClient
var _secret string
var _logger *zap.Logger

func Init(addrs []string, secret string, logger *zap.Logger) error {
	_logger = logger

	cfg := &utils.ClientOptions{
		Servers:  nil,
		ClientID: uuid.NewString(),
		OnConnectionLost: func(client *utils.MqttClient, reason error) {
			logger.Error("Connection lost:", zap.Error(reason))
		},
	}
	for _, addr := range addrs {
		brokerURI, _ := url.Parse(addr)
		cfg.Servers = append(cfg.Servers, brokerURI)
	}
	cfg.OnKeyGen = func(c *utils.MqttClient, resp utils.KeyGenResponse) {
		if resp.Status == 200 {
			dao.CacheDao.SetNoticeKey(context.Background(), resp.Channel, resp.Key)
		}
	}
	_client = utils.NewClient(cfg)
	token := _client.Connect()
	if token.Wait() && token.Error() != nil {
		fmt.Println(token.Error())
		return token.Error()
	}
	_secret = secret
	return nil
}

func GetUserKey(userId string) (string, bool) {
	if _client == nil || !_client.IsConnected() {
		_logger.Error("connection lost in GetUserKey")
		return "", false
	}
	channelPath := fmt.Sprintf("user/%s/", userId)
	value, ok := dao.CacheDao.GetNoticeKey(context.Background(), channelPath)
	if ok {
		return value, true
	}
	token := _client.GenerateKey(&utils.KeyGenRequest{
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
	if _client == nil || !_client.IsConnected() {
		_logger.Error("connection lost in PublishToUser")
		return fmt.Errorf("miss mqtt client")
	}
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
	token := _client.PublishWithTTL(key, channelPath, data, 10)
	if token.Wait() && token.Error() != nil {
		if _logger != nil {
			_logger.Error("publish notice error", zap.Error(token.Error()))
		}
		return token.Error()
	}
	return nil
}
