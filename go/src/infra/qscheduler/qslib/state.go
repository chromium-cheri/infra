package qslib

type State struct {
	RequestQueue []*TaskRequest
	Running      []*RunningTask
	Balances     map[AccountID]AccountBalance
}
