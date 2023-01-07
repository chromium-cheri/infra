package interfaces

import (
	"context"
)

// Config type
type ConfigType string

// TestExecutionConfigInterface defines the contract an execution config will have to satisfy.
type TestExecutionConfigInterface interface {
	GetConfigType() ConfigType
	GenerateConfigs(context.Context) error
	Execute(context.Context, StateKeeperInterface) error
}

// AbstractTestExecutionConfig satisfies the config requirement that is common to all.
type AbstractTestExecutionConfig struct {
	configType ConfigType
}

func NewAbstractTestExecutionConfig(configType ConfigType) AbstractTestExecutionConfig {
	return AbstractTestExecutionConfig{configType: configType}
}

func (absConfig *AbstractTestExecutionConfig) GetConfigType() ConfigType {
	return ConfigType(absConfig.configType)
}

// ContainerConfigInterface defines the contract container config will have to satisfy.
type ContainerConfigInterface interface {
	GetContainer(contType ContainerType) (ContainerInterface, error)
}

// ExecutorConfigInterface defines the contract an executor config will have to satisfy.
type ExecutorConfigInterface interface {
	GetExecutor(execType ExecutorType) (ExecutorInterface, error)
}

// CommandConfigInterface defines the contract a command config will have to satisfy.
type CommandConfigInterface interface {
	GetCommand(CommandType, ExecutorType) (CommandInterface, error)
}
