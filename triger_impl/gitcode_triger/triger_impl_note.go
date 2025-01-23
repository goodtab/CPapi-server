//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package gitcode_triger

import (
	"encoding/json"
	"fmt"

	"atomgit.com/openlinksaas-org/api-server/triger_impl/core"
)

type NoteHookObjectAttrInfo struct {
	CreateAt  string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Url       string `json:"url"`
}
type NoteHookIssueInfo struct {
	Author AuthorInfo `json:"author"`
	Title  string     `json:"title"`
}

type NoteHookInfo struct {
	Project    ProjectInfo            `json:"project"`
	ObjectAttr NoteHookObjectAttrInfo `json:"object_attributes"`
	Issue      NoteHookIssueInfo      `json:"issue"`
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
		fmt.Sprintf("%s=%s", core.GIT_WEB_URL, obj.Project.WebUrl),
		fmt.Sprintf("%s=%s", core.GIT_HTTP_URL, obj.Project.GitHttpUrl),
		fmt.Sprintf("%s=%s", core.GIT_SSH_URL, obj.Project.GitSshUrl),
		fmt.Sprintf("%s=%s", core.GIT_USERNAME, obj.Issue.Author.Username),

		fmt.Sprintf("%s=%s", core.GIT_NOTE_CREATE_AT, obj.ObjectAttr.CreateAt),
		fmt.Sprintf("%s=%s", core.GIT_NOTE_UPDATE_AT, obj.ObjectAttr.UpdatedAt),
		fmt.Sprintf("%s=%s", core.GIT_NOTE_TITLE, obj.Issue.Title),
		fmt.Sprintf("%s=%s", core.GIT_NOTE_URL, obj.ObjectAttr.Url),
	}
	return retList, nil
}
