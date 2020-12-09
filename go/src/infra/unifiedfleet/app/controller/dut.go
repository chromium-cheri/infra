// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"regexp"
	"strings"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/infra/proto/go/device"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	iv2api "infra/appengine/cros/lab_inventory/api/v1"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufslab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	"infra/unifiedfleet/app/config"
	"infra/unifiedfleet/app/external"
	"infra/unifiedfleet/app/model/inventory"
	"infra/unifiedfleet/app/model/registration"
	"infra/unifiedfleet/app/util"
)

const (
	// Servo port ranges from 9980 to 9999
	// https://chromium.googlesource.com/chromiumos/third_party/hdctools/+/refs/heads/master/servo/servod.py#50
	// However, as there are devices with servo ports < 9980. Limit the validation to 9900.
	servoPortMax = 9999
	servoPortMin = 9900
)

var servoV3HostnameRegex = regexp.MustCompile(`.*-servo`)

// CreateDUT creates ChromeOSMachineLSE entities for a DUT.
//
// Creates one MachineLSE for DUT and updates another MachineLSE for the
// Labstation(with new Servo info from DUT)
func CreateDUT(ctx context.Context, machinelse *ufspb.MachineLSE) (*ufspb.MachineLSE, error) {
	f := func(ctx context.Context) error {
		hc := getHostHistoryClient(machinelse)
		machinelses := []*ufspb.MachineLSE{machinelse}

		// Get machine to get zone and rack info for machinelse table indexing
		machine, err := GetMachine(ctx, machinelse.GetMachines()[0])
		if err != nil {
			return errors.Annotate(err, "Unable to get machine %s", machinelse.GetMachines()[0]).Err()
		}

		// Validate input
		if err := validateCreateMachineLSE(ctx, machinelse, nil, machine); err != nil {
			return errors.Annotate(err, "Validation error - Failed to Create ChromeOSMachineLSEDUT").Err()
		}

		// Validate device config
		if err := validateDeviceConfig(ctx, machine); err != nil {
			return errors.Annotate(err, "Validation error - Failed to create DUT").Err()
		}

		oldMachine := proto.Clone(machine).(*ufspb.Machine)
		machine.ResourceState = ufspb.State_STATE_SERVING
		setOutputField(ctx, machine, machinelse)

		// Check if the DUT has Servo information.
		// Update Labstation MachineLSE with new Servo info.
		newServo := machinelse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetServo()
		if newServo != nil {
			// Check if the Labstation MachineLSE exists in the system.
			labstationMachinelse, err := getLabstationMachineLSE(ctx, newServo.GetServoHostname())
			if err != nil {
				return errors.Annotate(err, "Validation error - Cannot get labstation").Err()
			}
			// Clone a copy for logging.
			oldLabstationMachineLseCopy := proto.Clone(labstationMachinelse).(*ufspb.MachineLSE)
			// Client to log labstation changes.
			hcLabstation := getHostHistoryClient(labstationMachinelse)
			// Check if the servo port is assigned, If missing assign a new one.
			if err := assignServoPortIfMissing(labstationMachinelse, newServo); err != nil {
				return err
			}
			// Check if the ServoHostName and ServoPort are already in use
			_, err = validateServoInfoForDUT(ctx, newServo, machinelse.GetName())
			if err != nil {
				return err
			}
			// Check if the servo port and servo serial are already in use
			if err := validateServoForLabstation(newServo, labstationMachinelse); err != nil {
				return err
			}
			// Clean servo type and servo topology as that will be updated from SSW.
			cleanPreDeployFields(newServo)
			// Update the Labstation MachineLSE with new Servo information.
			// Append the new Servo entry to the Labstation
			appendServoEntryToLabstation(newServo, labstationMachinelse)
			machinelses = append(machinelses, labstationMachinelse)
			// Log labstation changes to history client.
			hcLabstation.LogMachineLSEChanges(oldLabstationMachineLseCopy, labstationMachinelse)
			if err := hc.SaveChangeEvents(ctx); err != nil {
				return err
			}
		}

		// BatchUpdate both DUT (and its machine), and Labstation
		if _, err := registration.BatchUpdateMachines(ctx, []*ufspb.Machine{machine}); err != nil {
			return errors.Annotate(err, "Fail to update machine %s", machine.GetName()).Err()
		}
		hc.LogMachineChanges(oldMachine, machine)
		machinelse.ResourceState = ufspb.State_STATE_REGISTERED
		_, err = inventory.BatchUpdateMachineLSEs(ctx, machinelses)
		if err != nil {
			return errors.Annotate(err, "Failed to BatchUpdate MachineLSEs").Err()
		}
		hc.LogMachineLSEChanges(nil, machinelse)

		// Update states
		if err := hc.stUdt.addLseStateHelper(ctx, machinelse, machine); err != nil {
			return err
		}
		return hc.SaveChangeEvents(ctx)
	}
	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to create MachineLSE in datastore: %s", err)
		return nil, err
	}
	return machinelse, nil
}

