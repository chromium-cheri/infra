// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package duttemplate

import (
	"infra/libs/skylab/inventory"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/luci/common/errors"
)

func New(duts []*inventory.DeviceUnderTest, helptext string) (string, error) {
	ts := make([]string, 0, len(duts))
	for _, d := range duts {
		t, err := serialize(d)
		if err != nil {
			return "", errors.Annotate(err, "new duttemplate").Err()
		}
		ts = append(ts, t)
	}
	e, err := getExample()
	if err != nil {
		return "", errors.Annotate(err, "new duttemplate").Err()
	}

	parts := []string{commentLines(header)}
	if helptext != "" {
		parts = append(parts, commentLines(helptext))
	}
	parts = append(parts, ts...)
	parts = append(parts, commentLines(e))
	return strings.Join(parts, "\n\n"), nil
}

func Parse(text string) ([]*inventory.DeviceUnderTest, error) {
	text = dropCommentLines(text)
	duts, err := deserialize(text)
	if err != nil {
		return nil, errors.Annotate(err, "parse dut").Err()
	}
	return duts, nil
}

func getExample() (string, error) {
	es, err := deserialize(example)
	if err != nil {
		return "", errors.Annotate(err, "get example").Err()
	}
	if len(es) != 1 {
		return "", errors.Reason("get example: deserialized to %d DUTs, want 1", len(es)).Err()
	}
	t, err := serialize(es[0])
	if err != nil {
		return "", errors.Annotate(err, "get example").Err()
	}
	return t, nil
}

func serialize(dut *inventory.DeviceUnderTest) (string, error) {
	m := jsonpb.Marshaler{
		EnumsAsInts: false,
		Indent:      "  ",
	}
	var w strings.Builder
	err := m.Marshal(&w, dut)
	return w.String(), err
}

func deserialize(text string) ([]*inventory.DeviceUnderTest, error) {
	text = "{ \"duts\": [\n" + text + "\n]}"
	var lab inventory.Lab
	err := jsonpb.Unmarshal(strings.NewReader(text), &lab)
	return lab.Duts, err
}

func commentLines(s string) string {
	ls := strings.Split(s, "\n")
	for i, l := range ls {
		if !strings.HasPrefix(l, commentPrefix) {
			ls[i] = commentPrefix + l
		}
	}
	return strings.Join(ls, "\n")
}

func dropCommentLines(s string) string {
	ls := strings.Split(s, "\n")
	filtered := make([]string, 0, len(ls))
	for _, l := range ls {
		if !strings.HasPrefix(l, commentPrefix) {
			filtered = append(filtered, l)
		}
	}
	return strings.Join(filtered, "\n")
}

const commentPrefix = "# "

const header = `
This is a template for adding / updating DUT common specs

All lines starting with # will be ignored.

An example of a fully populated DUT is provided at the bottom as a reference.
The actual values included in the template are examples only and may not be
ensible defaults for your DUT.`

const example = `{
        "common": {
                "attributes": [
                        {
                                "key": "HWID",
                                "value": "BLAZE E2A-E3G-B5D-A37"
                        },
                        {
                                "key": "powerunit_hostname",
                                "value": "chromeos4-row7_8-rack7-rpm2"
                        },
                        {
                                "key": "powerunit_outlet",
                                "value": ".A11"
                        },
                        {
                                "key": "serial_number",
                                "value": "5CD45009QJ"
                        },
                        {
                                "key": "stashed_labels",
                                "value": "board_freq_mem:nyan_blaze_2.1GHz_4GB,sku:blaze_cpu_nyan_4Gb"
                        }
                ],
                "environment": "ENVIRONMENT_STAGING",
                "hostname": "chromeos4-row7-rack7-host11",
                "id": "140e9f86-ffef-49ea-bb07-40494e0b0481",
                "labels": {
                        "arc": false,
                        "board": "nyan_blaze",
                        "capabilities": {
                                "atrus": false,
                                "bluetooth": true,
                                "carrier": "CARRIER_INVALID",
                                "detachablebase": false,
                                "flashrom": false,
                                "gpuFamily": "tegra",
                                "graphics": "gles",
                                "hotwording": false,
                                "internalDisplay": true,
                                "lucidsleep": false,
                                "modem": "",
                                "power": "battery",
                                "storage": "mmc",
                                "telephony": "",
                                "webcam": true,
                                "touchpad": true,
                                "videoAcceleration": [
                                        "VIDEO_ACCELERATION_H264",
                                        "VIDEO_ACCELERATION_ENC_H264",
                                        "VIDEO_ACCELERATION_VP8",
                                        "VIDEO_ACCELERATION_ENC_VP8"
                                ]
                        },
                        "cr50Phase": "CR50_PHASE_INVALID",
                        "criticalPools": [
                                "DUT_POOL_SUITES",
                                "DUT_POOL_SUITES"
                        ],
                        "ctsAbi": [
                                "CTS_ABI_ARM"
                        ],
                        "ecType": "EC_TYPE_CHROME_OS",
                        "model": "nyan_blaze",
                        "osType": "OS_TYPE_CROS",
                        "peripherals": {
                                "audioBoard": false,
                                "audioBox": false,
                                "audioLoopbackDongle": true,
                                "chameleon": false,
                                "chameleonType": "CHAMELEON_TYPE_INVALID",
                                "conductive": false,
                                "huddly": false,
                                "mimo": false,
                                "servo": true,
                                "stylus": false,
                                "wificell": false
                        },
                        "phase": "PHASE_MP",
                        "platform": "nyan_blaze",
                        "referenceDesign": "",
                        "testCoverageHints": {
                                "chaosDut": false,
                                "chromesign": false,
                                "hangoutApp": false,
                                "meetApp": false,
                                "recoveryTest": false,
                                "testAudiojack": false,
                                "testHdmiaudio": false,
                                "testUsbaudio": false,
                                "testUsbprinting": false,
                                "usbDetect": false
                        }
                },
                "serialNumber": "5CD45009QJ"
        }
}`
