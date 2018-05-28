package algo

import (
	"testing"
	"time"

	"infra/appengine/rota-ng/backend/rota"

	"github.com/kylelemons/godebug/pretty"
)

const (
	minimalConfig = `
{
  "rotation_config": {
    "calendar_name": "test_test@group.calendar.google.com",
    "event_description": "Build sheriffs for the android platform.",
    "event_title": "Chrome on Android Build Sheriff",
    "people_per_rotation": 1,
    "public_name": "android",
    "reminder_email_body": "This is a friendly reminder that you are currently scheduled as a Chrome on Android build sheriff for %s.",
    "reminder_email_subject": "Chrome on Android build sheriff reminder",
    "rotation_length": 2
  },
  "rotation_list_other": {
    "person": [
      {
        "email_address": "abtest@google.com"
      },
      {
         "email_address": "altest@google.com"
      },
      {
        "email_address": "awtest@google.com"
      }
		]
	}
}`

	usEuOther = `
{
  "rotation_config": {
    "calendar_name": "test_test@group.calendar.google.com",
    "event_description": "Build sheriffs for the android platform.",
    "event_title": "Chrome on Android Build Sheriff",
    "people_per_rotation": 1,
    "public_name": "android",
    "reminder_email_body": "This is a friendly reminder that you are currently scheduled as a Chrome on Android build sheriff for %s.",
    "reminder_email_subject": "Chrome on Android build sheriff reminder",
    "rotation_length": 2
  },
  "rotation_list_other": {
    "person": [
      {
        "email_address": "abtest_other@google.com"
      },
      {
         "email_address": "altest_other@google.com"
      },
      {
        "email_address": "awtest_other@google.com"
      }
		]
	},
  "rotation_list_default": {
    "person": [
      {
        "email_address": "abtest_eu@google.com"
      },
      {
         "email_address": "altest_eu@google.com"
      },
      {
        "email_address": "awtest_eu@google.com"
      }
		]
	},
  "rotation_list_pacific": {
    "person": [
      {
        "email_address": "abtest_us@google.com"
      },
      {
         "email_address": "altest_us@google.com"
      },
      {
        "email_address": "awtest_us@google.com"
      }
		]
	}
}`
)

func buildFromJSON(t *testing.T, json string) *rota.RotaConfiguration {
	t.Helper()
	r, err := rota.BuildConfigurationFromJSON([]byte(json))
	if err != nil {
		t.Fatalf("rota.BuildConfigurationFromJSON() failed: %v", err)
	}
	return r
}

var mtvMidnight = func() time.Time {
	t, err := time.Parse(time.RFC822, "02 Jan 06 00:00 PDT")
	if err != nil {
		panic(err)
	}
	return t
}()

