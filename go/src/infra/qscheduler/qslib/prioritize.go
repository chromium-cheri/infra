package qslib

import "sort"

type PrioritizedRequest struct {
	Priority int
	Request  *TaskRequest
}

// TODO: this function doesn't actually belong in this module, it should go
// with the account-updating code.
func countJobsPerPriorityPerAccount(running []*RunningTask, balances *map[AccountID]AccountBalance) map[AccountID]*QuotaIntVector {
	jobsPerPriorityPerAccount := make(map[AccountID]*QuotaIntVector)
	for key, _ := range *balances {
		jobsPerPriorityPerAccount[key] = &QuotaIntVector{}
	}

	for _, running := range running {
		_, ok := jobsPerPriorityPerAccount[running.Request.AccountID]
		if ok {
			priority := running.Priority
			if priority >= 0 && priority < FreeBucket {
				jobsPerPriorityPerAccount[running.Request.AccountID][priority]++
			}
		}
	}

	return jobsPerPriorityPerAccount
}

func demoteJobsBeyondFanout(prioritizedRequests []PrioritizedRequest, state *State, config *Config) {
	jobsPerAccount := make(map[AccountID]int)
	for accountID, _ := range state.Balances {
		jobsPerAccount[accountID] = 0
	}
	for _, running := range state.Running {
		count, ok := jobsPerAccount[running.Request.AccountID]
		if ok {
			jobsPerAccount[running.Request.AccountID] = count + 1
		}
	}

	for i, prioritizedRequest := range prioritizedRequests {
		accountID := prioritizedRequest.Request.AccountID
		count, ok := jobsPerAccount[accountID]
		if ok {
			accountConfig, ok := config.AccountConfigs[accountID]
			if ok {
				maxFanout := accountConfig.MaxFanout
				if maxFanout > 0 && count >= maxFanout {
					prioritizedRequests[i].Priority = FreeBucket
				}
			}
			jobsPerAccount[accountID] = count + 1
		}
	}
}

func PrioritizeRequests(state *State, config *Config) []PrioritizedRequest {
	prioritizedRequests := make([]PrioritizedRequest, len(state.RequestQueue))
	for i, request := range state.RequestQueue {
		priority := FreeBucket
		accountBalance, ok := state.Balances[request.AccountID]
		if ok {
			priority = BestPriorityFor(&accountBalance)
		}
		prioritizedRequests[i] = PrioritizedRequest{
			Priority: priority,
			Request:  request,
		}
	}

	// Comparison operator for PrioritizedRequest, which looks
	// at Priority, followed by EnqueueTime in case of tie.
	less := func(i, j int) bool {
		a := prioritizedRequests[i]
		b := prioritizedRequests[j]
		if a.Priority < b.Priority {
			return true
		}
		if a.Priority > b.Priority {
			return false
		}
		// Tiebreaker: enqueue time.
		return a.Request.EnqueueTime.Before(b.Request.EnqueueTime)
	}

	sort.SliceStable(prioritizedRequests, less)
	demoteJobsBeyondFanout(prioritizedRequests, state, config)
	sort.SliceStable(prioritizedRequests, less)
	return prioritizedRequests
}
