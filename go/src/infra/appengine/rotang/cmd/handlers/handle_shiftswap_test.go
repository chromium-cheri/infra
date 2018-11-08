package handlers

import (
	"infra/appengine/rotang"
	"testing"
)

func TestShiftUserDiff(t *testing.T) {
	tests := []struct {
		name     string
		want     bool
		original *rotang.ShiftEntry
		update   *rotang.ShiftEntry
		user     rotang.ShiftMember
	}{{
		name: "Success update",
		want: true,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "toBeChanged@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			Comment:   "Swapping shifts",
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	}, {
		name: "No change",
		want: false,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "toBeChanged@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "toBeChanged@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	}, {
		name: "Member added",
		want: true,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	}, {
		name: "Member deleted",
		want: true,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	}, {
		name: "Member added twice",
		want: false,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	}, {
		name: "Added member not matching",
		want: false,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "Shift not matching",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	}, {
		name: "Added member changed entry",
		want: false,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "willBeChanged@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "wasChanged@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	}, {
		name: "Multiple entries deleted",
		want: false,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	}, {
		name: "Multiple user entries",
		want: false,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			Comment:   "Swapping shifts",
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	}, {
		name: "Order changed",
		want: false,
		original: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "test@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		update: &rotang.ShiftEntry{
			Name:      "MTV All Day",
			StartTime: midnight,
			EndTime:   midnight.Add(5 * fullDay),
			Comment:   "Swapping shifts",
			OnCall: []rotang.ShiftMember{
				{
					Email:     "notChanged2@test.com",
					ShiftName: "MTV All Day",
				}, {
					Email:     "notChanged1@test.com",
					ShiftName: "MTV All Day",
				},
			},
		},
		user: rotang.ShiftMember{
			Email:     "test@test.com",
			ShiftName: "MTV All Day",
		},
	},
	}

	for _, tst := range tests {
		if got, want := shiftUserDiff(tst.original, tst.update, tst.user), tst.want; got != want {
			t.Errorf("%s: shiftUserDiff(_, _, _, _) = %t want: %t, original: %v, update: %v", tst.name, got, want, tst.original, tst.update)
		}
	}
}
