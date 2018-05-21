package app

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"infra/appengine/rota-ng/backend/rota"
	"infra/appengine/rota-ng/backend/store"

	"github.com/kylelemons/godebug/pretty"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/server/router"
)

const (
	pacificTZ    = "US/Pacific"
	euTZ         = "UTC"
	jsonRotation = `
		{
			"rotation_config": {
					"calendar_name": "testCalendarLink@testland.com",
					"event_description": "Test description",
					"event_title": "Upload test",
					"owners": [
						"leowner@google.com"
					],
					"people_per_rotation": 1,
					"reminder_email_body": "Some reminder",
					"reminder_email_subject": "Chrome OS build sheriff reminder",
					"reminder_email_advance_days": 2,
					"rotation_length": 5,
					"strict_title": true,
					"temporarily_removed": {
						"email_address": "superadmin@google.com",
						"full_name": "Super Admin"
					}
				},
				"rotation_list_pacific": {
					"person": [
						{
							"email_address": "letestbot@google.com",
							"full_name": "French Test Bot"
						},
						{
							"email_address": "testsheriff@google.com",
							"full_name": "Test Sheriff"
						},
						{
							"email_address": "anothersheriff@google.com",
							"full_name": "Yet Another Test Sheriff"
						}
					]
				}
		}`
	codesearchRotation = `
		{
			"rotation_config": [
				{
					"calendar_name": "testCalendarLink@testland.com",
					"event_description": "Triage for Codesearch Issues.",
					"event_title": "ChOps DevX Codesearch Triage Rotation.",
					"owners": [
						"test+one@google.com",
						"theboss@google.com"
					],
					"people_per_rotation": 1,
					"reminder_email_advance_days": 2,
					"reminder_email_body": "This is a friendly reminder that you are the Codesearch bug triager for %s. Please do daily bug triage of http://go/cr-cs-triage.",
					"reminder_email_subject": "ChOps DevX Codesearch Triage reminder",
					"rotation_length": 5,
					"strict_title": true
				}
			],
			"rotation_list_default": {
				"person": [
					{
						"email_address": "test+one@google.com",
						"full_name": "Test Bot"
					},
					{
						"email_address": "test+two@google.com",
						"full_name": "Test Sheriff"
					},
					{
						"email_address": "test+three@google.com",
						"full_name": "Yet Another Test Sheriff"
					},
					{
						"email_address": "test+four@google.com",
						"full_name": "Another codesearch wiz"
					}
				]
			}
		}`
)

func newTestContext() context.Context {
	ctx := gaetesting.TestingContext()
	testing := datastore.GetTestable(ctx)
	testing.Consistent(true)
	testing.AutoIndex(true)
	return ctx
}

func getRequest(url string) *http.Request {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		panic(err)
	}
	return req
}

func TestHandleRoot(t *testing.T) {
	ctx := newTestContext()
	ctxCancel, cancel := context.WithCancel(ctx)
	cancel()

	tests := []struct {
		name string
		ctx  *router.Context
		want int
	}{
		{
			name: "Simple success",
			ctx: &router.Context{
				Context: ctx,
				Writer:  httptest.NewRecorder(),
				Request: getRequest("/"),
			},
			want: http.StatusOK,
		}, {
			name: "Context Cancelled",
			ctx: &router.Context{
				Context: ctxCancel,
				Writer:  httptest.NewRecorder(),
				Request: getRequest("/"),
			},
			want: http.StatusInternalServerError,
		},
	}

	for _, tst := range tests {
		handleRoot(tst.ctx)
		if got, want := tst.ctx.Writer.(*httptest.ResponseRecorder).Code, tst.want; got != want {
			t.Errorf("%s: handleRoot(ctx) = %d want: %d", tst.name, got, want)
		}
	}
}

const rotaSeparator = `&rota.RotaConfiguration`

