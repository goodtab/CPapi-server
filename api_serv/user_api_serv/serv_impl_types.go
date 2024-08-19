//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package user_api_serv

type ProjectInfo struct {
	ProjectId   string `json:"projectId"`
	ProjectName string `json:"projectName"`
}

type AuthInfo struct {
	UserId          string       `json:"userId"`
	UserDisplayName string       `json:"userDisplayName"`
	ProjectInfo     *ProjectInfo `json:"projectInfo"`
}
