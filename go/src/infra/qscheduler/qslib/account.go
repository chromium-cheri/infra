package qslib

// NumPriorities is the number of distinct priority buckets. For performance
// and code complexity reasons, this is a compile-time constant.
const NumPriorities = 3

// FreeBucket is the free priorty bucket, where jobs may run even if they have
// no quota account or have an empty quota account.
const FreeBucket = NumPriorities

// QuotaVector is a NumPriorities-length float array, used to store things like
// account balances or charge rates.
type QuotaVector [NumPriorities]float64

// QuotaIntVector is the integer equivalent of QuotaVector, to store things
// like per-bucket counts.
type QuotaIntVector [NumPriorities]int

// AccountBalance represents the amount of quota in various priority buckets
// that is currently available to a quota account.
type AccountBalance QuotaVector

// AccountID is an opaque globally unique identifier for a quota account.
type AccountID string

// AccountConfig represents per-quota-account configuration information, such
// as the recharge parameters. This does not represent anything about the
// current state of an account.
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

// Advance update the state of a quota account, based on its recharge
// parameters, the number of elapsedSeconds since the last update, and
// the number of currently runningJobs for that account at the different
// priority levels.
func (balance *AccountBalance) Advance(config *AccountConfig, elapsedSeconds float64, runningJobs QuotaIntVector) {
	for priority, value := range balance {
		value -= elapsedSeconds * float64(runningJobs[priority])
		if value < config.MaxBalance[priority] {
			value += elapsedSeconds * config.ChargeRate[priority]
			if value > config.MaxBalance[priority] {
				value = config.MaxBalance[priority]
			}
		}
		balance[priority] = value
	}
}