func TestHandleList(t *testing.T) {
	ctx := newTestContext()
	ctxCancel, cancel := context.WithCancel(ctx)
	cancel()

	tests := []struct {
		name string
		fail bool
		ctx  *router.Context
		put  []rota.RotaConfiguration
	}{
		{
			name: "Single entry",
			ctx: &router.Context{
				Context: ctx,
				Writer:  httptest.NewRecorder(),
				Request: getRequest("/list"),
			},
			put: []rota.RotaConfiguration{
				{
					Config: rota.Config{
						Description:    "Test description",
						Name:           "Sheriff Oncall Rotation",
						ShiftMembers:   1,
						Calendar:       "testCalendarLink@testland.com",
						DaysToSchedule: 10,
						Email: rota.Email{
							Subject: "Chrome OS build sheriff reminder",
							Body:    "Some reminder",
						},
					},
					Rotation: rota.Members{
						Members: []rota.Member{
							{
								Name:  "French Test Bot",
								Email: "letestbot@google.com",
							},
							{
								Name:  "Test Sheriff",
								Email: "testsheriff@google.com",
							},
							{
								Name:  "Yet Another Test Sheriff",
								Email: "anothersheriff@google.com",
							},
						},
					},
				},
			},
		}, {
			name: "Multiple entries",
			ctx: &router.Context{
				Context: ctx,
				Writer:  httptest.NewRecorder(),
				Request: getRequest("/list"),
			},
			put: []rota.RotaConfiguration{
				{
					Config: rota.Config{
						Description:    "Test description",
						Name:           "Sheriff Oncall Rotation",
						ShiftMembers:   1,
						Calendar:       "testCalendarLink@testland.com",
						DaysToSchedule: 10,
						Email: rota.Email{
							Subject: "Chrome OS build sheriff reminder",
							Body:    "Some reminder",
						},
					},
					Rotation: rota.Members{
						Members: []rota.Member{
							{
								Name:  "French Test Bot",
								Email: "letestbot@google.com",
							},
							{
								Name:  "Test Sheriff",
								Email: "testsheriff@google.com",
							},
							{
								Name:  "Yet Another Test Sheriff",
								Email: "anothersheriff@google.com",
							},
						},
					},
				},
				{
					Config: rota.Config{
						Description:    "Another Test description",
						Name:           "Another sheriff oncall rota",
						ShiftMembers:   1,
						Calendar:       "another+testCalendarLink@testland.com",
						DaysToSchedule: 10,
						Email: rota.Email{
							Subject: "Chrome OS build sheriff reminder",
							Body:    "Some reminder",
						},
					},
					Rotation: rota.Members{
						Members: []rota.Member{
							{
								Name:  "French Test Bot",
								Email: "letestbot@google.com",
							},
							{
								Name:  "Test Sheriff",
								Email: "testsheriff@google.com",
							},
							{
								Name:  "Yet Another Test Sheriff",
								Email: "anothersheriff@google.com",
							},
						},
					},
				}, {
					Config: rota.Config{
						Description:    "A third Test description",
						Name:           "Yet Another sheriff oncall rota",
						ShiftMembers:   1,
						Calendar:       "another+again+testCalendarLink@testland.com",
						DaysToSchedule: 10,
						Email: rota.Email{
							Subject: "Chrome OS build sheriff reminder",
							Body:    "Some reminder",
						},
					},
					Rotation: rota.Members{
						Members: []rota.Member{
							{
								Name:  "French Test Bot",
								Email: "letestbot@google.com",
							},
							{
								Name:  "Test Sheriff",
								Email: "testsheriff@google.com",
							},
							{
								Name:  "Yet Another Test Sheriff",
								Email: "anothersheriff@google.com",
							},
						},
					},
				},
			},
		}, {
			name: "No entry",
			fail: true,
			ctx: &router.Context{
				Context: ctx,
				Writer:  httptest.NewRecorder(),
				Request: getRequest("/list"),
			},
		}, {
			name: "Cancelled context",
			fail: true,
			ctx: &router.Context{
				Context: ctxCancel,
				Writer:  httptest.NewRecorder(),
				Request: getRequest("/list"),
			},
		},
	}

	s := store.New()

	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {

			for _, rt := range tst.put {
				if err := s.StoreRota(ctx, &rt); err != nil {
					t.Fatalf("%s: rt.StoreRota(ctx,_) failed: %v", tst.name, err)
				}
				defer datastore.Delete(ctx, &store.DsRotaConfig{
					ID: rt.Config.Name,
				})
			}

			handleList(tst.ctx)
			recorder := tst.ctx.Writer.(*httptest.ResponseRecorder)
			if got, want := (recorder.Code != http.StatusOK), tst.fail; got != want {
				t.Errorf("%s: handleList(ctx) = %t want: %t, status: %v", tst.name, got, want, recorder.Code)
				return
			}
			if got, want := strings.Count(recorder.Body.String(), rotaSeparator), len(tst.put); got != want {
				t.Errorf("%s: handleList(ctx) = %d want: %d , number of records differ", tst.name, got, want)
				return
			}
		})
	}
}

