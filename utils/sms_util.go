//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package utils

import (
	"context"

	"atomgit.com/openlinksaas/extension-proto-gen-go.git/extension_sms_api"
)

func SendRegSms(ctx context.Context, remoteAddr, phone, authCode string) error {
	conn, err := ConnGrpc(remoteAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := extension_sms_api.NewExtensionSmsApiClient(conn)
	_, err = client.SendRegSms(ctx, &extension_sms_api.SendRegSmsRequest{
		Phone:    phone,
		AuthCode: authCode,
	})
	return err
}

func SendResetSms(ctx context.Context, remoteAddr, phone, authCode string) error {
	conn, err := ConnGrpc(remoteAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := extension_sms_api.NewExtensionSmsApiClient(conn)
	_, err = client.SendResetSms(ctx, &extension_sms_api.SendResetSmsRequest{
		Phone:    phone,
		AuthCode: authCode,
	})
	return err
}
