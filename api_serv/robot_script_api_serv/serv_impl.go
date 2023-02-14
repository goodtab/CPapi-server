package robot_script_api_serv

import (
	"jihulab.com/linksaas/proto-gen-go/robot_script_api"
)

type RobotScriptApiImpl struct {
	robot_script_api.UnimplementedRobotScriptApiServer
}

func NewRobotScriptApiImpl() *RobotScriptApiImpl {
	return &RobotScriptApiImpl{}
}
