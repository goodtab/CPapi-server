//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package utils

import (
	"context"

	"atomgit.com/openlinksaas/extension-proto-gen-go.git/extension_mail_api"
)

func SendRegMail(ctx context.Context, remoteAddr, mailAddr, authCode string) error {
	conn, err := ConnGrpc(remoteAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := extension_mail_api.NewExtensionMailApiClient(conn)
	_, err = client.SendRegMail(ctx, &extension_mail_api.SendRegMailRequest{
		MailAddr: mailAddr,
		AuthCode: authCode,
	})
	return err
}

func SendResetMail(ctx context.Context, remoteAddr, mailAddr, authCode string) error {
	conn, err := ConnGrpc(remoteAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := extension_mail_api.NewExtensionMailApiClient(conn)
	_, err = client.SendResetMail(ctx, &extension_mail_api.SendResetMailRequest{
		MailAddr: mailAddr,
		AuthCode: authCode,
	})
	return err
}
