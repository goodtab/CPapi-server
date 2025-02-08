//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package gitee_triger

type SenderInfo struct {
	Login string `json:"login"`
}

type ProjectInfo struct {
	Name     string `json:"name"`
	SshUrl   string `json:"ssh_url"`
	CloneUrl string `json:"clone_url"`
	HtmlUrl  string `json:"html_url"`
}
