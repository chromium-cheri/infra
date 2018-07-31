package qslib

import (
	"reflect"
	"testing"
	"time"
)

func TestPrioritizeOneTaskWithQuota(t *testing.T) {
	t.Parallel()
	request := TaskRequest{AccountID: "a1", ID: "t1"}
	state := State{
		Balances:     map[AccountID]AccountBalance{"a1": AccountBalance{1, 0, 0}},
		RequestQueue: []*TaskRequest{&request},
	}
	config := Config{}
	actual := PrioritizeRequests(&state, &config)
	expected := []PrioritizedRequest{
		PrioritizedRequest{Priority: 0, Request: &request},
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected: %+v, actual: %+v", expected, actual)
	}
}

func TestPrioritizeOneTaskWithoutQuota(t *testing.T) {
	t.Parallel()
	request := TaskRequest{ID: "t1"}
	state := State{
		RequestQueue: []*TaskRequest{&request},
	}
	actual := PrioritizeRequests(&state, &Config{})
	expected := []PrioritizedRequest{
		PrioritizedRequest{Priority: FreeBucket, Request: &request},
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected: %+v, actual: %+v", expected, actual)
	}
}

func TestPrioritizeWithEnqueueTimeTieBreaker(t *testing.T) {
	t.Parallel()
	earlier := time.Time{}
	later := earlier.Add(10 * time.Second)
	earlyRequest := TaskRequest{AccountID: "a1", ID: "t1", EnqueueTime: earlier}
	lateRequest := TaskRequest{AccountID: "a1", ID: "t1", EnqueueTime: later}
	state := State{
		Balances:     map[AccountID]AccountBalance{"a1": AccountBalance{1, 0, 0}},
		RequestQueue: []*TaskRequest{&lateRequest, &earlyRequest},
	}
	actual := PrioritizeRequests(&state, &Config{})
	expected := []PrioritizedRequest{
		PrioritizedRequest{Priority: 0, Request: &earlyRequest},
		PrioritizedRequest{Priority: 0, Request: &lateRequest},
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected: %+v, actual: %+v", expected, actual)
	}
}

// TODO: this test doesn't belong in this module, it should move to along
// with the function it is testing.
func TestJobsAtPriority(t *testing.T) {
	t.Parallel()
	a1Req1 := &TaskRequest{AccountID: "a1", ID: "1"}
	a1Req2 := &TaskRequest{AccountID: "a1", ID: "2"}
	a1Req3 := &TaskRequest{AccountID: "a1", ID: "3"}

	a2Req1 := &TaskRequest{AccountID: "a2", ID: "4"}
	a2Req2 := &TaskRequest{AccountID: "a2", ID: "5"}

	a1R1 := &RunningTask{Priority: 0, Request: a1Req1}
	a1R2 := &RunningTask{Priority: 0, Request: a1Req2}
	a1R3 := &RunningTask{Priority: 1, Request: a1Req3}

	a2R1 := &RunningTask{Priority: 0, Request: a2Req1}
	a2R2 := &RunningTask{Priority: FreeBucket, Request: a2Req2}

	balances := map[AccountID]AccountBalance{
		"a1": AccountBalance{},
		"a2": AccountBalance{},
	}

	running := []*RunningTask{a1R1, a1R2, a1R3, a2R1, a2R2}

	actual := countJobsPerPriorityPerAccount(running, &balances)
	expected := map[AccountID]*QuotaIntVector{
		"a1": &QuotaIntVector{2, 1, 0},
		"a2": &QuotaIntVector{1, 0, 0},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected: %+v, actual: %+v", expected, actual)
	}
}

func TestDemoteJobsBeyondFanout(t *testing.T) {
	t.Parallel()
	config := &Config{
		AccountConfigs: map[AccountID]AccountConfig{
			"a1": AccountConfig{MaxFanout: 3},
			"a2": AccountConfig{},
		},
	}
	running := []*RunningTask{
		&RunningTask{Priority: 0, Request: &TaskRequest{AccountID: "a1", ID: "1"}},
		&RunningTask{Priority: 0, Request: &TaskRequest{AccountID: "a1", ID: "2"}},
		&RunningTask{Priority: 0, Request: &TaskRequest{AccountID: "a2", ID: "3"}},
		&RunningTask{Priority: FreeBucket, Request: &TaskRequest{AccountID: "a3", ID: "4"}},
	}
	r1 := TaskRequest{AccountID: "a1", ID: "5"}
	r2 := TaskRequest{AccountID: "a1", ID: "6"}
	r3 := TaskRequest{AccountID: "a2", ID: "7"}
	r4 := TaskRequest{AccountID: "a3", ID: "8"}
	requestQueue := []*TaskRequest{&r1, &r2, &r3, &r4}
	state := &State{
		Balances: map[AccountID]AccountBalance{
			"a1": AccountBalance{},
			"a2": AccountBalance{},
		},
		RequestQueue: requestQueue,
		Running:      running,
	}

	prioritizedRequests := []PrioritizedRequest{
		PrioritizedRequest{Priority: 0, Request: &r1},
		PrioritizedRequest{Priority: 0, Request: &r2},
		PrioritizedRequest{Priority: 0, Request: &r3},
		PrioritizedRequest{Priority: FreeBucket, Request: &r4},
	}

	expected := []PrioritizedRequest{
		PrioritizedRequest{Priority: 0, Request: &r1},
		PrioritizedRequest{Priority: FreeBucket, Request: &r2},
		PrioritizedRequest{Priority: 0, Request: &r3},
		PrioritizedRequest{Priority: FreeBucket, Request: &r4},
	}

	demoteJobsBeyondFanout(prioritizedRequests, state, config)

	actual := prioritizedRequests
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected: %+v, actual: %+v", expected, actual)
	}
}

