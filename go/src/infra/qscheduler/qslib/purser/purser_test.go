package purser

import (
	"infra/qscheduler/qslib/types/account"
	"infra/qscheduler/qslib/types/task"
	"reflect"
	"testing"
)

func TestJobsAtPriority(t *testing.T) {
	t.Parallel()
	a1Req1 := &task.Request{AccountID: "a1", ID: "1"}
	a1Req2 := &task.Request{AccountID: "a1", ID: "2"}
	a1Req3 := &task.Request{AccountID: "a1", ID: "3"}

	a2Req1 := &task.Request{AccountID: "a2", ID: "4"}
	a2Req2 := &task.Request{AccountID: "a2", ID: "5"}

	a1R1 := &task.Running{Priority: 0, Request: a1Req1}
	a1R2 := &task.Running{Priority: 0, Request: a1Req2}
	a1R3 := &task.Running{Priority: 1, Request: a1Req3}

	a2R1 := &task.Running{Priority: 0, Request: a2Req1}
	a2R2 := &task.Running{Priority: account.FreeBucket, Request: a2Req2}

	balances := map[account.ID]account.Vector{
		"a1": {},
		"a2": {},
	}

	running := []*task.Running{a1R1, a1R2, a1R3, a2R1, a2R2}

	actual := countJobsPerPriorityPerAccount(running, balances)
	expected := map[account.ID]*account.IntVector{
		"a1": {2, 1, 0},
		"a2": {1, 0, 0},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected: %+v, actual: %+v", expected, actual)
	}
}
