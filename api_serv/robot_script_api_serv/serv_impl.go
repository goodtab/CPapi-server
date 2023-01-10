package robot_script_api_serv

import (
	"fmt"
	"strings"

	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
)

type RobotScriptApiImpl struct {
	robot_script_api.UnimplementedRobotScriptApiServer
	webAddr string
}

func NewRobotScriptApiImpl(webAddr string) *RobotScriptApiImpl {
	port := 80
	if strings.HasPrefix(webAddr, "https://") {
		port = 443
		webAddr = webAddr[len("https://"):]
	} else if strings.HasPrefix(webAddr, "http://") {
		port = 80
		webAddr = webAddr[len("http://"):]
	}
	webAddr = strings.TrimRight(webAddr, "/ \r\n\t")
	pos := strings.Index(webAddr, ":")
	if pos == -1 {
		webAddr = fmt.Sprintf("%s:%d", webAddr, port)
	}
	return &RobotScriptApiImpl{webAddr: webAddr}
}
