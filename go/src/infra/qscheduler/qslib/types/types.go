package types

import (
	"infra/qscheduler/qslib/types/account"
	"infra/qscheduler/qslib/types/task"
	"infra/qscheduler/qslib/types/vector"
)

func NewConfig() *Config {
	return &Config{
		AccountConfigs: map[string]*account.Config{},
	}
}

func NewState() *State {
	return &State{
		Balances:     map[string]*vector.Vector{},
		RequestQueue: map[string]*task.Request{},
		Running:      []*task.Run{},
		Workers:      map[string]*Worker{},
	}
}
