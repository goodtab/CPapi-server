//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package user_api_serv

import "regexp"

type ACCOUNT_TYPE string

const (
	ACCOUNT_EMAIL = ACCOUNT_TYPE("email")
	ACCOUNT_PHONE = ACCOUNT_TYPE("phone")
	ACCOUNT_OTHER = ACCOUNT_TYPE("other")
)

func getAccountType(account string) ACCOUNT_TYPE {
	match, err := regexp.MatchString("^[^@]+@[^@]+\\.[a-z]{2,5}$", account)
	if err != nil {
		return ACCOUNT_OTHER
	}
	if match {
		return ACCOUNT_EMAIL
	}
	match, err = regexp.MatchString("^1(3|4|5|6|7|8|9)\\d{9}$", account)
	if err != nil {
		return ACCOUNT_OTHER
	}
	if match {
		return ACCOUNT_PHONE
	}
	return ACCOUNT_OTHER
}
