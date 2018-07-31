package qslib

// State represents the overall state of a quota scheduler worker pool,
// account set, and task queue. This is represented separately from
// configuration information. The state is expected to be updated frequently,
// on each scheduler tick.
type State struct {
	RequestQueue []*TaskRequest               // Requests that are waiting to be assigned to a worker.
	Running      []*RunningTask               // Requests that are running on a worker.
	Balances     map[AccountID]AccountBalance // Balance of all quota accounts for this pool.
}
