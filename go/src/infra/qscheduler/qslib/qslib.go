package qslib

import (
	"infra/qscheduler/qslib/scheduler"
	"infra/qscheduler/qslib/types"
)

func UpdateAndSchedule(state *types.State, config *types.Config,
	elaspedSeconds float64, output chan types.Mutater) {

	go scheduler.QuotaSchedule(state, config, output)
}