// Run a thorough test of the full set of prioritization behaviors.
func TestPrioritize(t *testing.T) {
	t.Parallel()
	// Setup common variables.
	a1 := AccountID("a1")
	a2 := AccountID("a2")
	a3 := AccountID("a3")
	a4 := AccountID("a4")
	// A1: Account with P0 quota, fanout limit 3.
	a1Balance := AccountBalance{1, 0, 0}
	a1Config := AccountConfig{MaxFanout: 3}
	// A2: Account with P1 quota, no fanout limit.
	a2Balance := AccountBalance{0, 1, 0}
	a2Config := AccountConfig{}
	// A3: Account with not quota.
	a3Balance := AccountBalance{}
	a3Config := AccountConfig{}
	// A4: Invalid / nonexistant account.
	balances := map[AccountID]AccountBalance{
		a1: a1Balance,
		a2: a2Balance,
		a3: a3Balance,
	}

	// 6 Jobs are already running. 2 for A1, 2 for A2, 1 for each of A3, A4
	running1 := RunningTask{Priority: 0, Request: &TaskRequest{AccountID: a1}}
	running2 := RunningTask{Priority: 0, Request: &TaskRequest{AccountID: a1}}
	running3 := RunningTask{Priority: 1, Request: &TaskRequest{AccountID: a2}}
	running4 := RunningTask{Priority: 1, Request: &TaskRequest{AccountID: a2}}
	running5 := RunningTask{Priority: 3, Request: &TaskRequest{AccountID: a3}}
	running6 := RunningTask{Priority: 3, Request: &TaskRequest{AccountID: a4}}
	running := []*RunningTask{
		&running1,
		&running2,
		&running3,
		&running4,
		&running5,
		&running6,
	}

	earliestTime := time.Now()
	// 6 Jobs are requested. 3 for A1, 1 for each of the remaining

	// A3's requests are the earliest, and 1 second apart.
	request1 := TaskRequest{AccountID: a1, EnqueueTime: earliestTime, ID: "1"}
	request2 := TaskRequest{AccountID: a1, EnqueueTime: earliestTime.Add(time.Second), ID: "2"}
	request3 := TaskRequest{AccountID: a1, EnqueueTime: earliestTime.Add(2 * time.Second), ID: "3"}
	// The remaining requests are later by 1 second each.
	request4 := TaskRequest{AccountID: a2, EnqueueTime: earliestTime.Add(3 * time.Second), ID: "4"}
	request5 := TaskRequest{AccountID: a3, EnqueueTime: earliestTime.Add(4 * time.Second), ID: "5"}
	request6 := TaskRequest{AccountID: a4, EnqueueTime: earliestTime.Add(5 * time.Second), ID: "6"}

	// Requests in the slice are not in this order though, they are in arbitrary
	// order.
	requests := []*TaskRequest{
		&request6,
		&request1,
		&request3,
		&request2,
		&request4,
		&request5,
	}

	state := &State{
		Balances:     balances,
		Running:      running,
		RequestQueue: requests,
	}

	config := &Config{
		AccountConfigs: map[AccountID]AccountConfig{
			a1: a1Config,
			a2: a2Config,
			a3: a3Config,
		},
	}

	// Expectation:
	expected := []PrioritizedRequest{
		// A1 gets one additional job at P0, prior to overflowing fanout.
		PrioritizedRequest{Priority: 0, Request: &request1},
		// A2 gets a P1 job.
		PrioritizedRequest{Priority: 1, Request: &request4},
		// Remaining jobs are all in the free bucket, ordered by enqueue time.
		PrioritizedRequest{Priority: FreeBucket, Request: &request2},
		PrioritizedRequest{Priority: FreeBucket, Request: &request3},
		PrioritizedRequest{Priority: FreeBucket, Request: &request5},
		PrioritizedRequest{Priority: FreeBucket, Request: &request6},
	}

	actual := PrioritizeRequests(state, config)

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected: %+v, actual: %+v", expected, actual)
	}
}
