package qslib

// The number of priorities that jobs may run at. For performance reasons,
// this is a compile-time constant. The time complexity of the scheduler scales
// linearly with the number of priorities, and it is unlikely that we need to
// support very many.
const NumPriorities = 3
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
func BestPriorityFor(quota_balance *QuotaVector) int {
	for priority, balance := range quota_balance {
		if balance > 0 {
			return priority
		}
	}
	return FreeBucket
}

func (account *QuotaAccount) Advance(
	elapsed_seconds float64,
	running_jobs QuotaVector) {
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
