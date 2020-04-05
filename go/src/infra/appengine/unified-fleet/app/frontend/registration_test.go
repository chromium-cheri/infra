// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/appengine/unified-fleet/api/v1"
	fleet "infra/libs/fleet/protos/go"
)

func mockChromeOSMachine(id, lab, board string) *fleet.Machine {
	return &fleet.Machine{
		Id: &fleet.MachineID{
			Value: id,
		},
		Location: &fleet.Location{
			Lab: lab,
		},
		Device: &fleet.Machine_ChromeosMachine{
			ChromeosMachine: &fleet.ChromeOSMachine{
				ReferenceBoard: board,
			},
		},
	}
}

func mockChromeMachine(id, lab, name string) *fleet.Machine {
	return &fleet.Machine{
		Id: &fleet.MachineID{
			Value: id,
		},
		Location: &fleet.Location{
			Lab: lab,
		},
		Device: &fleet.Machine_ChromeMachine{
			ChromeMachine: &fleet.ChromeMachine{
				Name: name,
			},
		},
	}
}

func assertMachineEqual(a, b *fleet.Machine) {
	So(a.GetId().GetValue(), ShouldEqual, b.GetId().GetValue())
	So(a.GetLocation().GetLab(), ShouldEqual, b.GetLocation().GetLab())
	So(a.GetChromeMachine().GetName(), ShouldEqual,
		b.GetChromeMachine().GetName())
	So(a.GetChromeosMachine().GetReferenceBoard(), ShouldEqual,
		b.GetChromeosMachine().GetReferenceBoard())
}

func getMachineNames(machines []*fleet.Machine) []string {
	names := make([]string, len(machines))
	for i, p := range machines {
		names[i] = p.GetId().GetValue()
	}
	return names
}

func mockChromeOSRack(id, lab, name string) *fleet.Rack {
	return &fleet.Rack{
		Id: &fleet.RackID{
			Value: id,
		},
		Location: &fleet.Location{
			Lab: lab,
		},
		Name: name,
		// [TODO](eshwarn) : Add new fields in the future
		Rack: &fleet.Rack_ChromeosRack{
			ChromeosRack: &fleet.ChromeOSRack{},
		},
	}
}

func mockChromeRack(id, lab, name string) *fleet.Rack {
	return &fleet.Rack{
		Id: &fleet.RackID{
			Value: id,
		},
		Location: &fleet.Location{
			Lab: lab,
		},
		Name: name,
		// [TODO](eshwarn) : Add new fields in the future
		Rack: &fleet.Rack_ChromeRack{
			ChromeRack: &fleet.ChromeRack{},
		},
	}
}

func assertRackEqual(a, b *fleet.Rack) {
	So(a.GetId().GetValue(), ShouldEqual, b.GetId().GetValue())
	So(a.GetLocation().GetLab(), ShouldEqual, b.GetLocation().GetLab())
	So(a.GetName(), ShouldEqual, b.GetName())
}

func getRackNames(racks []*fleet.Rack) []string {
	names := make([]string, len(racks))
	for i, p := range racks {
		names[i] = p.GetId().GetValue()
	}
	return names
}

func TestCreateMachines(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	chromeOSMachine1 := mockChromeOSMachine("chromeos-asset-1", "chromeoslab", "samus")
	chromeMachine1 := mockChromeMachine("chrome-asset-1", "chromelab", "machine-1")
	Convey("CreateMachines", t, func() {
		Convey("Create new machines", func() {
			req := &api.MachineList{
				Machine: []*fleet.Machine{chromeOSMachine1, chromeMachine1},
			}
			resp, err := tf.Registration.CreateMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			assertMachineEqual(resp.GetPassed()[0].Machine, chromeOSMachine1)
			assertMachineEqual(resp.GetPassed()[1].Machine, chromeMachine1)
		})
		Convey("Create existing machines", func() {
			chromeMachine2 := mockChromeMachine("chrome-asset-2", "chromelab", "machine-2")
			req := &api.MachineList{
				Machine: []*fleet.Machine{chromeOSMachine1, chromeMachine2},
			}
			resp, err := tf.Registration.CreateMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 1)
			So(resp.GetFailed(), ShouldHaveLength, 1)
			assertMachineEqual(resp.GetFailed()[0].Machine, chromeOSMachine1)
			assertMachineEqual(resp.GetPassed()[0].Machine, chromeMachine2)
		})
	})
}