// UpdateDUT updates a chrome OS DUT.
//
// updates one MachineLSE for DUT and updates Labstation MachineLSE
// (with new Servo info from DUT). If DUT is connected to the same
// Labstation but different port, The servo entry in Labstation is updated.
// If DUT is connected to a different labstation, then old servo info of DUT
// is removed from old Labstation and new servo info from the DUT is added
// to the new labstation.
func UpdateDUT(ctx context.Context, machineLse *ufspb.MachineLSE, mask *field_mask.FieldMask) (*ufspb.MachineLSE, error) {
	f := func(ctx context.Context) error {
		hc := getHostHistoryClient(machineLse)

		// Get the existing MachineLSE(DUT).
		oldMachineLse, err := inventory.GetMachineLSE(ctx, machineLse.GetName())
		if err != nil {
			return errors.Annotate(err, "Failed to get existing MachineLSE").Err()
		}

		// Validate the input. Not passing the update mask as there is a different validation for dut.
		if err := validateUpdateMachineLSE(ctx, oldMachineLse, machineLse, nil); err != nil {
			return errors.Annotate(err, "Validation error - Failed to update ChromeOSMachineLSEDUT").Err()
		}

		// Validate the update mask and process it.
		if mask != nil && len(mask.Paths) > 0 {
			if err := validateUpdateMachineLSEDUTMask(mask, machineLse); err != nil {
				return err
			}
			machineLse, err = processUpdateMachineLSEUpdateMask(ctx, proto.Clone(oldMachineLse).(*ufspb.MachineLSE), machineLse, mask)
			if err != nil {
				return err
			}
		}

		var machine *ufspb.Machine
		if len(machineLse.GetMachines()) > 0 {
			// Get machine to get lab and rack info for machineLse table indexing.
			machine, err = GetMachine(ctx, machineLse.GetMachines()[0])
			if err != nil {
				return errors.Annotate(err, "Unable to get machine %s", machineLse.GetMachines()[0]).Err()
			}
			setOutputField(ctx, machine, machineLse)
		}

		machineLses := []*ufspb.MachineLSE{machineLse}

		// Check if the DUT has Servo information.
		// Update Labstation MachineLSE with new Servo info.
		newServo := machineLse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetServo()
		if newServo != nil {
			// Check if the Labstation MachineLSE exists in the system.
			newLabstationMachineLse, err := getLabstationMachineLSE(ctx, newServo.GetServoHostname())
			if err != nil {
				return err
			}
			// Check if a servo port is assigned. Assign one if its not.
			if err := assignServoPortIfMissing(newLabstationMachineLse, newServo); err != nil {
				return err
			}
			cleanPreDeployFields(newServo)
			// Check if the ServoHostName and ServoPort are already in use.
			_, err = validateServoInfoForDUT(ctx, newServo, machineLse.GetName())
			if err != nil {
				return err
			}

			// Check if the servo port and serial are available on the labstation.
			if err := validateServoForLabstation(newServo, newLabstationMachineLse); err != nil {
				return err
			}

			// For logging new Labstation changes.
			hcNewLabstation := getHostHistoryClient(newLabstationMachineLse)

			// Update the Labstation MachineLSE with new Servo information.
			oldServo := oldMachineLse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetServo()
			// check if the DUT is connected to the same Labstation or different Labstation.
			if newServo.GetServoHostname() == oldServo.GetServoHostname() {
				newLabstationMachineLseClone := proto.Clone(newLabstationMachineLse).(*ufspb.MachineLSE)
				// DUT is connected to the same Labstation,
				// replace the oldServo entry from the Labstation with the newServo entry
				replaceServoEntryInLabstation(oldServo, newServo, newLabstationMachineLse)
				machineLses = append(machineLses, newLabstationMachineLse)
				hcNewLabstation.LogMachineLSEChanges(newLabstationMachineLseClone, newLabstationMachineLse)
			} else {
				// DUT is connected to a different Labstation,
				// remove the oldServo entry of DUT form oldLabstationMachineLse
				oldLabstationMachineLse, err := inventory.GetMachineLSE(ctx, oldServo.GetServoHostname())
				if err != nil {
					return err
				}
				hcOldLabstation := getHostHistoryClient(oldLabstationMachineLse)
				// Make a copy to log the changes for the labstation (servo host) being replaced.
				oldLabstationMachineLseCopy := proto.Clone(oldLabstationMachineLse).(*ufspb.MachineLSE)

				removeServoEntryFromLabstation(oldServo, oldLabstationMachineLse)

				// Log changes to history.
				hcOldLabstation.LogMachineLSEChanges(oldLabstationMachineLseCopy, oldLabstationMachineLse)
				if err := hcOldLabstation.SaveChangeEvents(ctx); err != nil {
					return err
				}

				machineLses = append(machineLses, oldLabstationMachineLse)

				// Make a copy to log changes for the replacing labstation (servo host).
				newLabstationMachineLseCopy := proto.Clone(newLabstationMachineLse).(*ufspb.MachineLSE)
				// Append the newServo entry of DUT to the newLabstationMachineLse.
				appendServoEntryToLabstation(newServo, newLabstationMachineLse)
				machineLses = append(machineLses, newLabstationMachineLse)
				hcNewLabstation.LogMachineLSEChanges(newLabstationMachineLseCopy, newLabstationMachineLse)
			}
			if err := hcNewLabstation.SaveChangeEvents(ctx); err != nil {
				return err
			}
		}

		// BatchUpdate both DUT and Labstation(s)
		_, err = inventory.BatchUpdateMachineLSEs(ctx, machineLses)
		if err != nil {
			logging.Errorf(ctx, "Failed to BatchUpdate ChromeOSMachineLSEDUTs %s", err)
			return err
		}
		hc.LogMachineLSEChanges(oldMachineLse, machineLse)

		// Update states
		if err := hc.stUdt.addLseStateHelper(ctx, machineLse, machine); err != nil {
			return err
		}
		return hc.SaveChangeEvents(ctx)
	}
	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to update MachineLSE DUT in datastore: %s", err)
		return nil, err
	}
	return machineLse, nil
}