func TestLegacy(t *testing.T) {
	euLocation, err := time.LoadLocation("UTC")
	if err != nil {
		t.Fatalf("time.LoadLocation(%q) failed: %v", "UTC", err)
	}
	usLocation, err := time.LoadLocation("US/Pacific")
	if err != nil {
		t.Fatalf("time.LoadLocation(%q) failed: %v", "US/Pacific", err)
	}

	tests := []struct {
		name      string
		fail      bool
		cfg       *rota.RotaConfiguration
		numShifts int
		start     time.Time
		want      []rota.ShiftEntry
	}{
		{
			name:      "Sucess 3 entries",
			numShifts: 4,
			cfg:       buildFromJSON(t, minimalConfig),
			want: []rota.ShiftEntry{
				{
					StartTime: time.Time{},
					EndTime:   time.Time{}.Add(2 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "abtest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(2 * time.Hour * 24),
					EndTime:   time.Time{}.Add(4 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "altest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(4 * time.Hour * 24),
					EndTime:   time.Time{}.Add(6 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "awtest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(6 * time.Hour * 24),
					EndTime:   time.Time{}.Add(8 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "abtest@google.com",
							TZ:    *euLocation,
						},
					},
				},
			},
		}, {
			name:      "MixedLists",
			numShifts: 10,
			cfg:       buildFromJSON(t, usEuOther),
			want: []rota.ShiftEntry{
				{
					StartTime: time.Time{},
					EndTime:   time.Time{}.Add(2 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "abtest_us@google.com",
							TZ:    *usLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(2 * time.Hour * 24),
					EndTime:   time.Time{}.Add(4 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "altest_us@google.com",
							TZ:    *usLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(4 * time.Hour * 24),
					EndTime:   time.Time{}.Add(6 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "awtest_us@google.com",
							TZ:    *usLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(6 * time.Hour * 24),
					EndTime:   time.Time{}.Add(8 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "abtest_eu@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(8 * time.Hour * 24),
					EndTime:   time.Time{}.Add(10 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "abtest_other@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(10 * time.Hour * 24),
					EndTime:   time.Time{}.Add(12 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "altest_eu@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(12 * time.Hour * 24),
					EndTime:   time.Time{}.Add(14 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "altest_other@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(14 * time.Hour * 24),
					EndTime:   time.Time{}.Add(16 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "awtest_eu@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(16 * time.Hour * 24),
					EndTime:   time.Time{}.Add(18 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "awtest_other@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(18 * time.Hour * 24),
					EndTime:   time.Time{}.Add(20 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "abtest_us@google.com",
							TZ:    *usLocation,
						},
					},
				},
			},
		}, {
			name:      "Split shift",
			numShifts: 3,
			cfg: &rota.RotaConfiguration{
				Config: rota.Config{
					Shifts: rota.ShiftConfig{
						StartTime:    mtvMidnight,
						Length:       2,
						ShiftMembers: 2,
						Shifts: []rota.Shift{
							{
								Name:     "MTV shift",
								Duration: time.Hour * 12,
							}, {
								Name:     "Other shift",
								Duration: time.Hour * 12,
							},
						},
					},
				},
				Rotation: rota.Members{
					Members: []rota.Member{
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
						}, {
							Email: "bbtest@google.com",
							TZ:    *euLocation,
						}, {
							Email: "cctest@google.com",
							TZ:    *euLocation,
						}, {
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
					},
				},
			},
			want: []rota.ShiftEntry{
				{
					StartTime: time.Time{},
					EndTime:   time.Time{}.Add(2 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "bbtest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Idx:       1,
					StartTime: time.Time{}.Add(12 * time.Hour),
					EndTime:   time.Time{}.Add(2*time.Hour*24 + 12*time.Hour),
					OnCall: []rota.Member{
						{
							Email: "cctest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(2 * time.Hour * 24),
					EndTime:   time.Time{}.Add(4 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "bbtest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Idx:       1,
					StartTime: time.Time{}.Add(2*time.Hour*24 + 12*time.Hour),
					EndTime:   time.Time{}.Add(4*time.Hour*24 + 12*time.Hour),
					OnCall: []rota.Member{
						{
							Email: "cctest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					StartTime: time.Time{}.Add(4 * time.Hour * 24),
					EndTime:   time.Time{}.Add(6 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "bbtest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Idx:       1,
					StartTime: time.Time{}.Add(4*time.Hour*24 + 12*time.Hour),
					EndTime:   time.Time{}.Add(6*time.Hour*24 + 12*time.Hour),
					OnCall: []rota.Member{
						{
							Email: "cctest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
					},
				},
			},
		}, {
			name:      "Personal Outage",
			numShifts: 3,
			cfg: &rota.RotaConfiguration{
				Config: rota.Config{
					Shifts: rota.ShiftConfig{
						StartTime:    mtvMidnight,
						Length:       2,
						ShiftMembers: 2,
						Shifts: []rota.Shift{
							{
								Name:     "MTV shift",
								Duration: time.Hour * 12,
							}, {
								Name:     "Other shift",
								Duration: time.Hour * 12,
							},
						},
					},
				},
				Rotation: rota.Members{
					Members: []rota.Member{
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
							OOO: []rota.OOO{
								{
									Start:    time.Time{}.Add(4 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "OOO - For a few hours.",
								},
							},
						}, {
							Email: "bbtest@google.com",
							TZ:    *euLocation,
							OOO: []rota.OOO{
								{
									Start:    time.Time{}.Add(14 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "Not during shift",
								},
							},
						}, {
							Email: "cctest@google.com",
							TZ:    *euLocation,
						}, {
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
					},
				},
			},
			want: []rota.ShiftEntry{
				{
					StartTime: time.Time{},
					EndTime:   time.Time{}.Add(2 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "bbtest@google.com",
							TZ:    *euLocation,
							OOO: []rota.OOO{
								{
									Start:    time.Time{}.Add(14 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "Not during shift",
								},
							},
						},
						{
							Email: "cctest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Idx:       1,
					StartTime: time.Time{}.Add(12 * time.Hour),
					EndTime:   time.Time{}.Add(2*time.Hour*24 + 12*time.Hour),
					OnCall: []rota.Member{
						{
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
							OOO: []rota.OOO{
								{
									Start:    time.Time{}.Add(4 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "OOO - For a few hours.",
								},
							},
						},
					},
				}, {
					StartTime: time.Time{}.Add(2 * time.Hour * 24),
					EndTime:   time.Time{}.Add(4 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "bbtest@google.com",
							TZ:    *euLocation,
							OOO: []rota.OOO{
								{
									Start:    time.Time{}.Add(14 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "Not during shift",
								},
							},
						},
						{
							Email: "cctest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Idx:       1,
					StartTime: time.Time{}.Add(2*time.Hour*24 + 12*time.Hour),
					EndTime:   time.Time{}.Add(4*time.Hour*24 + 12*time.Hour),
					OnCall: []rota.Member{
						{
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
							OOO: []rota.OOO{
								{
									Start:    time.Time{}.Add(4 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "OOO - For a few hours.",
								},
							},
						},
					},
				}, {
					StartTime: time.Time{}.Add(4 * time.Hour * 24),
					EndTime:   time.Time{}.Add(6 * time.Hour * 24),
					OnCall: []rota.Member{
						{
							Email: "bbtest@google.com",
							TZ:    *euLocation,
							OOO: []rota.OOO{
								{
									Start:    time.Time{}.Add(14 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "Not during shift",
								},
							},
						},
						{
							Email: "cctest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Idx:       1,
					StartTime: time.Time{}.Add(4*time.Hour*24 + 12*time.Hour),
					EndTime:   time.Time{}.Add(6*time.Hour*24 + 12*time.Hour),
					OnCall: []rota.Member{
						{
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
							OOO: []rota.OOO{
								{
									Start:    time.Time{}.Add(4 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "OOO - For a few hours.",
								},
							},
						},
					},
				},
			},
		},
	}

	for _, tst := range tests {
		res, err := Legacy(&tst.cfg.Config.Shifts, tst.start, nil, tst.cfg.Rotation.Members, tst.numShifts)
		if got, want := (err != nil), tst.fail; got != want {
			t.Errorf("%s: Legacy() = %t want: %t, err: %v", tst.name, got, want, err)
			continue
		}
		if err != nil {
			continue
		}
		if diff := pretty.Compare(tst.want, res); diff != "" {
			t.Errorf("Legacy() differs -want +got: %s", diff)
		}
	}
}