func TestUpdateMachines(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	chromeOSMachine1 := mockChromeOSMachine("chromeos-asset-1", "chromeoslab", "samus")
	chromeOSMachine2 := mockChromeOSMachine("chromeos-asset-1", "chromeoslab", "veyron")
	chromeOSMachine3 := mockChromeOSMachine("chromeos-asset-1", "chromeoslab", "minnie")
	chromeMachine1 := mockChromeMachine("chrome-asset-1", "chromelab", "machine-1")
	Convey("UpdateMachines", t, func() {
		Convey("Update existing machines", func() {
			req := &api.MachineList{
				Machine: []*fleet.Machine{chromeOSMachine1},
			}
			resp, err := tf.Registration.CreateMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			So(resp.GetPassed(), ShouldHaveLength, 1)

			req = &api.MachineList{
				Machine: []*fleet.Machine{chromeOSMachine2},
			}
			resp, err = tf.Registration.UpdateMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 1)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			assertMachineEqual(resp.GetPassed()[0].Machine, chromeOSMachine2)
		})
		Convey("Update non-existing machines", func() {
			req := &api.MachineList{
				Machine: []*fleet.Machine{chromeMachine1, chromeOSMachine3},
			}
			resp, err := tf.Registration.UpdateMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 1)
			So(resp.GetFailed(), ShouldHaveLength, 1)
			assertMachineEqual(resp.GetPassed()[0].Machine, chromeOSMachine3)
			assertMachineEqual(resp.GetFailed()[0].Machine, chromeMachine1)
		})
	})
}

func TestGetMachines(t *testing.T) {
	t.Parallel()
	Convey("GetMachines", t, func() {
		ctx := testingContext()
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		chromeOSMachine1 := mockChromeOSMachine("chromeos-asset-1", "chromeoslab", "samus")
		chromeMachine1 := mockChromeMachine("chrome-asset-1", "chromelab", "machine-1")
		chromeMachine2 := mockChromeMachine("chrome-asset-2", "chromelab", "machine-2")
		req := &api.MachineList{
			Machine: []*fleet.Machine{chromeOSMachine1, chromeMachine1},
		}
		resp, err := tf.Registration.CreateMachines(tf.C, req)
		So(err, ShouldBeNil)
		So(resp.GetPassed(), ShouldHaveLength, 2)
		So(resp.GetFailed(), ShouldHaveLength, 0)
		assertMachineEqual(resp.GetPassed()[0].Machine, chromeOSMachine1)
		assertMachineEqual(resp.GetPassed()[1].Machine, chromeMachine1)
		Convey("Get machines by existing ID", func() {
			req := &api.EntityIDList{
				Id: []string{
					chromeOSMachine1.GetId().GetValue(),
					chromeMachine1.GetId().GetValue(),
				},
			}
			resp, err := tf.Registration.GetMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			assertMachineEqual(resp.GetPassed()[0].Machine, chromeOSMachine1)
			assertMachineEqual(resp.GetPassed()[1].Machine, chromeMachine1)
		})
		Convey("Get machines by non-existing ID", func() {
			req := &api.EntityIDList{
				Id: []string{
					chromeMachine2.GetId().GetValue(),
				},
			}
			resp, err := tf.Registration.GetMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 0)
			So(resp.GetFailed(), ShouldHaveLength, 1)
			So(resp.GetFailed()[0].ErrorMsg, ShouldContainSubstring, "datastore: no such entity")
		})
	})
}

func TestListMachines(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	Convey("ListMachines", t, func() {
		Convey("List empty machines", func() {
			req := &api.ListMachinesRequest{}
			resp, err := tf.Registration.ListMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 0)
			So(resp.GetFailed(), ShouldHaveLength, 0)
		})
		Convey("List all the machines", func() {
			chromeOSMachine1 := mockChromeOSMachine("chromeos-asset-1", "chromeoslab", "samus")
			chromeMachine1 := mockChromeMachine("chrome-asset-1", "chromelab", "machine-1")
			input := []*fleet.Machine{chromeMachine1, chromeOSMachine1}
			req := &api.MachineList{
				Machine: input,
			}
			resp, err := tf.Registration.CreateMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			assertMachineEqual(resp.GetPassed()[0].Machine, chromeMachine1)
			assertMachineEqual(resp.GetPassed()[1].Machine, chromeOSMachine1)

			listReq := &api.ListMachinesRequest{}
			resp, err = tf.Registration.ListMachines(tf.C, listReq)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			output := []*fleet.Machine{resp.GetPassed()[0].Machine, resp.GetPassed()[1].Machine}
			wants := getMachineNames(input)
			gets := getMachineNames(output)
			So(wants, ShouldResemble, gets)
		})
	})
}

