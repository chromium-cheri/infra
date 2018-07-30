package qslib

// NumPriorities is the number of distinct priority buckets. For performance
// and code complexity reasons, this is a compile-time constant.
const NumPriorities = 3

// FreeBucket is the free priorty bucket, where jobs may run even if they have
// no quota account or have an empty quota account.
const FreeBucket = NumPriorities

type QuotaVector [NumPriorities]float64

type QuotaAccountId string

type QuotaAccount struct {
	Id         QuotaAccountId
	Balance    QuotaVector
	ChargeRate QuotaVector
	MaxBalance QuotaVector
}

// BestPriorityFor determines the highest available priority for a quota
// account, given its balance. If the account is out of quota, this is
// the FreeBucket.
func BestPriorityFor(balance *QuotaVector) int {
	for priority, value := range balance {
		if value > 0 {
			return priority
		}
	}
	return FreeBucket
}

func (account *QuotaAccount) Advance(elapsed_seconds float64, running_jobs QuotaVector) {
	for priority, value := range account.Balance {
		value -= elapsed_seconds * running_jobs[priority]
		if value < account.MaxBalance[priority] {
			value += elapsed_seconds * account.ChargeRate[priority]
			if value > account.MaxBalance[priority] {
				value = account.MaxBalance[priority]
			}
		}
		account.Balance[priority] = value
	}
}
