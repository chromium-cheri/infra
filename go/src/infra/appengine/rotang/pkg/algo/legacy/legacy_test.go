package legacy

import (
	"testing"
	"time"

	"infra/appengine/rotang"
	"infra/appengine/rotang/pkg/jsoncfg"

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

func buildFromJSON(t *testing.T, json string) *rotang.Configuration {
	t.Helper()
	r, err := jsoncfg.BuildConfigurationFromJSON([]byte(json))
	if err != nil {
		t.Fatalf("jsoncfg.BuildConfigurationFromJSON() failed: %v", err)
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

func TestLegacyWithHistory(t *testing.T) {
	euLocation, err := time.LoadLocation("UTC")
	if err != nil {
		t.Fatalf("time.LoadLocation(%q) failed: %v", "UTC", err)
	}
	//	usLocation, err := time.LoadLocation("US/Pacific")
	//	if err != nil {
	//		t.Fatalf("time.LoadLocation(%q) failed: %v", "US/Pacific", err)
	//	}

	tests := []struct {
		name      string
		fail      bool
		cfg       *rotang.Configuration
		numShifts int
		current   []rotang.ShiftEntry
		want      []rotang.ShiftEntry
	}{{
		name:      "Schedule 4 entries",
		cfg:       buildFromJSON(t, minimalConfig),
		numShifts: 4,
		current: []rotang.ShiftEntry{
			{
				Name:      "MTV all day",
				StartTime: time.Time{},
				EndTime:   time.Time{}.Add(2 * time.Hour * 24),
				OnCall: []rotang.Member{
					{
						Email: "abtest@google.com",
						TZ:    *euLocation,
					},
				},
			}, {
				Name:      "MTV all day",
				StartTime: time.Time{}.Add(2 * time.Hour * 24),
				EndTime:   time.Time{}.Add(4 * time.Hour * 24),
				OnCall: []rotang.Member{
					{
						Email: "altest@google.com",
						TZ:    *euLocation,
					},
				},
			}, {
				Name:      "MTV all day",
				StartTime: time.Time{}.Add(4 * time.Hour * 24),
				EndTime:   time.Time{}.Add(6 * time.Hour * 24),
				OnCall: []rotang.Member{
					{
						Email: "awtest@google.com",
						TZ:    *euLocation,
					},
				},
			}, {
				Name:      "MTV all day",
				StartTime: time.Time{}.Add(6 * time.Hour * 24),
				EndTime:   time.Time{}.Add(8 * time.Hour * 24),
				OnCall: []rotang.Member{
					{
						Email: "abtest@google.com",
						TZ:    *euLocation,
					},
				},
			},
		},
		want: []rotang.ShiftEntry{
			{
				Name:      "MTV all day",
				StartTime: time.Time{}.Add(8 * time.Hour * 24),
				EndTime:   time.Time{}.Add(10 * time.Hour * 24),
				OnCall: []rotang.Member{
					{
						Email: "abtest@google.com",
						TZ:    *euLocation,
					},
				},
			}, {
				Name:      "MTV all day",
				StartTime: time.Time{}.Add(10 * time.Hour * 24),
				EndTime:   time.Time{}.Add(12 * time.Hour * 24),
				OnCall: []rotang.Member{
					{
						Email: "altest@google.com",
						TZ:    *euLocation,
					},
				},
			}, {
				Name:      "MTV all day",
				StartTime: time.Time{}.Add(12 * time.Hour * 24),
				EndTime:   time.Time{}.Add(14 * time.Hour * 24),
				OnCall: []rotang.Member{
					{
						Email: "awtest@google.com",
						TZ:    *euLocation,
					},
				},
			}, {
				Name:      "MTV all day",
				StartTime: time.Time{}.Add(14 * time.Hour * 24),
				EndTime:   time.Time{}.Add(16 * time.Hour * 24),
				OnCall: []rotang.Member{
					{
						Email: "abtest@google.com",
						TZ:    *euLocation,
					},
				},
			},
		},
	}}

	l := New()

	for _, tst := range tests {
		res, err := l.Generate(&tst.cfg.Config.Shifts, time.Now(), tst.current, tst.cfg.Rotation.Members, tst.numShifts)
		if got, want := (err != nil), tst.fail; got != want {
			t.Errorf("%s: Generate() = %t want: %t, err: %v", tst.name, got, want, err)
			continue
		}
		if err != nil {
			continue
		}
		if diff := pretty.Compare(tst.want, res); diff != "" {
			t.Errorf("%s: Generate() differs -want +got: %s", tst.name, diff)
		}
	}
}

func TestLegacyNoHistory(t *testing.T) {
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
		cfg       *rotang.Configuration
		numShifts int
		start     time.Time
		want      []rotang.ShiftEntry
	}{
		{
			name:      "Success 4 entries",
			numShifts: 4,
			cfg:       buildFromJSON(t, minimalConfig),
			want: []rotang.ShiftEntry{
				{
					Name:      "MTV all day",
					StartTime: time.Time{},
					EndTime:   time.Time{}.Add(2 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "abtest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(2 * time.Hour * 24),
					EndTime:   time.Time{}.Add(4 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "altest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(4 * time.Hour * 24),
					EndTime:   time.Time{}.Add(6 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "awtest@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(6 * time.Hour * 24),
					EndTime:   time.Time{}.Add(8 * time.Hour * 24),
					OnCall: []rotang.Member{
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
			want: []rotang.ShiftEntry{
				{
					Name:      "MTV all day",
					StartTime: time.Time{},
					EndTime:   time.Time{}.Add(2 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "abtest_us@google.com",
							TZ:    *usLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(2 * time.Hour * 24),
					EndTime:   time.Time{}.Add(4 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "altest_us@google.com",
							TZ:    *usLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(4 * time.Hour * 24),
					EndTime:   time.Time{}.Add(6 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "awtest_us@google.com",
							TZ:    *usLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(6 * time.Hour * 24),
					EndTime:   time.Time{}.Add(8 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "abtest_eu@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(8 * time.Hour * 24),
					EndTime:   time.Time{}.Add(10 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "abtest_other@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(10 * time.Hour * 24),
					EndTime:   time.Time{}.Add(12 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "altest_eu@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(12 * time.Hour * 24),
					EndTime:   time.Time{}.Add(14 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "altest_other@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(14 * time.Hour * 24),
					EndTime:   time.Time{}.Add(16 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "awtest_eu@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(16 * time.Hour * 24),
					EndTime:   time.Time{}.Add(18 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "awtest_other@google.com",
							TZ:    *euLocation,
						},
					},
				}, {
					Name:      "MTV all day",
					StartTime: time.Time{}.Add(18 * time.Hour * 24),
					EndTime:   time.Time{}.Add(20 * time.Hour * 24),
					OnCall: []rotang.Member{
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
			cfg: &rotang.Configuration{
				Config: rotang.Config{
					Shifts: rotang.ShiftConfig{
						StartTime:    mtvMidnight,
						Length:       2,
						ShiftMembers: 2,
						Shifts: []rotang.Shift{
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
				Rotation: rotang.Members{
					Members: []rotang.Member{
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
			want: []rotang.ShiftEntry{
				{
					Name:      "MTV shift",
					StartTime: time.Time{},
					EndTime:   time.Time{}.Add(2 * time.Hour * 24),
					OnCall: []rotang.Member{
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
					Name:      "Other shift",
					StartTime: time.Time{}.Add(12 * time.Hour),
					EndTime:   time.Time{}.Add(2*time.Hour*24 + 12*time.Hour),
					OnCall: []rotang.Member{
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
					Name:      "MTV shift",
					StartTime: time.Time{}.Add(2 * time.Hour * 24),
					EndTime:   time.Time{}.Add(4 * time.Hour * 24),
					OnCall: []rotang.Member{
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
					Name:      "Other shift",
					StartTime: time.Time{}.Add(2*time.Hour*24 + 12*time.Hour),
					EndTime:   time.Time{}.Add(4*time.Hour*24 + 12*time.Hour),
					OnCall: []rotang.Member{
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
					Name:      "MTV shift",
					StartTime: time.Time{}.Add(4 * time.Hour * 24),
					EndTime:   time.Time{}.Add(6 * time.Hour * 24),
					OnCall: []rotang.Member{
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
					Name:      "Other shift",
					StartTime: time.Time{}.Add(4*time.Hour*24 + 12*time.Hour),
					EndTime:   time.Time{}.Add(6*time.Hour*24 + 12*time.Hour),
					OnCall: []rotang.Member{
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
			cfg: &rotang.Configuration{
				Config: rotang.Config{
					Shifts: rotang.ShiftConfig{
						StartTime:    mtvMidnight,
						Length:       2,
						ShiftMembers: 2,
						Shifts: []rotang.Shift{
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
				Rotation: rotang.Members{
					Members: []rotang.Member{
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
							OOO: []rotang.OOO{
								{
									Start:    time.Time{}.Add(4 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "OOO - For a few hours.",
								},
							},
						}, {
							Email: "bbtest@google.com",
							TZ:    *euLocation,
							OOO: []rotang.OOO{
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
			want: []rotang.ShiftEntry{
				{
					Name:      "MTV shift",
					StartTime: time.Time{},
					EndTime:   time.Time{}.Add(2 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "bbtest@google.com",
							TZ:    *euLocation,
							OOO: []rotang.OOO{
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
					Name:      "Other shift",
					StartTime: time.Time{}.Add(12 * time.Hour),
					EndTime:   time.Time{}.Add(2*time.Hour*24 + 12*time.Hour),
					OnCall: []rotang.Member{
						{
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
							OOO: []rotang.OOO{
								{
									Start:    time.Time{}.Add(4 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "OOO - For a few hours.",
								},
							},
						},
					},
				}, {
					Name:      "MTV shift",
					StartTime: time.Time{}.Add(2 * time.Hour * 24),
					EndTime:   time.Time{}.Add(4 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "bbtest@google.com",
							TZ:    *euLocation,
							OOO: []rotang.OOO{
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
					Name:      "Other shift",
					StartTime: time.Time{}.Add(2*time.Hour*24 + 12*time.Hour),
					EndTime:   time.Time{}.Add(4*time.Hour*24 + 12*time.Hour),
					OnCall: []rotang.Member{
						{
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
							OOO: []rotang.OOO{
								{
									Start:    time.Time{}.Add(4 * time.Hour),
									Duration: 2 * time.Hour,
									Comment:  "OOO - For a few hours.",
								},
							},
						},
					},
				}, {
					Name:      "MTV shift",
					StartTime: time.Time{}.Add(4 * time.Hour * 24),
					EndTime:   time.Time{}.Add(6 * time.Hour * 24),
					OnCall: []rotang.Member{
						{
							Email: "bbtest@google.com",
							TZ:    *euLocation,
							OOO: []rotang.OOO{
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
					Name:      "Other shift",
					StartTime: time.Time{}.Add(4*time.Hour*24 + 12*time.Hour),
					EndTime:   time.Time{}.Add(6*time.Hour*24 + 12*time.Hour),
					OnCall: []rotang.Member{
						{
							Email: "ddtest@google.com",
							TZ:    *euLocation,
						},
						{
							Email: "aatest@google.com",
							TZ:    *euLocation,
							OOO: []rotang.OOO{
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

	l := New()

	for _, tst := range tests {
		res, err := l.Generate(&tst.cfg.Config.Shifts, tst.start, nil, tst.cfg.Rotation.Members, tst.numShifts)
		if got, want := (err != nil), tst.fail; got != want {
			t.Errorf("%s: Generate() = %t want: %t, err: %v", tst.name, got, want, err)
			continue
		}
		if err != nil {
			continue
		}
		if diff := pretty.Compare(tst.want, res); diff != "" {
			t.Errorf("%s: Generate() differs -want +got: %s", tst.name, diff)
		}
	}
}
