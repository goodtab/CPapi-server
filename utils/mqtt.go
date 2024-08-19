//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package utils

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type Message interface {
	Topic() string
	Payload() []byte
}

type Token interface {
	Wait() bool
	WaitTimeout(time.Duration) bool
	Error() error
}

type MqttClient struct {
	conn mqtt.Client
}

type ClientOptions struct {
	Servers          []*url.URL
	ClientID         string
	OnConnectionLost OnConnectionLostHandler
	OnKeyGen         OnKeyGenHandler
}

func NewClient(o *ClientOptions) *MqttClient {
	c := &MqttClient{}

	mqttOptions := mqtt.NewClientOptions()
	mqttOptions.Servers = o.Servers
	mqttOptions.SetClientID(o.ClientID)
	mqttOptions.SetUsername("")
	mqttOptions.SetPassword("")
	mqttOptions.SetKeepAlive(30 * time.Second)
	mqttOptions.SetPingTimeout(10 * time.Second)
	mqttOptions.SetConnectTimeout(30 * time.Second)
	mqttOptions.SetMaxReconnectInterval(30 * time.Second)
	mqttOptions.SetAutoReconnect(true)
	mqttOptions.SetTLSConfig(&tls.Config{})

	mqttOptions.SetConnectionLostHandler(func(_ mqtt.Client, e error) {
		if o.OnConnectionLost != nil {
			o.OnConnectionLost(c, e)
		}
	})

	mqttOptions.SetDefaultPublishHandler(func(_ mqtt.Client, m mqtt.Message) {
		topic := m.Topic()
		switch {
		case strings.HasPrefix(topic, "emitter/keygen"):
			var r KeyGenResponse
			if err := json.Unmarshal(m.Payload(), &r); err == nil && o.OnKeyGen != nil {
				o.OnKeyGen(c, r)
			}
		default:
			break
		}
	})

	c.conn = mqtt.NewClient(mqttOptions)
	return c
}

func (c *MqttClient) IsConnected() bool {
	return c.conn.IsConnected()
}

func (c *MqttClient) Connect() Token {
	return c.conn.Connect()
}

func (c *MqttClient) Disconnect(waitTime uint) {
	c.conn.Disconnect(waitTime)
}

func (c *MqttClient) Publish(key string, channel string, payload interface{}, options ...Option) Token {
	return c.conn.Publish(formatTopic(key, channel, options), 0, false, payload)
}

func (c *MqttClient) PublishWithTTL(key string, channel string, payload interface{}, ttl int) Token {
	opt1 := Option{Key: "ttl", Value: strconv.Itoa(ttl)}
	return c.Publish(key, channel, payload, opt1)
}

func (c *MqttClient) GenerateKey(r *KeyGenRequest) Token {
	serialized, err := json.Marshal(r)
	if err != nil {
		panic("unable to serialize keygen request")
	}

	return c.conn.Publish("emitter/keygen/", 0, false, serialized)
}

type Option struct {
	Key   string
	Value string
}

type KeyGenRequest struct {
	Key     string `json:"key"`
	Channel string `json:"channel"`
	Type    string `json:"type"`
	TTL     int    `json:"ttl"`
}

type KeyGenResponse struct {
	Status       int    `json:"status"`
	Key          string `json:"key"`
	Channel      string `json:"channel"`
	ErrorMessage string `json:"message"`
}

type OnKeyGenHandler func(*MqttClient, KeyGenResponse)

type OnConnectionLostHandler func(*MqttClient, error)

func formatTopic(key string, channel string, options []Option) string {
	key = strings.TrimPrefix(key, "/")
	key = strings.TrimSuffix(key, "/")

	channel = strings.TrimPrefix(channel, "/")
	channel = strings.TrimSuffix(channel, "/")

	opts := ""
	if len(options) > 0 {
		opts += "?"
		for i, option := range options {
			opts += option.Key + "=" + option.Value
			if i+1 < len(options) {
				opts += "&"
			}
		}
	}

	if len(key) == 0 {
		return fmt.Sprintf("%s/%s", channel, opts)
	}

	return fmt.Sprintf("%s/%s/%s", key, channel, opts)
}
