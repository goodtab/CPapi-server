//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package gitlab_triger

import (
	"encoding/json"
	"fmt"

	"atomgit.com/openlinksaas-org/api-server/triger_impl/core"
)

type PushHookInfo struct {
	Before       string      `json:"before"`
	After        string      `json:"after"`
	Ref          string      `json:"ref"`
	UserUsername string      `json:"user_username"`
	Project      ProjectInfo `json:"project"`
}

func ExtractPushHookAttr(data []byte) ([]string, error) {
	obj := &PushHookInfo{}

	err := json.Unmarshal(data, obj)
	if err != nil {
		return nil, err
	}

	retList := []string{
		fmt.Sprintf("%s=%s", core.GIT_HOOK_TYPE, "push"),
		fmt.Sprintf("%s=%s", core.GIT_NAME, obj.Project.Name),
		fmt.Sprintf("%s=%s", core.GIT_WEB_URL, obj.Project.WebUrl),
		fmt.Sprintf("%s=%s", core.GIT_HTTP_URL, obj.Project.GitHttpUrl),
		fmt.Sprintf("%s=%s", core.GIT_SSH_URL, obj.Project.GitSshUrl),
		fmt.Sprintf("%s=%s", core.GIT_USERNAME, obj.UserUsername),

		fmt.Sprintf("%s=%s", core.GIT_PUSH_BEFORE, obj.Before),
		fmt.Sprintf("%s=%s", core.GIT_PUSH_AFTER, obj.After),
		fmt.Sprintf("%s=%s", core.GIT_PUSH_REF, obj.Ref),
	}
	return retList, nil
}
