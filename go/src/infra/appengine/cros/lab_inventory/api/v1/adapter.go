// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

import (
	"fmt"
	"strings"

	"go.chromium.org/chromiumos/infra/proto/go/device"
	"go.chromium.org/chromiumos/infra/proto/go/lab"
	"go.chromium.org/chromiumos/infra/proto/go/manufacturing"
	"infra/libs/skylab/inventory"
)

type attributes []*inventory.KeyValue

func (a *attributes) append(key string, value string) *attributes {
	if value == "" {
		return a
	}
	*a = append(*a, &inventory.KeyValue{
		Key:   &key,
		Value: &value,
	})
	return a
}

func setDutPeripherals(p *inventory.Peripherals, c *inventory.HardwareCapabilities, d *lab.Peripherals) {
	if d == nil {
		return
	}
	vTrue := true

	if chameleon := d.GetChameleon(); chameleon != nil {
		for _, c := range chameleon.GetChameleonPeripherals() {
			cType := inventory.Peripherals_ChameleonType(c)
			if cType != inventory.Peripherals_CHAMELEON_TYPE_INVALID {
				p.Chameleon = &vTrue
				p.ChameleonType = []inventory.Peripherals_ChameleonType{cType}
				p.AudioBoard = &chameleon.AudioBoard
			}
		}
	}

	if cameras := d.GetConnectedCamera(); cameras != nil {
		for _, c := range cameras {
			switch c.GetCameraType() {
			case lab.CameraType_CAMERA_HUDDLY:
				p.Huddly = &vTrue
			case lab.CameraType_CAMERA_PTZPRO2:
				p.Ptzpro2 = &vTrue
			}
		}
	}

	if audio := d.GetAudio(); audio != nil {
		p.AudioBox = &(audio.AudioBox)
		c.Atrus = &(audio.Atrus)
	}

	if wifi := d.GetWifi(); wifi != nil {
		p.Wificell = &(wifi.Wificell)
		if wifi.GetAntennaConn() == lab.Wifi_CONN_CONDUCTIVE {
			p.Conductive = &vTrue
		}
	}

	if touch := d.GetTouch(); touch != nil {
		p.Mimo = &(touch.Mimo)
	}

	carrier := inventory.HardwareCapabilities_Carrier(inventory.HardwareCapabilities_Carrier_value[d.GetCarrier()])
	c.Carrier = &carrier
	p.Camerabox = &(d.Camerabox)
}

func setManufacturingConfig(l *inventory.SchedulableLabels, m *manufacturing.Config) {
	l.Phase = (*inventory.SchedulableLabels_Phase)(&(m.DevicePhase))
	l.Cr50Phase = (*inventory.SchedulableLabels_CR50_Phase)(&(m.Cr50Phase))
	// TODO (guocb) cr50_key_env?
}

func setDeviceConfig(p *inventory.Peripherals, c *inventory.HardwareCapabilities, d *device.Config) {
	if d == nil {
		return
	}
	c.GpuFamily = &(d.GpuFamily)
	var graphics string
	switch d.Graphics {
	case device.Config_GRAPHICS_GL:
		graphics = "gl"
	case device.Config_GRAPHICS_GLE:
		graphics = "gles"
	}
	c.Graphics = &graphics

	vTrue := true
	for _, f := range d.GetHardwareFeatures() {
		switch f {
		case device.Config_HARDWARE_FEATURE_BLUETOOTH:
			c.Bluetooth = &vTrue
		case device.Config_HARDWARE_FEATURE_FLASHROM:
			c.Flashrom = &vTrue
		case device.Config_HARDWARE_FEATURE_HOTWORDING:
			c.Hotwording = &vTrue
		case device.Config_HARDWARE_FEATURE_INTERNAL_DISPLAY:
			c.InternalDisplay = &vTrue
		case device.Config_HARDWARE_FEATURE_LUCID_SLEEP:
			c.Lucidsleep = &vTrue
		case device.Config_HARDWARE_FEATURE_WEBCAM:
			c.Webcam = &vTrue
		case device.Config_HARDWARE_FEATURE_STYLUS:
			p.Stylus = &vTrue
		case device.Config_HARDWARE_FEATURE_TOUCHPAD:
			c.Touchpad = &vTrue
		case device.Config_HARDWARE_FEATURE_TOUCHSCREEN:
			c.Touchscreen = &vTrue
		}
	}
	var power string
	switch pr := d.GetPower(); pr {
	case device.Config_POWER_SUPPLY_AC_ONLY:
		power = "AC_only"
	case device.Config_POWER_SUPPLY_BATTERY:
		power = "battery"
	}
	c.Power = &power

	if st := d.GetStorage(); st != device.Config_STORAGE_UNSPECIFIED {
		// Extract the storge type, e.g. "STORAGE_SSD" -> "ssd".
		storage := strings.ToLower(strings.SplitAfterN(string(st), "_", 2)[1])
		c.Storage = &storage
	}

	if videoAcc := d.GetVideoAccelerationSupports(); videoAcc != nil {
		var acc []inventory.HardwareCapabilities_VideoAcceleration
		for _, v := range videoAcc {
			acc = append(acc, inventory.HardwareCapabilities_VideoAcceleration(v))
		}
		c.VideoAcceleration = acc
	}
}

// AdaptToV1DutSpec adapts ExtendedDeviceData to inventory.DeviceUnderTest of
// inventory v1.
func AdaptToV1DutSpec(data *ExtendedDeviceData) (*inventory.DeviceUnderTest, error) {

	p := data.LabConfig.GetDut().GetPeripherals()
	var attrs attributes
	attrs.
		append("HWID", data.LabConfig.ManufacturingId.GetValue()).
		append("serial_number", data.LabConfig.SerialNumber).
		append("powerunit_hostname", p.Rpm.PowerunitName).
		append("powerunit_outlet", p.Rpm.PowerunitOutlet).
		append("servo_host", p.Servo.ServoHostname).
		append("servo_port", fmt.Sprintf("%v", p.Servo.ServoPort)).
		append("servo_type", p.Servo.ServoType).
		append("servo_serial", p.Servo.ServoSerial)

	peri := inventory.Peripherals{}
	capa := inventory.HardwareCapabilities{}
	setDutPeripherals(&peri, &capa, p)
	ostype := inventory.SchedulableLabels_OS_TYPE_CROS

	dut := inventory.DeviceUnderTest{
		Common: &inventory.CommonDeviceSpecs{
			Id:           &(data.LabConfig.GetId().Value),
			SerialNumber: &(data.LabConfig.SerialNumber),
			Hostname:     &(data.LabConfig.GetDut().Hostname),
			Attributes:   attrs,
			Labels: &inventory.SchedulableLabels{
				OsType:   &ostype,
				Platform: &(data.LabConfig.GetDeviceConfigId().GetPlatformId().Value),
				Board:    &(data.LabConfig.GetDeviceConfigId().GetPlatformId().Value),
				Brand:    &(data.LabConfig.GetDeviceConfigId().GetBrandId().Value),
				Model:    &(data.LabConfig.GetDeviceConfigId().GetModelId().Value),
				Sku:      &(data.LabConfig.GetDeviceConfigId().GetVariantId().Value),
				HwidSku:  &(data.HwidData.Sku),
				Variant: []string{
					data.HwidData.GetVariant(),
				},
			},
		},
	}
	return &dut, nil
}
