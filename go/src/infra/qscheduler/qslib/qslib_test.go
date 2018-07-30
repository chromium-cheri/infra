package qslib

import (
	"testing"
)

const actualExpect = "expected: %+v, actual: %+v"

func TestBestPriorityForZeroBalance(t *testing.T) {
	t.Parallel()
	expect := FreeBucket
	actual := BestPriorityFor(&QuotaVector{})

	if actual != expect {
		t.Errorf(actualExpect, expect, actual)
	}
}

func TestBestPriorityForPositiveBalance(t *testing.T) {
	t.Parallel()
	expect := 1
	actual := BestPriorityFor(&QuotaVector{0, 1, 0})

	if actual != expect {
		t.Errorf(actualExpect, expect, actual)
	}
}

func TestAccountAdvanceWithNoOverflow(t *testing.T) {
	t.Parallel()
	expect := QuotaVector{0, 2, 4}

	account := QuotaAccount{
		Id:         "",
		ChargeRate: QuotaVector{1, 2, 3},
		MaxBalance: QuotaVector{10, 10, 10},
	}
	account.Advance(2, QuotaVector{1, 1, 1})

	actual := account.Balance

	if actual != expect {
		t.Errorf(actualExpect, expect, actual)
	}
}

func TestAccountAdvanceWithOverflow(t *testing.T) {
	t.Parallel()
	expect := QuotaVector{10, 11, 10}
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
	actual := account.Balance

	if actual != expect {
		t.Errorf(actualExpect, expect, actual)
	}
}
