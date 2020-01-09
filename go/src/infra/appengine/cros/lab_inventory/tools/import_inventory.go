// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/auth"
	//"go.chromium.org/luci/auth/client/authcli"
	"github.com/golang/protobuf/proto"
	dev_proto "go.chromium.org/chromiumos/infra/proto/go/device"
	"go.chromium.org/chromiumos/infra/proto/go/lab"
	"go.chromium.org/chromiumos/infra/proto/go/manufacturing"
	"go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	apibq "infra/appengine/cros/lab_inventory/api/bigquery"
	api "infra/appengine/cros/lab_inventory/api/v1"
	"infra/libs/cros/lab_inventory/utils"
	"infra/libs/skylab/inventory"
)

/*
func newHTTPClient(ctx context.Context, f *authcli.Flags) (*http.Client, error) {
	o, err := f.Options()
	if err != nil {
		return nil, errors.Annotate(err, "failed to get auth options").Err()
	}
	a := auth.NewAuthenticator(ctx, auth.OptionalLogin, o)
	c, err := a.Client()
	if err != nil {
		return nil, errors.Annotate(err, "failed to create HTTP client").Err()
	}
	return c, nil
}

/*
var defaultAuthOptions = auth.Options{
	// Note that ClientSecret is not really a secret since it's hardcoded into
	// the source code (and binaries). It's totally fine, as long as it's callback
	// URI is configured to be 'localhost'. If someone decides to reuse such
	// ClientSecret they have to run something on user's local machine anyway
	// to get the refresh_token.
	ClientID:     "446450136466-2hr92jrq8e6i4tnsa56b52vacp7t3936.apps.googleusercontent.com",
	ClientSecret: "uBfbay2KCy9t4QveJ-dOqHtp",
	SecretsDir:   SecretsDir(),
	Scopes:       []string{auth.OAuthScopeEmail, gitiles.OAuthScope},
}

*/
var authOptions = auth.Options{
	Method:                 auth.ServiceAccountMethod,
	ServiceAccountJSONPath: os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
}

func main() {
	if err := innerMain(); err != nil {
		log.Fatal(err)
	}
}

func getClient(ctx context.Context, server string) (api.InventoryClient, error) {
	authn := auth.NewAuthenticator(ctx, auth.SilentLogin, authOptions)
	h, err := authn.Client()
	if err != nil {
		return nil, err
	}
	return api.NewInventoryPRPCClient(&prpc.Client{
		C: h,
		//Host: "cros-lab-inventory.appspot.com",
		Host: server,
	}), nil
}

var serverMap = map[string]string{
	"local": "localhost:8082",
	"prod":  "cros-lab-inventory.appspot.com",
	"dev":   "cros-lab-inventory-dev.appspot.com",
}

func getDutData(path string) (*inventory.Lab, error) {
	b, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, errors.Annotate(err, "load lab inventory %s", path).Err()
	}
	lab := inventory.Lab{}
	if err := inventory.LoadLabFromString(string(b), &lab); err != nil {
		return nil, errors.Annotate(err, "load lab inventory %s", path).Err()
	}
	return &lab, nil

}
func addServoToServoHost(servoHosts map[string]*lab.ChromeOSDevice, servo *lab.Servo) {
	hostname := servo.GetServoHostname()
	if hostname == "" {
		return
	}
	if _, exists := servoHosts[hostname]; !exists {
		servoHosts[hostname] = &lab.ChromeOSDevice{
			Device: &lab.ChromeOSDevice_Labstation{
				Labstation: &lab.Labstation{
					Hostname: hostname,
				},
			},
		}
	}
	servoHost := servoHosts[hostname].GetLabstation()
	servoHost.Servos = append(servoHost.Servos, servo)
}