// assignServoPortIfMissing assigns a servo port to the given servo
// if it's missing. Returns error if the port is out of range.
func assignServoPortIfMissing(labstation *ufspb.MachineLSE, newServo *ufslab.Servo) error {
	// If servo port is assigned, nothing is modified.
	if newServo.GetServoPort() != 0 {
		return nil
	}
	// If the servo is assigned in an invalid range return error
	if port := newServo.GetServoPort(); port > servoPortMax || port < servoPortMin {
		return errors.Reason("Servo port %v is invalid. Valid servo port range [%v, %v]", port, servoPortMax, servoPortMin).Err()
	}
	// If servo is  a servo v3 host then assign port 9999
	// TODO(anushruth): Avoid hostname regex by querying machine.
	if servoV3HostnameRegex.MatchString(newServo.GetServoHostname()) {
		newServo.ServoPort = int32(servoPortMax)
		return nil
	}
	ports := make(map[int32]struct{}) // set of ports
	servos := labstation.GetChromeosMachineLse().GetDeviceLse().GetLabstation().GetServos()
	for _, servo := range servos {
		ports[servo.GetServoPort()] = struct{}{} // Assign an empty struct. Note: Empty structs don't take memory
	}
	for idx := int32(servoPortMax); idx >= int32(servoPortMin); idx-- {
		// Assign the highest port available to the servo
		if _, ok := ports[idx]; !ok {
			newServo.ServoPort = int32(idx)
			break
		}
	}
	return nil
}

