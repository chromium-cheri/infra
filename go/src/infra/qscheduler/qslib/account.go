package qslib

// NumPriorities is the number of distinct priority buckets. For performance
// and code complexity reasons, this is a compile-time constant.
const NumPriorities = 3

// FreeBucket is the free priorty bucket, where jobs may run even if they have
// no quota account or have an empty quota account.
const FreeBucket = NumPriorities

type QuotaVector [NumPriorities]float64
type QuotaIntVector [NumPriorities]int
type AccountBalance QuotaVector

type AccountID string

type AccountConfig struct {
	ChargeRate QuotaVector
	MaxBalance QuotaVector
	MaxFanout  int
}

// BestPriorityFor determines the highest available priority for a quota
// account, given its balance. If the account is out of quota, this is
// the FreeBucket.
func BestPriorityFor(balance *AccountBalance) int {
	for priority, value := range balance {
		if value > 0 {
			return priority
		}
	}
	return FreeBucket
}

func (balance *AccountBalance) Advance(config *AccountConfig, elapsed_seconds float64, running_jobs QuotaVector) {
	for priority, value := range balance {
		value -= elapsed_seconds * running_jobs[priority]
		if value < config.MaxBalance[priority] {
			value += elapsed_seconds * config.ChargeRate[priority]
			if value > config.MaxBalance[priority] {
				value = config.MaxBalance[priority]
			}
		}
		balance[priority] = value
	}
}