func TestDeleteMachines(t *testing.T) {
	t.Parallel()
	Convey("DeleteMachines", t, func() {
		ctx := testingContext()
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		chromeOSMachine1 := mockChromeOSMachine("chromeos-asset-1", "chromeoslab", "samus")
		chromeMachine1 := mockChromeMachine("chrome-asset-1", "chromelab", "machine-1")
		chromeMachine2 := mockChromeMachine("chrome-asset-2", "chromelab", "machine-2")
		req := &api.MachineList{
			Machine: []*fleet.Machine{chromeOSMachine1, chromeMachine1},
		}
		resp, err := tf.Registration.CreateMachines(tf.C, req)
		So(err, ShouldBeNil)
		So(resp.GetPassed(), ShouldHaveLength, 2)
		So(resp.GetFailed(), ShouldHaveLength, 0)
		assertMachineEqual(resp.GetPassed()[0].Machine, chromeOSMachine1)
		assertMachineEqual(resp.GetPassed()[1].Machine, chromeMachine1)
		Convey("Delete machines by existing ID", func() {
			req := &api.EntityIDList{
				Id: []string{
					chromeOSMachine1.GetId().GetValue(),
					chromeMachine1.GetId().GetValue(),
				},
			}
			resp, err := tf.Registration.DeleteMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			So(resp.GetPassed()[0].Id, ShouldEqual, "chromeos-asset-1")
			So(resp.GetPassed()[1].Id, ShouldEqual, "chrome-asset-1")

			listReq := &api.ListMachinesRequest{}
			res, err := tf.Registration.ListMachines(tf.C, listReq)
			So(err, ShouldBeNil)
			So(res.GetPassed(), ShouldHaveLength, 0)
			So(res.GetFailed(), ShouldHaveLength, 0)
		})
		Convey("Delete machines by non-existing ID", func() {
			req := &api.EntityIDList{
				Id: []string{
					chromeMachine2.GetId().GetValue(),
				},
			}
			res, err := tf.Registration.DeleteMachines(tf.C, req)
			So(err, ShouldBeNil)
			So(res.GetPassed(), ShouldHaveLength, 0)
			So(res.GetFailed(), ShouldHaveLength, 1)
			So(res.GetFailed()[0].ErrorMsg, ShouldContainSubstring, "Entity not found")
		})
	})
}

func TestCreateRacks(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-1")
	chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
	Convey("CreateRacks", t, func() {
		Convey("Create new Racks", func() {
			req := &api.RackList{
				Rack: []*fleet.Rack{chromeOSRack1, chromeRack1},
			}
			resp, err := tf.Registration.CreateRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			assertRackEqual(resp.GetPassed()[0].Rack, chromeOSRack1)
			assertRackEqual(resp.GetPassed()[1].Rack, chromeRack1)
		})
		Convey("Create existing Racks", func() {
			chromeRack2 := mockChromeRack("chrome-asset-2", "chromelab", "Rack-2")
			req := &api.RackList{
				Rack: []*fleet.Rack{chromeOSRack1, chromeRack2},
			}
			resp, err := tf.Registration.CreateRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 1)
			So(resp.GetFailed(), ShouldHaveLength, 1)
			assertRackEqual(resp.GetFailed()[0].Rack, chromeOSRack1)
			assertRackEqual(resp.GetPassed()[0].Rack, chromeRack2)
		})
	})
}

func TestUpdateRacks(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-1")
	chromeOSRack2 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-2")
	chromeOSRack3 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-3")
	chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
	Convey("UpdateRacks", t, func() {
		Convey("Update existing Racks", func() {
			req := &api.RackList{
				Rack: []*fleet.Rack{chromeOSRack1},
			}
			resp, err := tf.Registration.CreateRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			So(resp.GetPassed(), ShouldHaveLength, 1)

			req = &api.RackList{
				Rack: []*fleet.Rack{chromeOSRack2},
			}
			resp, err = tf.Registration.UpdateRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 1)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			assertRackEqual(resp.GetPassed()[0].Rack, chromeOSRack2)
		})
		Convey("Update non-existing Racks", func() {
			req := &api.RackList{
				Rack: []*fleet.Rack{chromeRack1, chromeOSRack3},
			}
			resp, err := tf.Registration.UpdateRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 1)
			So(resp.GetFailed(), ShouldHaveLength, 1)
			assertRackEqual(resp.GetPassed()[0].Rack, chromeOSRack3)
			assertRackEqual(resp.GetFailed()[0].Rack, chromeRack1)
		})
	})
}