// validateDeviceConfig checks if the corresponding device config exists in IV2
//
// Checks if the device configuration is known by querying IV2. Returns error if the device config doesn't exist.
func validateDeviceConfig(ctx context.Context, dut *ufspb.Machine) error {
	devConfigID, err := extractDeviceConfigID(dut)
	if err != nil {
		return err
	}

	es, err := external.GetExternalServerInterface(ctx)
	if err != nil {
		return err
	}

	inv2Client, err := es.NewCrosInventoryInterfaceFactory(ctx, config.Get(ctx).GetCrosInventoryHost())
	if err != nil {
		return err
	}

	resp, err := inv2Client.DeviceConfigsExists(ctx, &iv2api.DeviceConfigsExistsRequest{
		ConfigIds: []*device.ConfigId{devConfigID},
	})

	if err != nil {
		return errors.Annotate(err, "Device config validation failed").Err()
	}
	if !resp.GetExists()[0] {
		return errors.Reason("Device config doesn't exist").Err()
	}
	return nil
}

// validateServoForLabstation validates if the servo info is assigned elsewhere on the labstation.
func validateServoForLabstation(servo *ufslab.Servo, labstation *ufspb.MachineLSE) error {
	servos := labstation.GetChromeosMachineLse().GetDeviceLse().GetLabstation().GetServos()
	port := servo.GetServoPort()
	serial := servo.GetServoSerial()
	host := servo.GetServoHostname()
	for _, s := range servos {
		if s.GetServoPort() == port && s.GetServoSerial() == serial && s.GetServoHostname() == host {
			// Reusing the same servo.
			return nil
		}
		if s.GetServoPort() == port {
			return errors.Reason("Port %v is already taken on %v.", port, host).Err()
		}
		if s.GetServoSerial() == serial {
			return errors.Reason("Servo %v is already in use on %v", serial, host).Err()
		}
	}
	return nil
}

// extractDeviceConfigID returns a corresponding ConfigID object from machine.
func extractDeviceConfigID(dut *ufspb.Machine) (*device.ConfigId, error) {
	crosMachine := dut.GetChromeosMachine()
	if crosMachine == nil {
		return nil, errors.Reason("Invalid machine type. Not a chrome OS machine").Err()
	}

	// Convert the build target and model to lower case to avoid mismatch due to case.
	buildTarget := strings.ToLower(crosMachine.GetBuildTarget())
	model := strings.ToLower(crosMachine.GetModel())
	return &device.ConfigId{
		PlatformId: &device.PlatformId{
			Value: buildTarget,
		},
		ModelId: &device.ModelId{
			Value: model,
		},
	}, nil

}

// cleanPreDeployFields clears servo type and topology.
func cleanPreDeployFields(servo *ufslab.Servo) {
	servo.ServoType = ""
	servo.ServoTopology = nil
}

// validateUpdateMachineLSEDUTMask validates the input mask for the given machineLSE.
func validateUpdateMachineLSEDUTMask(mask *field_mask.FieldMask, machinelse *ufspb.MachineLSE) error {
	var servo *ufslab.Servo
	var rpm *ufslab.RPM
	var dut *ufslab.DeviceUnderTest

	// GetChromeosMachineLse should return an object. Otherwise UpdateDUT isn't called
	if deviceLse := machinelse.GetChromeosMachineLse().GetDeviceLse(); deviceLse != nil {
		dut = deviceLse.GetDut()
	}
	if dut != nil {
		if peripherals := dut.GetPeripherals(); peripherals != nil {
			servo = peripherals.GetServo()
			rpm = peripherals.GetRpm()
		}
	}

	if mask != nil {
		// validate the give field mask
		for _, path := range mask.Paths {
			switch path {
			case "name":
				return status.Error(codes.InvalidArgument, "validateUpdateMachineLSEDUTUpdateMask - name cannot be updated, delete and create a new machinelse instead")
			case "update_time":
				return status.Error(codes.InvalidArgument, "validateUpdateMachineLSEDUTUpdateMask - update_time cannot be updated, it is a Output only field")
			case "machines":
				if machinelse.GetMachines() == nil || len(machinelse.GetMachines()) == 0 || machinelse.GetMachines()[0] == "" {
					return status.Error(codes.InvalidArgument, "machines field cannot be empty/nil.")
				}
			case "deploymentTicket":
			case "tags":
			case "description":
			case "resourceState":
				// valid fields, nothing to validate.
			default:
				if strings.HasPrefix(path, "dut") {
					// TODO(anushruth): Support update mask for other peripherals
					if strings.HasPrefix(path, "dut.servo") {
						if err := validateUpdateDUTServoMask(path, servo); err != nil {
							return err
						}
						continue
					}
					if strings.HasPrefix(path, "dut.rpm") {
						if err := validateUpdateDUTRPMMask(path, rpm); err != nil {
							return err
						}
						continue
					}
					if err := validateUpdateDUTMask(path, dut); err != nil {
						return err
					}
					continue
				}
				return status.Errorf(codes.InvalidArgument, "validateUpdateMachineLSEDUTUpdateMask - unsupported update mask path %q", path)
			}
		}
	}
	return nil
}

