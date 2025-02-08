//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package atomgit_triger

import (
	"encoding/json"
	"fmt"

	"atomgit.com/openlinksaas-org/api-server/triger_impl/core"
)

type IssueInfo struct {
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Title     string `json:"title"`
	State     string `json:"state"`
	HtmlUrl   string `json:"html_url"`
}

type IssueHookInfo struct {
	Action     string         `json:"action"`
	Issue      IssueInfo      `json:"issue"`
	Repository RepositoryInfo `json:"repository"`
	Sender     SenderInfo     `json:"sender"`
}

func ExtractIssueHookAttr(data []byte) ([]string, error) {
	obj := &IssueHookInfo{}

	err := json.Unmarshal(data, obj)
	if err != nil {
		return nil, err
	}

	retList := []string{
		fmt.Sprintf("%s=%s", core.GIT_HOOK_TYPE, "issue"),
		fmt.Sprintf("%s=%s", core.GIT_NAME, obj.Repository.Name),
		fmt.Sprintf("%s=%s", core.GIT_WEB_URL, obj.Repository.HtmlUrl),
		fmt.Sprintf("%s=%s", core.GIT_HTTP_URL, obj.Repository.CloneUrl),
		fmt.Sprintf("%s=%s", core.GIT_SSH_URL, obj.Repository.SshUrl),
		fmt.Sprintf("%s=%s", core.GIT_USERNAME, obj.Sender.Login),

		fmt.Sprintf("%s=%s", core.GIT_ISSUE_CREATE_AT, obj.Issue.CreatedAt),
		fmt.Sprintf("%s=%s", core.GIT_ISSUE_UPDATE_AT, obj.Issue.UpdatedAt),
		fmt.Sprintf("%s=%s", core.GIT_ISSUE_TITLE, obj.Issue.Title),
		fmt.Sprintf("%s=%s", core.GIT_ISSUE_ACTION, obj.Action),
		fmt.Sprintf("%s=%s", core.GIT_ISSUE_STATE, obj.Issue.State),
		fmt.Sprintf("%s=%s", core.GIT_ISSUE_URL, obj.Issue.HtmlUrl),
	}
	return retList, nil
}
