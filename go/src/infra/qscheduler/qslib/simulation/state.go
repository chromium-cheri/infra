package simulation

import "infra/qscheduler/qslib/types/task"

type Generator struct {
	Labels task.LabelSet
}

type Task struct {
	ElapsedSeconds float64
}

type Worker struct {
}
