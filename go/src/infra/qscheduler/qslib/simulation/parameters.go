package simulation

import (
	"infra/qscheduler/qslib/types/account"
)

type Account struct {
	Config account.Config
	Name   string
	ID     account.ID
}

type WorkLoad struct {
	TasksPerCycle       int
	CyclesPerLabel      int
	TaskDurationSeconds float64
	CyclePeriodSeconds  float64
	AccountID           account.ID
}

type Parameters struct {
	Accounts  []Account
	Workers   int
	WorkLoads []WorkLoad
}
