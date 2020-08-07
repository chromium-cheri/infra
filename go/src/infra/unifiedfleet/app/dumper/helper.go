// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dumper

import (
	"context"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	bqlib "infra/libs/cros/lab_inventory/bq"
	ufspb "infra/unifiedfleet/api/v1/proto"
	apibq "infra/unifiedfleet/api/v1/proto/bigquery"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/model/history"
	"infra/unifiedfleet/app/util"
)

const ufsDatasetName = "ufs"
const pageSize = 500

func dumpChangeEventHelper(ctx context.Context, bqClient *bigquery.Client) error {
	uploader := bqlib.InitBQUploaderWithClient(ctx, bqClient, ufsDatasetName, "change_events")
	changes, err := history.GetAllChangeEventEntities(ctx)
	if err != nil {
		return errors.Annotate(err, "get all change events' entities").Err()
	}
	msgs := make([]proto.Message, 0)
	for _, p := range changes {
		logging.Debugf(ctx, "%#v", p)
		data, err := p.GetProto()
		if err != nil {
			continue
		}
		msg := &apibq.ChangeEventRow{
			ChangeEvent: data.(*ufspb.ChangeEvent),
		}
		msgs = append(msgs, msg)
	}
	logging.Debugf(ctx, "Dumping %d change events to BigQuery", len(msgs))
	if err := uploader.Put(ctx, msgs...); err != nil {
		logging.Debugf(ctx, "fail to upload: %s", err.Error())
		return err
	}
	logging.Debugf(ctx, "Finish dumping successfully")
	logging.Debugf(ctx, "Deleting uploaded entities")
	if err := history.DeleteChangeEventEntities(ctx, changes); err != nil {
		logging.Debugf(ctx, "fail to delete entities: %s", err.Error())
		return err
	}
	logging.Debugf(ctx, "Finish deleting successfully")
	return nil
}

func dumpChangeSnapshotHelper(ctx context.Context, bqClient *bigquery.Client) error {
	snapshots, err := history.GetAllSnapshotMsg(ctx)
	if err != nil {
		return errors.Annotate(err, "get all snapshot msg entities").Err()
	}

	var curTimeStr string
	proConfig, err := configuration.GetProjectConfig(ctx, getProject(ctx))
	if err != nil {
		curTimeStr = bqlib.GetPSTTimeStamp(time.Now())
	} else {
		curTimeStr = proConfig.DailyDumpTimeStr
	}

	msgs := make(map[string][]proto.Message, 0)
	for _, s := range snapshots {
		resourceType := util.GetPrefix(s.ResourceName)
		switch resourceType {
		case util.MachineCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["machines"] = append(msgs["machines"], &apibq.MachineRow{
				Machine: data.(*ufspb.Machine),
				Delete:  s.Delete,
			})
		case util.NicCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["nics"] = append(msgs["nics"], &apibq.NicRow{
				Nic:    data.(*ufspb.Nic),
				Delete: s.Delete,
			})
		case util.DracCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["dracs"] = append(msgs["dracs"], &apibq.DracRow{
				Drac:   data.(*ufspb.Drac),
				Delete: s.Delete,
			})
		case util.RackCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["racks"] = append(msgs["racks"], &apibq.RackRow{
				Rack:   data.(*ufspb.Rack),
				Delete: s.Delete,
			})
		case util.KVMCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["kvms"] = append(msgs["kvms"], &apibq.KVMRow{
				Kvm:    data.(*ufspb.KVM),
				Delete: s.Delete,
			})
		case util.SwitchCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["switches"] = append(msgs["switches"], &apibq.SwitchRow{
				Switch: data.(*ufspb.Switch),
				Delete: s.Delete,
			})
		case util.HostCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["machine_lses"] = append(msgs["machine_lses"], &apibq.MachineLSERow{
				MachineLse: data.(*ufspb.MachineLSE),
				Delete:     s.Delete,
			})
		case util.VMCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["vms"] = append(msgs["vms"], &apibq.VMRow{
				Vm:     data.(*ufspb.VM),
				Delete: s.Delete,
			})
		case util.DHCPCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["dhcps"] = append(msgs["dhcps"], &apibq.DHCPConfigRow{
				DhcpConfig: data.(*ufspb.DHCPConfig),
				Delete:     s.Delete,
			})
		case util.StateCollection:
			data, err := s.GetProto()
			if err != nil {
				continue
			}
			msgs["state_records"] = append(msgs["state_records"], &apibq.StateRecordRow{
				StateRecord: data.(*ufspb.StateRecord),
				Delete:      s.Delete,
			})
		}
	}
	logging.Debugf(ctx, "Uploading all %d snapshots...", len(snapshots))
	for tableName, ms := range msgs {
		if err := dumpHelper(ctx, bqClient, ms, tableName, curTimeStr); err != nil {
			return err
		}
	}
	logging.Debugf(ctx, "Finish uploading the snapshots successfully")
	logging.Debugf(ctx, "Deleting the uploaded snapshots")
	if err := history.DeleteSnapshotMsgEntities(ctx, snapshots); err != nil {
		logging.Debugf(ctx, "fail to delete snapshot msg entities: %s", err.Error())
		return err
	}
	logging.Debugf(ctx, "Finish deleting the snapshots successfully")
	return nil
}

func dumpConfigurations(ctx context.Context, bqClient *bigquery.Client, curTimeStr string) (err error) {
	for k, f := range configurationDumpToolkit {
		logging.Debugf(ctx, "dumping %s", k)
		msgs, err := f(ctx)
		if err != nil {
			return err
		}
		if err := dumpHelper(ctx, bqClient, msgs, k, curTimeStr); err != nil {
			return err
		}
	}
	return nil
}

func dumpRegistration(ctx context.Context, bqClient *bigquery.Client, curTimeStr string) (err error) {
	for k, f := range registrationDumpToolkit {
		logging.Debugf(ctx, "dumping %s", k)
		msgs, err := f(ctx)
		if err != nil {
			return err
		}
		if err := dumpHelper(ctx, bqClient, msgs, k, curTimeStr); err != nil {
			return err
		}
	}
	return nil
}

func dumpInventory(ctx context.Context, bqClient *bigquery.Client, curTimeStr string) (err error) {
	for k, f := range inventoryDumpToolkit {
		logging.Debugf(ctx, "dumping %s", k)
		msgs, err := f(ctx)
		if err != nil {
			return err
		}
		if err := dumpHelper(ctx, bqClient, msgs, k, curTimeStr); err != nil {
			return err
		}
	}
	return nil
}

func dumpState(ctx context.Context, bqClient *bigquery.Client, curTimeStr string) (err error) {
	for k, f := range stateDumpToolkit {
		logging.Debugf(ctx, "dumping %s", k)
		msgs, err := f(ctx)
		if err != nil {
			return err
		}
		if err := dumpHelper(ctx, bqClient, msgs, k, curTimeStr); err != nil {
			return err
		}
	}
	return nil
}