func TestGetRacks(t *testing.T) {
	t.Parallel()
	Convey("GetRacks", t, func() {
		ctx := testingContext()
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-1")
		chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
		chromeRack2 := mockChromeRack("chrome-asset-2", "chromelab", "Rack-2")
		req := &api.RackList{
			Rack: []*fleet.Rack{chromeOSRack1, chromeRack1},
		}
		resp, err := tf.Registration.CreateRacks(tf.C, req)
		So(err, ShouldBeNil)
		So(resp.GetPassed(), ShouldHaveLength, 2)
		So(resp.GetFailed(), ShouldHaveLength, 0)
		assertRackEqual(resp.GetPassed()[0].Rack, chromeOSRack1)
		assertRackEqual(resp.GetPassed()[1].Rack, chromeRack1)
		Convey("Get Racks by existing ID", func() {
			req := &api.EntityIDList{
				Id: []string{
					chromeOSRack1.GetId().GetValue(),
					chromeRack1.GetId().GetValue(),
				},
			}
			resp, err := tf.Registration.GetRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			assertRackEqual(resp.GetPassed()[0].Rack, chromeOSRack1)
			assertRackEqual(resp.GetPassed()[1].Rack, chromeRack1)
		})
		Convey("Get Racks by non-existing ID", func() {
			req := &api.EntityIDList{
				Id: []string{
					chromeRack2.GetId().GetValue(),
				},
			}
			resp, err := tf.Registration.GetRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 0)
			So(resp.GetFailed(), ShouldHaveLength, 1)
			So(resp.GetFailed()[0].ErrorMsg, ShouldContainSubstring, "datastore: no such entity")
		})
	})
}

func TestListRacks(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	Convey("ListRacks", t, func() {
		Convey("List empty Racks", func() {
			req := &api.ListRacksRequest{}
			resp, err := tf.Registration.ListRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 0)
			So(resp.GetFailed(), ShouldHaveLength, 0)
		})
		Convey("List all the Racks", func() {
			chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-1")
			chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
			input := []*fleet.Rack{chromeRack1, chromeOSRack1}
			req := &api.RackList{
				Rack: input,
			}
			resp, err := tf.Registration.CreateRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			assertRackEqual(resp.GetPassed()[0].Rack, chromeRack1)
			assertRackEqual(resp.GetPassed()[1].Rack, chromeOSRack1)

			listReq := &api.ListRacksRequest{}
			resp, err = tf.Registration.ListRacks(tf.C, listReq)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			output := []*fleet.Rack{resp.GetPassed()[0].Rack, resp.GetPassed()[1].Rack}
			wants := getRackNames(input)
			gets := getRackNames(output)
			So(wants, ShouldResemble, gets)
		})
	})
}

func TestDeleteRacks(t *testing.T) {
	t.Parallel()
	Convey("DeleteRacks", t, func() {
		ctx := testingContext()
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		chromeOSRack1 := mockChromeOSRack("chromeos-asset-1", "chromeoslab", "Rack-1")
		chromeRack1 := mockChromeRack("chrome-asset-1", "chromelab", "Rack-1")
		chromeRack2 := mockChromeRack("chrome-asset-2", "chromelab", "Rack-2")
		req := &api.RackList{
			Rack: []*fleet.Rack{chromeOSRack1, chromeRack1},
		}
		resp, err := tf.Registration.CreateRacks(tf.C, req)
		So(err, ShouldBeNil)
		So(resp.GetPassed(), ShouldHaveLength, 2)
		So(resp.GetFailed(), ShouldHaveLength, 0)
		assertRackEqual(resp.GetPassed()[0].Rack, chromeOSRack1)
		assertRackEqual(resp.GetPassed()[1].Rack, chromeRack1)
		Convey("Delete Racks by existing ID", func() {
			req := &api.EntityIDList{
				Id: []string{
					chromeOSRack1.GetId().GetValue(),
					chromeRack1.GetId().GetValue(),
				},
			}
			resp, err := tf.Registration.DeleteRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(resp.GetPassed(), ShouldHaveLength, 2)
			So(resp.GetFailed(), ShouldHaveLength, 0)
			So(resp.GetPassed()[0].Id, ShouldEqual, "chromeos-asset-1")
			So(resp.GetPassed()[1].Id, ShouldEqual, "chrome-asset-1")

			listReq := &api.ListRacksRequest{}
			res, err := tf.Registration.ListRacks(tf.C, listReq)
			So(err, ShouldBeNil)
			So(res.GetPassed(), ShouldHaveLength, 0)
			So(res.GetFailed(), ShouldHaveLength, 0)
		})
		Convey("Delete Racks by non-existing ID", func() {
			req := &api.EntityIDList{
				Id: []string{
					chromeRack2.GetId().GetValue(),
				},
			}
			res, err := tf.Registration.DeleteRacks(tf.C, req)
			So(err, ShouldBeNil)
			So(res.GetPassed(), ShouldHaveLength, 0)
			So(res.GetFailed(), ShouldHaveLength, 1)
			So(res.GetFailed()[0].ErrorMsg, ShouldContainSubstring, "Entity not found")
		})
	})
}