func createLabstation(servoHosts map[string]*lab.ChromeOSDevice, olddata *inventory.DeviceUnderTest) {
	cmn := olddata.GetCommon()
	hostname := cmn.GetHostname()
	tmpdev := lab.ChromeOSDevice{
		Device: &lab.ChromeOSDevice_Labstation{
			Labstation: &lab.Labstation{
				Hostname: hostname,
			},
		},
	}
	if _, exists := servoHosts[hostname]; !exists {
		servoHosts[hostname] = &tmpdev
	}
	hwid := ""
	for _, attr := range cmn.GetAttributes() {
		if attr.GetKey() == "HWID" {
			hwid = attr.GetValue()
			break
		}
	}
	dev := servoHosts[hostname]
	dev.DeviceConfigId = &dev_proto.ConfigId{
		PlatformId: &dev_proto.PlatformId{
			Value: strings.ToLower(cmn.Labels.GetBoard()),
		},
		ModelId: &dev_proto.ModelId{
			Value: strings.ToLower(cmn.Labels.GetModel()),
		},
		VariantId: &dev_proto.VariantId{
			Value: strings.ToLower(cmn.Labels.GetHwidSku()),
		},
		// TODO (guocb) add brand ID back to device config ID.
		/*
			BrandId: &dev_proto.BrandId{
				Value: cmn.Labels.GetBrand(),
			},
		*/
	}
	dev.ManufacturingId = &manufacturing.ConfigID{
		Value: hwid,
	}
	dev.SerialNumber = cmn.GetSerialNumber()
	dev.Id = &lab.ChromeOSDeviceID{
		Value: cmn.GetId(),
	}
}
func getAntennaConn(peri *inventory.Peripherals) lab.Wifi_AntennaConnection {
	if peri.GetConductive() {
		return lab.Wifi_CONN_CONDUCTIVE
	}
	return lab.Wifi_CONN_OTA
}
func createDut(results *[]*lab.ChromeOSDevice, servoHosts map[string]*lab.ChromeOSDevice, olddata *inventory.DeviceUnderTest) {
	cmn := olddata.GetCommon()
	var servo *lab.Servo = nil
	var rpm *lab.RPM = nil
	hwid := ""
	for _, attr := range cmn.GetAttributes() {
		value := attr.GetValue()
		if strings.HasPrefix(value, "FAKE_") {
			continue
		}
		switch key := attr.GetKey(); key {
		case "HWID":
			hwid = value
		case "servo_host", "servo_port", "servo_serial", "servo_type":
			if value != "dummy_host" && value != "dummy_port" {
				if servo == nil {
					servo = new(lab.Servo)
				}
			} else {
				break
			}
			switch key {
			case "servo_host":
				servo.ServoHostname = value
			case "servo_port":
				if port, err := strconv.Atoi(value); err != nil {
					log.Print("invalid port: ", cmn.GetHostname(), ": ", value)
				} else {
					servo.ServoPort = int32(port)
				}
			case "servo_serial":
				servo.ServoSerial = value
			case "servo_type":
				servo.ServoType = value
			}

		case "powerunit_hostname", "powerunit_outlet":
			if rpm == nil {
				rpm = new(lab.RPM)
			}
			switch key {
			case "powerunit_hostname":
				rpm.PowerunitName = value
			case "powerunit_outlet":
				if rpm == nil {
					rpm = new(lab.RPM)
				}
				rpm.PowerunitOutlet = value

			}
		}
	}
	oldPeri := cmn.Labels.Peripherals
	oldCapa := cmn.Labels.Capabilities
	newdut := lab.ChromeOSDevice{
		DeviceConfigId: &dev_proto.ConfigId{
			PlatformId: &dev_proto.PlatformId{
				Value: cmn.Labels.GetPlatform(),
			},
			ModelId: &dev_proto.ModelId{
				Value: cmn.Labels.GetModel(),
			},
			VariantId: &dev_proto.VariantId{
				// Use sku instead of HwidSKU (which is from HWid server and can
				// be deprecated.)
				Value: cmn.Labels.GetSku(),
			},
			BrandId: &dev_proto.BrandId{
				Value: cmn.Labels.GetBrand(),
			},
		},
		ManufacturingId: &manufacturing.ConfigID{
			Value: hwid,
		},
		SerialNumber: cmn.GetSerialNumber(),
		Id: &lab.ChromeOSDeviceID{
			Value: cmn.GetId(),
		},
		Device: &lab.ChromeOSDevice_Dut{
			Dut: &lab.DeviceUnderTest{
				Hostname: cmn.GetHostname(),
				Peripherals: &lab.Peripherals{
					Chameleon: &lab.Chameleon{
						AudioBoard:           oldPeri.GetAudioBoard(),
						ChameleonPeripherals: getChameleonType(oldPeri),
					},
					Audio: &lab.Audio{
						AudioBox: oldPeri.GetAudioBox(),
						Atrus:    oldCapa.GetAtrus(),
					},
					Wifi: &lab.Wifi{
						Wificell:    oldPeri.GetWificell(),
						AntennaConn: getAntennaConn(oldPeri),
					},
					Touch: &lab.Touch{
						Mimo: oldPeri.GetMimo(),
					},
					Carrier:   oldCapa.GetCarrier().String(),
					Camerabox: oldPeri.GetCamerabox(),
				},
			},
		},
	}
	*results = append(*results, &newdut)

	if servo == nil && rpm == nil {
		return
	}
	peri := newdut.GetDut().Peripherals
	if servo != nil {
		addServoToServoHost(servoHosts, servo)
		peri.Servo = servo
	}
	if rpm != nil {
		peri.Rpm = rpm
	}
	getConnectedCamera(peri, oldPeri)
}

