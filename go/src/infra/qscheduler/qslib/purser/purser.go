package purser

import (
	"infra/qscheduler/qslib/types/account"
	"infra/qscheduler/qslib/types/task"
	"infra/qscheduler/qslib/types"
)

func countJobsPerPriorityPerAccount(running []*task.Running, balances map[account.ID]account.Vector) map[account.ID]*account.IntVector {
	jobsPerPriorityPerAccount := make(map[account.ID]*account.IntVector)
	for key := range balances {
		jobsPerPriorityPerAccount[key] = &account.IntVector{}
	}

	for _, running := range running {
		_, ok := jobsPerPriorityPerAccount[running.Request.AccountID]
		if ok {
			priority := running.Priority
			if priority >= 0 && priority < account.FreeBucket {
				jobsPerPriorityPerAccount[running.Request.AccountID][priority]++
			}
		}
	}

	return jobsPerPriorityPerAccount
}

func UpdateAccounts(state *types.State, config *types.Config, elapsedSeconds float64) {
	jobsPerPriorityPerAccount := countJobsPerPriorityPerAccount(state.Running, state.Balances)
	for accountID, balance := range state.Balances {
		balance.Update(config.AccountConfigs[accountID], elapsedSeconds, jobsPerPriorityPerAccount[accountID])
	}
}
