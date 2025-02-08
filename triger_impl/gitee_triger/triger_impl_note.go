//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package gitee_triger

import (
	"encoding/json"
	"fmt"

	"atomgit.com/openlinksaas-org/api-server/triger_impl/core"
)

type CommentInfo struct {
	HtmlUrl   string `json:"html_url"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type NoteHookInfo struct {
	Issue   IssueInfo   `json:"issue"`
	Comment CommentInfo `json:"comment"`
	Project ProjectInfo `json:"project"`
	Sender  SenderInfo  `json:"sender"`
}

func ExtractNoteHookAttr(data []byte) ([]string, error) {
	obj := &NoteHookInfo{}

	err := json.Unmarshal(data, obj)
	if err != nil {
		return nil, err
	}

	retList := []string{
		fmt.Sprintf("%s=%s", core.GIT_HOOK_TYPE, "note"),
		fmt.Sprintf("%s=%s", core.GIT_NAME, obj.Project.Name),
		fmt.Sprintf("%s=%s", core.GIT_WEB_URL, obj.Project.HtmlUrl),
		fmt.Sprintf("%s=%s", core.GIT_HTTP_URL, obj.Project.CloneUrl),
		fmt.Sprintf("%s=%s", core.GIT_SSH_URL, obj.Project.SshUrl),
		fmt.Sprintf("%s=%s", core.GIT_USERNAME, obj.Sender.Login),

		fmt.Sprintf("%s=%s", core.GIT_NOTE_CREATE_AT, obj.Comment.CreatedAt),
		fmt.Sprintf("%s=%s", core.GIT_NOTE_UPDATE_AT, obj.Comment.UpdatedAt),
		fmt.Sprintf("%s=%s", core.GIT_NOTE_TITLE, obj.Issue.Title),
		fmt.Sprintf("%s=%s", core.GIT_NOTE_URL, obj.Comment.HtmlUrl),
	}
	return retList, nil
}
