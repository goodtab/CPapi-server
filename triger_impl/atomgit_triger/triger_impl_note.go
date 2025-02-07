//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package atomgit_triger

import (
	"encoding/json"
	"fmt"

	"atomgit.com/openlinksaas-org/api-server/triger_impl/core"
)

type NoteHookInfo struct {
	Issue      IssueInfo      `json:"issue"`
	Repository RepositoryInfo `json:"repository"`
	Sender     SenderInfo     `json:"sender"`
}

func ExtractNoteHookAttr(data []byte) ([]string, error) {
	obj := &NoteHookInfo{}

	err := json.Unmarshal(data, obj)
	if err != nil {
		return nil, err
	}

	retList := []string{
		fmt.Sprintf("%s=%s", core.GIT_HOOK_TYPE, "note"),
		fmt.Sprintf("%s=%s", core.GIT_NAME, obj.Repository.Name),
		fmt.Sprintf("%s=%s", core.GIT_WEB_URL, obj.Repository.HtmlUrl),
		fmt.Sprintf("%s=%s", core.GIT_HTTP_URL, obj.Repository.CloneUrl),
		fmt.Sprintf("%s=%s", core.GIT_SSH_URL, obj.Repository.SshUrl),
		fmt.Sprintf("%s=%s", core.GIT_USERNAME, obj.Sender.Login),

		fmt.Sprintf("%s=%s", core.GIT_NOTE_CREATE_AT, ""),
		fmt.Sprintf("%s=%s", core.GIT_NOTE_UPDATE_AT, ""),
		fmt.Sprintf("%s=%s", core.GIT_NOTE_TITLE, obj.Issue.Title),
		fmt.Sprintf("%s=%s", core.GIT_NOTE_URL, obj.Issue.HtmlUrl),
	}
	return retList, nil
}
