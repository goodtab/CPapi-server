//SPDX-FileCopyrightText:2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package user_api_serv

import (
	"fmt"
	"testing"
)

func TestGetAccountType(t *testing.T) {
	accountType := getAccountType("abc@abc.com")
	fmt.Println(accountType)
	accountType = getAccountType("13823497265")
	fmt.Println(accountType)
	accountType = getAccountType("13823412397265")
	fmt.Println(accountType)
}