// validateUpdateDUTMask validates the input mask for dut.
func validateUpdateDUTMask(path string, dut *ufslab.DeviceUnderTest) error {
	if dut == nil {
		return status.Errorf(codes.InvalidArgument, "validateUpdateDUTMask - missing dut info to update %q", path)
	}
	switch path {
	case "dut.hostname":
		return status.Error(codes.InvalidArgument, "validateUpdateDUTMask - hostname cannot be updated")
	case "dut.pools":
		if len(dut.GetPools()) == 0 {
			return status.Errorf(codes.InvalidArgument, "validateUpdateDUTMask - missing pools to update %q", path)
		}
	default:
		return status.Errorf(codes.InvalidArgument, "validateUpdateDUTMask - unsupported update mask path %q", path)
	}
	return nil
}

// validateUpdateDUTServoMask validates the input mask for servo.
func validateUpdateDUTServoMask(path string, servo *ufslab.Servo) error {
	if servo == nil {
		return status.Errorf(codes.InvalidArgument, "validateUpdateDUTMask - missing servo parameters for %q", path)
	}
	switch path {
	case "dut.servo.hostname":
		if servo.GetServoHostname() == "" {
			return status.Errorf(codes.InvalidArgument, "validateUpdateDUTServoMask - missing servo hostname for %q", path)
		}
	case "dut.servo.port": // ServoPort can be int32(0) as it will be auto assigned if only the mask is present
	case "dut.servo.serial":
		if servo.GetServoSerial() == "" {
			return status.Errorf(codes.InvalidArgument, "validateUpdateDUTServoMask - missing servo serial for %q", path)
		}
	default:
		return status.Errorf(codes.InvalidArgument, "validateUpdateDUTServoMask - unsupported update mask path %q", path)
	}
	return nil
}

// valiteUpdateDUTRPMMask validates the input rpm mask.
func validateUpdateDUTRPMMask(path string, rpm *ufslab.RPM) error {
	if rpm == nil {
		return status.Errorf(codes.InvalidArgument, "validateUpdateDUTMask - missing rpm parameters for %q", path)
	}
	switch path {
	case "dut.rpm.host":
		if rpm.GetPowerunitName() == "" {
			return status.Errorf(codes.InvalidArgument, "validateUpdateDUTRPMMask - missing hostname for %q", path)
		}
	case "dut.rpm.outlet":
		if rpm.GetPowerunitOutlet() == "" {
			return status.Errorf(codes.InvalidArgument, "validateUpdateDUTRPMMask - missing outlet for %q", path)
		}
	default:
		return status.Errorf(codes.InvalidArgument, "validateUpdateDUTRPMMask - unsupported update mask path %q", path)
	}
	return nil
}

