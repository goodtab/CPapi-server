//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package api_common

import (
	"fmt"
	"testing"

	emitter "github.com/emitter-io/go"
)

func TestEmitterClient(t *testing.T) {
	cfg := emitter.NewClientOptions()
	cfg.AddBroker("tcp://175.178.105.150:8080")
	cfg.SetOnMessageHandler(func(client emitter.Emitter, msg emitter.Message) {
		fmt.Printf("Received message: %s\n", msg.Payload())
	})
	_client := emitter.NewClient(cfg)
	token := _client.Connect()
	if token.Wait() && token.Error() != nil {
		fmt.Println(token.Error())
		return
	}
	token = _client.PublishWithTTL("KpQrD_9em88xnxO-H5M5ntFRk8NHvhOp", "user/58a01d6a-4e6f-4f54-a82e-1f938d649e2b/", "123456", 10)
	if token.Wait() && token.Error() != nil {
		fmt.Println(token.Error())
		return
	}
}
