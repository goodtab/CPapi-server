//SPDX-FileCopyrightText: Copyright 2025-2025 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package gitcode_triger

type ProjectInfo struct {
	Name       string `json:"name"`
	WebUrl     string `json:"web_url"`
	GitHttpUrl string `json:"git_http_url"`
	GitSshUrl  string `json:"git_ssh_url"`
}

type AuthorInfo struct {
	Username string `json:"username"`
}
