//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package notice_serv

import (
	"fmt"
	"testing"
)

func TestEmitter(t *testing.T) {
	err := Init([]string{"tcp://175.178.105.150:8080"}, "ACBaJhXVvt-dAeGm4Wl9EgzTBcFwZw78", nil)
	fmt.Println(err)
	subKey, ok := GetUserKey("xxx-xxx")
	fmt.Print(subKey, ok)
	err = PublishToUser("xxx-xxx", nil) //FIXME
	fmt.Println(err)
}