// processUpdateMachineLSEUpdateMask process the update mask and returns the machine lse with updated parameters.
func processUpdateMachineLSEUpdateMask(ctx context.Context, oldMachineLse, newMachineLse *ufspb.MachineLSE, mask *field_mask.FieldMask) (*ufspb.MachineLSE, error) {
	// Extract all the peripherals to avoid doing it for every update in loop.
	var oldServo, newServo *ufslab.Servo
	var oldRPM, newRPM *ufslab.RPM
	var oldPeripherals *ufslab.Peripherals
	oldDut := oldMachineLse.GetChromeosMachineLse().GetDeviceLse().GetDut()
	newDut := newMachineLse.GetChromeosMachineLse().GetDeviceLse().GetDut()
	if oldDut != nil {
		if oldPeripherals = oldDut.GetPeripherals(); oldPeripherals != nil {
			oldServo = oldPeripherals.GetServo()
			oldRPM = oldPeripherals.GetRpm()
		}
	}
	if newDut != nil {
		if newPeripherals := newDut.GetPeripherals(); newPeripherals != nil {
			newServo = newPeripherals.GetServo()
			newRPM = newPeripherals.GetRpm()
		}
	}
	for _, path := range mask.Paths {
		switch path {
		case "machines":
			// Get machine to get zone and rack info for machinelse table indexing
			machine, err := GetMachine(ctx, newMachineLse.GetMachines()[0])
			if err != nil {
				return oldMachineLse, errors.Annotate(err, "Unable to get machine %s", newMachineLse.GetMachines()[0]).Err()
			}
			oldMachineLse.Machines = newMachineLse.GetMachines()
			// Check permission
			if err := util.CheckPermission(ctx, util.InventoriesUpdate, machine.GetRealm()); err != nil {
				return oldMachineLse, err
			}
			setOutputField(ctx, machine, oldMachineLse)
			if err := updateIndexingForMachineLSEResources(ctx, oldMachineLse, map[string]string{"zone": machine.GetLocation().GetZone().String()}); err != nil {
				return oldMachineLse, errors.Annotate(err, "failed to update zone indexing").Err()
			}
		case "mlseprototype":
			oldMachineLse.MachineLsePrototype = newMachineLse.GetMachineLsePrototype()
		case "resourceState":
			oldMachineLse.ResourceState = newMachineLse.GetResourceState()
		case "tags":
			oldMachineLse.Tags = mergeTags(oldMachineLse.GetTags(), newMachineLse.GetTags())
		case "description":
			oldMachineLse.Description = newMachineLse.Description
		case "deploymentTicket":
			oldMachineLse.DeploymentTicket = newMachineLse.GetDeploymentTicket()
		default:
			if strings.HasPrefix(path, "dut") {
				if strings.HasPrefix(path, "dut.servo") {
					oldPeripherals.Servo = processUpdateMachineLSEServoMask(oldServo, newServo, path)
				}
				if strings.HasPrefix(path, "dut.rpm") {
					oldPeripherals.Rpm = processUpdateMachineLSERPMMask(oldRPM, newRPM, path)
				}
				oldDut = processUpdateMachineLSEDUTMask(oldDut, newDut, path)
			}
		}
	}
	// return existing/old machinelse with new updated values.
	return oldMachineLse, nil
}

// processUpdateMachineLSEUDTMask returns updated dut with the new parameters from the mask.
func processUpdateMachineLSEDUTMask(oldDut, newDut *ufslab.DeviceUnderTest, path string) *ufslab.DeviceUnderTest {
	switch path {
	case "dut.pools":
		oldDut.Pools = newDut.GetPools()
	}
	return oldDut
}

// processUpdateMachineLSEServoMask returns servo with new updated params from the mask.
func processUpdateMachineLSEServoMask(oldServo, newServo *ufslab.Servo, path string) *ufslab.Servo {
	switch path {
	case "dut.servo.hostname":
		oldServo.ServoHostname = newServo.GetServoHostname()
	case "dut.servo.port":
		oldServo.ServoPort = newServo.GetServoPort()
	case "dut.servo.serial":
		oldServo.ServoSerial = newServo.GetServoSerial()
	}
	return oldServo
}

// processUpdateMacineLSERPMMask returns rpm with new updated params from the mask
func processUpdateMachineLSERPMMask(oldRPM, newRPM *ufslab.RPM, path string) *ufslab.RPM {
	switch path {
	case "dut.rpm.host":
		oldRPM.PowerunitName = newRPM.GetPowerunitName()
	case "dut.rpm.outlet":
		oldRPM.PowerunitOutlet = newRPM.GetPowerunitOutlet()
	}
	return oldRPM
}
