package qslib

import (
	"testing"
)

func TestBestPriorityForZeroBalance(t *testing.T) {
	priority := BestPriorityFor(&QuotaVector{})
	if priority != FreeBucket {
		t.Fail()
	}
}

func TestBestPriorityForPositiveBalance(t *testing.T) {
	priority := BestPriorityFor(&QuotaVector{0, 1, 0})
	if priority != 1 {
		t.Fail()
	}
}

func TestAccountAdvanceWithNoOverflow(t *testing.T) {
	account := QuotaAccount{
		Id:         "",
		ChargeRate: QuotaVector{1, 2, 3},
		MaxBalance: QuotaVector{10, 10, 10},
	}

	account.Advance(2, QuotaVector{1, 1, 1})

	if (account.Balance != QuotaVector{0, 2, 4}) {
		t.Fail()
	}
}

func TestAccountAdvanceWithOverflow(t *testing.T) {
	// P0 bucket will start below max and reach max.
	// P1 bucket will have started above max already, but have spend that causes
	//    it to be pulled to a lower value still above max.
	// P2 bucket will have started above max, but have spend that causes it to be
	//    pulled below max, and then will recharge to reach max again.
	account := QuotaAccount{
		Id:         "",
		ChargeRate: QuotaVector{1, 1, 1},
		MaxBalance: QuotaVector{10, 10, 10},
		Balance:    QuotaVector{9.5, 12, 10.5},
	}

	account.Advance(1, QuotaVector{0, 1, 1})

	if (account.Balance != QuotaVector{10, 11, 10}) {
		t.Fail()
	}
}
