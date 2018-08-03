package main

import "time"
import "github.com/golang/protobuf/ptypes"
import (
	"infra/qscheduler/qslib/simulation"
	"infra/qscheduler/qslib/types"
	"infra/qscheduler/qslib/types/account"
	"infra/qscheduler/qslib/types/vector"
)

func main() {
	qConfig := types.NewConfig()
	qConfig.AccountConfigs["a1"] = &account.Config{
		ChargeRate: vector.New(2, 2, 2),
		MaxBalance: vector.New(10, 10, 10),
		MaxFanout:  3,
	}
	qConfig.AccountConfigs["a2"] = &account.Config{
		ChargeRate: vector.New(0, 2, 2),
		MaxBalance: vector.New(10, 10, 10),
		MaxFanout:  5,
	}

	config := simulation.Config{
		NumWorkers: 10,
		QsConfig:   types.NewConfig(),
		Workloads: []*simulation.Workload{
			&simulation.Workload{
				Num:            4,
				CyclesPerImage: 2,
				AccountId:      "a1",
				Period:         ptypes.DurationProto(time.Duration(time.Minute)),
				Duration:       ptypes.DurationProto(time.Duration(2 * time.Minute)),
			},
			&simulation.Workload{
				Num:            6,
				CyclesPerImage: 1,
				AccountId:      "a2",
				Period:         ptypes.DurationProto(time.Duration(2 * time.Minute)),
				Duration:       ptypes.DurationProto(time.Duration(2 * time.Minute)),
			},
		},
	}
	simulation.RunSimulation(config, time.Duration(20*time.Minute))
}