type fileUpload struct {
	filename string
	reader   io.Reader
}

func uploadRequest(t *testing.T, upload []fileUpload) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	multi := multipart.NewWriter(&buf)
	for _, u := range upload {
		mf, err := multi.CreateFormFile("file", u.filename)
		if err != nil {
			t.Fatalf("multi.CreateFormFile(%q, %q) failed: %v", "file", u.filename, err)
		}
		if _, err := io.Copy(mf, u.reader); err != nil {
			t.Fatalf("io.Copy() failed: %v", err)
		}
	}
	if err := multi.Close(); err != nil {
		t.Fatalf("multi.Close() failed: %v", err)
	}
	req, err := http.NewRequest("POST", "/upload", &buf)
	if err != nil {
		t.Fatalf("http.NewRequest(%q , %q , buf) failed: %v", "POST", "/upload", err)
	}
	req.Header.Set("Content-Type", multi.FormDataContentType())
	return req
}

func TestHandleUpload(t *testing.T) {
	usLocation, err := time.LoadLocation(pacificTZ)
	if err != nil {
		t.Fatalf("time.LoadLocation(%q) failed: %v", pacificTZ, err)
	}

	var mtvMidnight = func() time.Time {
		t, err := time.Parse(time.RFC822, "02 Jan 06 00:00 PDT")
		if err != nil {
			panic(err)
		}
		return t
	}()

	euLocation, err := time.LoadLocation(euTZ)
	if err != nil {
		t.Fatalf("time.LoadLocation(%q) failed: %v", euTZ, err)
	}

	ctx := newTestContext()
	ctxCancel, cancel := context.WithCancel(ctx)
	cancel()

	tests := []struct {
		name string
		fail bool
		ctx  *router.Context
		want []rota.RotaConfiguration
	}{
		{
			name: "Single Upload",
			ctx: &router.Context{
				Context: ctx,
				Writer:  httptest.NewRecorder(),
				Request: uploadRequest(t, []fileUpload{
					{
						filename: "test.json",
						reader:   bytes.NewBufferString(jsonRotation),
					},
				}),
			},
			want: []rota.RotaConfiguration{
				{
					Config: rota.Config{
						Description:    "Test description",
						Name:           "Upload test",
						ShiftMembers:   1,
						Calendar:       "testCalendarLink@testland.com",
						DaysToSchedule: 10,
						Owners:         []string{"leowner@google.com"},
						Email: rota.Email{
							Subject:          "Chrome OS build sheriff reminder",
							Body:             "Some reminder",
							DaysBeforeNotify: 2,
						},
						Shifts: rota.ShiftConfig{
							StartTime: mtvMidnight.UTC(),
							Length:    5,
							Shifts: []rota.Shift{
								{
									Name:     "MTV all day",
									Duration: time.Duration(24 * time.Hour),
								},
							},
						},
					},
					Rotation: rota.Members{
						Members: []rota.Member{
							{
								Name:  "French Test Bot",
								Email: "letestbot@google.com",
								TZ:    *usLocation,
							},
							{
								Name:  "Test Sheriff",
								Email: "testsheriff@google.com",
								TZ:    *usLocation,
							},
							{
								Name:  "Yet Another Test Sheriff",
								Email: "anothersheriff@google.com",
								TZ:    *usLocation,
							},
						},
					},
				},
			},
		}, {
			name: "Broken File",
			fail: true,
			ctx: &router.Context{
				Context: ctx,
				Writer:  httptest.NewRecorder(),
				Request: uploadRequest(t, []fileUpload{
					{
						filename: "test.json",
						reader:   bytes.NewBufferString("Not JSON"),
					},
				}),
			},
		}, {
			name: "Broken Request",
			fail: true,
			ctx: &router.Context{
				Context: ctx,
				Writer:  httptest.NewRecorder(),
				Request: func() *http.Request {
					req := uploadRequest(t, []fileUpload{
						{
							filename: "test.json",
							reader:   bytes.NewBufferString("{}"),
						},
					})
					req.Header.Set("Content-Type", "bogus")
					return req
				}(),
			},
		}, {
			name: "Multi Upload",
			ctx: &router.Context{
				Context: ctx,
				Writer:  httptest.NewRecorder(),
				Request: uploadRequest(t, []fileUpload{
					{
						filename: "test.json",
						reader:   bytes.NewBufferString(jsonRotation),
					},
					{
						filename: "test2.json",
						reader:   bytes.NewBufferString(codesearchRotation),
					},
				}),
			},
			want: []rota.RotaConfiguration{
				{
					Config: rota.Config{
						Description:    "Test description",
						Name:           "Upload test",
						ShiftMembers:   1,
						Calendar:       "testCalendarLink@testland.com",
						DaysToSchedule: 10,
						Owners:         []string{"leowner@google.com"},
						Email: rota.Email{
							Subject:          "Chrome OS build sheriff reminder",
							Body:             "Some reminder",
							DaysBeforeNotify: 2,
						},
						Shifts: rota.ShiftConfig{
							StartTime: mtvMidnight.UTC(),
							Length:    5,
							Shifts: []rota.Shift{
								{
									Name:     "MTV all day",
									Duration: time.Duration(24 * time.Hour),
								},
							},
						},
					},
					Rotation: rota.Members{
						Members: []rota.Member{
							{
								Name:  "French Test Bot",
								Email: "letestbot@google.com",
								TZ:    *usLocation,
							},
							{
								Name:  "Test Sheriff",
								Email: "testsheriff@google.com",
								TZ:    *usLocation,
							},
							{
								Name:  "Yet Another Test Sheriff",
								Email: "anothersheriff@google.com",
								TZ:    *usLocation,
							},
						},
					},
				}, {
					Config: rota.Config{
						Description:    "Triage for Codesearch Issues.",
						Name:           "ChOps DevX Codesearch Triage Rotation.",
						ShiftMembers:   1,
						Calendar:       "testCalendarLink@testland.com",
						DaysToSchedule: 10,
						Owners:         []string{"test+one@google.com", "theboss@google.com"},
						Email: rota.Email{
							Subject:          "ChOps DevX Codesearch Triage reminder",
							Body:             "This is a friendly reminder that you are the Codesearch bug triager for %s. Please do daily bug triage of http://go/cr-cs-triage.",
							DaysBeforeNotify: 2,
						},
						Shifts: rota.ShiftConfig{
							StartTime: mtvMidnight.UTC(),
							Length:    5,
							Shifts: []rota.Shift{
								{
									Name:     "MTV all day",
									Duration: time.Duration(24 * time.Hour),
								},
							},
						},
					},
					Rotation: rota.Members{
						Members: []rota.Member{
							{
								Name:  "Test Bot",
								Email: "test+one@google.com",
								TZ:    *euLocation,
							},
							{
								Name:  "Test Sheriff",
								Email: "test+two@google.com",
								TZ:    *euLocation,
							},
							{
								Name:  "Yet Another Test Sheriff",
								Email: "test+three@google.com",
								TZ:    *euLocation,
							},
							{
								Name:  "Another codesearch wiz",
								Email: "test+four@google.com",
								TZ:    *euLocation,
							},
						},
					},
				},
			},
		}, {
			name: "Multi Upload with nonJson file",
			ctx: &router.Context{
				Context: ctx,
				Writer:  httptest.NewRecorder(),
				Request: uploadRequest(t, []fileUpload{
					{
						filename: "test.json",
						reader:   bytes.NewBufferString(jsonRotation),
					}, {
						filename: "notjson.docx",
						reader:   bytes.NewBufferString("Jibberish"),
					},
					{
						filename: "test2.json",
						reader:   bytes.NewBufferString(codesearchRotation),
					},
				}),
			},
			want: []rota.RotaConfiguration{
				{
					Config: rota.Config{
						Description:    "Test description",
						Name:           "Upload test",
						ShiftMembers:   1,
						Calendar:       "testCalendarLink@testland.com",
						DaysToSchedule: 10,
						Owners:         []string{"leowner@google.com"},
						Email: rota.Email{
							Subject:          "Chrome OS build sheriff reminder",
							Body:             "Some reminder",
							DaysBeforeNotify: 2,
						},
						Shifts: rota.ShiftConfig{
							StartTime: mtvMidnight.UTC(),
							Length:    5,
							Shifts: []rota.Shift{
								{
									Name:     "MTV all day",
									Duration: time.Duration(24 * time.Hour),
								},
							},
						},
					},
					Rotation: rota.Members{
						Members: []rota.Member{
							{
								Name:  "French Test Bot",
								Email: "letestbot@google.com",
								TZ:    *usLocation,
							},
							{
								Name:  "Test Sheriff",
								Email: "testsheriff@google.com",
								TZ:    *usLocation,
							},
							{
								Name:  "Yet Another Test Sheriff",
								Email: "anothersheriff@google.com",
								TZ:    *usLocation,
							},
						},
					},
				}, {
					Config: rota.Config{
						Description:    "Triage for Codesearch Issues.",
						Name:           "ChOps DevX Codesearch Triage Rotation.",
						ShiftMembers:   1,
						Calendar:       "testCalendarLink@testland.com",
						DaysToSchedule: 10,
						Owners:         []string{"test+one@google.com", "theboss@google.com"},
						Email: rota.Email{
							Subject:          "ChOps DevX Codesearch Triage reminder",
							Body:             "This is a friendly reminder that you are the Codesearch bug triager for %s. Please do daily bug triage of http://go/cr-cs-triage.",
							DaysBeforeNotify: 2,
						},
						Shifts: rota.ShiftConfig{
							StartTime: mtvMidnight.UTC(),
							Length:    5,
							Shifts: []rota.Shift{
								{
									Name:     "MTV all day",
									Duration: time.Duration(24 * time.Hour),
								},
							},
						},
					},
					Rotation: rota.Members{
						Members: []rota.Member{
							{
								Name:  "Test Bot",
								Email: "test+one@google.com",
								TZ:    *euLocation,
							},
							{
								Name:  "Test Sheriff",
								Email: "test+two@google.com",
								TZ:    *euLocation,
							},
							{
								Name:  "Yet Another Test Sheriff",
								Email: "test+three@google.com",
								TZ:    *euLocation,
							},
							{
								Name:  "Another codesearch wiz",
								Email: "test+four@google.com",
								TZ:    *euLocation,
							},
						},
					},
				},
			},
		}, {
			name: "Cancelled Context",
			fail: true,
			ctx: &router.Context{
				Context: ctxCancel,
				Writer:  httptest.NewRecorder(),
			},
		},
	}

	s := store.New()

	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			handleUpload(tst.ctx)
			recorder := tst.ctx.Writer.(*httptest.ResponseRecorder)
			if got, want := (recorder.Code != http.StatusOK), tst.fail; got != want {
				t.Errorf("%s: handleUpload(ctx) = %t want: %t, status: %v, body: %v", tst.name, got, want, recorder.Code, recorder.Body)
				return
			}
			if recorder.Code != http.StatusOK {
				return
			}

			gotRotas, err := s.FetchRota(ctx, "")
			if err != nil {
				t.Fatalf("%s: s.FetchRota(ctx,\"\") failed: %v", tst.name, err)
			}
			sort.Slice(gotRotas, func(i, j int) bool {
				return gotRotas[i].Config.Name < gotRotas[j].Config.Name
			})
			sort.Slice(tst.want, func(i, j int) bool {
				return tst.want[i].Config.Name < tst.want[j].Config.Name
			})

			for _, r := range gotRotas {
				sort.Slice(r.Rotation.Members, func(i, j int) bool {
					return r.Rotation.Members[i].Email < r.Rotation.Members[j].Email
				})
				defer s.DeleteRota(ctx, r.Config.Name)
			}
			for _, r := range tst.want {
				sort.Slice(r.Rotation.Members, func(i, j int) bool {
					return r.Rotation.Members[i].Email < r.Rotation.Members[j].Email
				})
			}

			if diff := pretty.Compare(tst.want, gotRotas); diff != "" {
				t.Errorf("%s: handleUpload(ctx) differs -want +got: %s", tst.name, diff)
			}
		})
	}
}
