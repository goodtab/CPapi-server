package bg_runner_core

import "go.uber.org/zap"

type BackGroundTask interface {
	TaskType() string
	Execute(logger *zap.Logger) error
	NewInstance(jsonData []byte) (BackGroundTask, error)
}