func createDevice(results *[]*lab.ChromeOSDevice, servoHosts map[string]*lab.ChromeOSDevice, olddata *inventory.DeviceUnderTest) {
	if ostype := olddata.GetCommon().GetLabels().GetOsType(); ostype == inventory.SchedulableLabels_OS_TYPE_LABSTATION {
		// create a labstation instead
		createLabstation(servoHosts, olddata)
	} else {
		createDut(results, servoHosts, olddata)
	}
}

func getConnectedCamera(peri *lab.Peripherals, oldPeri *inventory.Peripherals) {
	if oldPeri.GetHuddly() {
		peri.ConnectedCamera = append(peri.ConnectedCamera, &lab.Camera{
			CameraType: lab.CameraType_CAMERA_HUDDLY,
		})
	}
	if oldPeri.GetPtzpro2() {
		peri.ConnectedCamera = append(peri.ConnectedCamera, &lab.Camera{
			CameraType: lab.CameraType_CAMERA_PTZPRO2,
		})
	}
}

func getChameleonType(oldperi *inventory.Peripherals) []lab.ChameleonType {
	oldtypes := oldperi.GetChameleonType()
	newtype := make([]lab.ChameleonType, len(oldtypes))
	for i, v := range oldtypes {
		newtype[i] = lab.ChameleonType(v)
	}
	return newtype
}

func innerMain() error {
	dir := os.Args[2]
	fmt.Println("Usage: <cmd> <inventory_dir>")
	fmt.Println("get inventory")
	os.Chdir(dir)
	var labduts []*inventory.Lab
	_ = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if !info.IsDir() && strings.HasPrefix(path, "chromeos") {
			if dut, err := getDutData(path); err != nil {
				log.Print("Failed: ", path)
			} else {
				labduts = append(labduts, dut)
			}
		}
		return nil
	})
	devices := []*lab.ChromeOSDevice{}
	servoHosts := map[string]*lab.ChromeOSDevice{}
	// TODO (guocb) create labstation instance
	for _, oldlab := range labduts {
		for _, olddut := range oldlab.GetDuts() {
			createDevice(&devices, servoHosts, olddut)
		}
	}

	for i, d := range devices {
		if i == 0 {
			break
		}
		fmt.Println("===")
		fmt.Println(proto.MarshalTextString(d))
	}

	//printLabstation(servoHosts)
	labstations := make([]*lab.ChromeOSDevice, 0, len(servoHosts))
	for _, v := range servoHosts {
		labstations = append(labstations, v)
	}
	devices = append(devices, labstations...)
	//printDevices(devices)

	ctx := context.Background()
	/*
		// Upload to bigquery
		if err := uploadToBq(ctx, devices); err != nil {
			log.Fatalf("upload error %s", err)
		}
		/*/
	server := serverMap[os.Args[1]]
	ic, err := getClient(ctx, server)
	if err != nil {
		return err
	}
	rsp, err := ic.AddCrosDevices(ctx, &api.AddCrosDevicesRequest{
		Devices: devices,
	})
	if err != nil {
		return err
	}
	fmt.Println("added: ", len(rsp.PassedDevices))
	fmt.Println("failed: ", len(rsp.FailedDevices))
	//*/
	return nil
}

func printLabstation(servoHosts map[string]*lab.ChromeOSDevice) {
	for _, v := range servoHosts {
		fmt.Println("++++++")
		fmt.Println(proto.MarshalTextString(v))
	}
}

func uploadToBq(ctx context.Context, devices []*lab.ChromeOSDevice) error {
	project := "cros-lab-inventory"
	datasetID := "inventory"
	table := "lab"
	client, err := bigquery.NewClient(ctx, project)
	if err != nil {
		return err
	}
	up := bq.NewUploader(ctx, client, datasetID, table)
	up.SkipInvalidRows = true
	up.IgnoreUnknownValues = true
	msgs := make([]proto.Message, len(devices))
	now, _ := ptypes.TimestampProto(time.Now().UTC())
	for i, d := range devices {
		msgs[i] = &apibq.LabInventory{
			Device:      d,
			Hostname:    utils.GetHostname(d),
			Id:          d.GetId().GetValue(),
			UpdatedTime: now,
		}
	}

	fmt.Println("going upload ", len(msgs))
	return up.Put(ctx, msgs...)
}

func printDevices(devices []*lab.ChromeOSDevice) {
	for _, d := range devices {
		fmt.Println("+_+_+_+_+_+")
		fmt.Println(proto.MarshalTextString(d))
	}
}
