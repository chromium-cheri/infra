// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"testing"

	"github.com/golang/protobuf/proto"
	"github.com/google/go-cmp/cmp"
	"go.chromium.org/chromiumos/config/go/payload"
)

const exampleTextConfigBundle = `
components: [
	{
		audio_codec: {
			name: "i2c-XXXXXX:00"
		},
		id: {
			value: "i2c_XXXXXX_00"
		},
		name: "i2c-XXXXXX:00"
	},
	{
		audio_codec: {
			name: "XXXXXX"
		},
		id: {
			value: "XXXXXX"
		},
		name: "XXXXXX"
	},
	{
		bluetooth: {
			usb: {
				bcd_device: "0000",
				product_id: "0000",
				vendor_id: "0000"
			}
		},
		id: {
			value: "bluetooth_xxxxxx"
		},
		name: "bluetooth_xxxxxx"
	},
	{
		bluetooth: {
			usb: {
				bcd_device: "0001",
				product_id: "0001",
				vendor_id: "0001"
			}
		},
		id: {
			value: "bluetooth_xxxxxx"
		},
		name: "bluetooth_xxxxxx"
	},
	{
		id: {
			value: "IntelR_CoreTM_xxxxxx"
		},
		soc: {
			cores: 8,
			family: {
				arch: X86_64,
				name: "I7-10510U"
			},
			model: "Intel(R) Core(TM) xxxxxx"
		}
	},
	{
		ec_flash_chip: {
			part_number: "XXXXXX"
		},
		id: {
			value: "XXXXXX"
		},
		manufacturer_id: {
			value: "Nuvoton"
		}
	}
],
design_list: [
	{
		configs: [
			{
				hardware_features: {
					barreljack: {
						present: PRESENT
					},
					form_factor: {
						form_factor: CHROMEBOX
					},
					fw_config: {
						mask: 31,
						value: 1
					},
					usb_a: {
						count: {
							value: 5
						}
					},
					usb_c: {
						count: {
							value: 1
						}
					}
				},
				id: {
					value: "Genesis:XXXXXX"
				},
			}
		],
		id: {
			value: "Genesis"
		},
		name: "Genesis",
		program_id: {
			value: "Ambassador"
		}
	}
],
partner_list: [
	{
		id: {
			value: "Nuvoton"
		},
		name: "Nuvoton"
	},
	{
		id: {
			value: "Winbond"
		},
		name: "Winbond"
	}
]
`

func TestConvert(t *testing.T) {
	t.Parallel()

	var cb payload.ConfigBundle
	if err := proto.UnmarshalText(exampleTextConfigBundle, &cb); err != nil {
		t.Fatalf("Error unmarshalling example text: %s", err)
	}

	t.Run("convert label with existing correct field path", func(t *testing.T) {
		want := "label-partner_names:Nuvoton,Winbond"
		got, err := Convert("label-partner_names", "partner_list.id.value", &cb)
		if err != nil {
			t.Fatalf("Convert failed: %s", err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Convert returned unexpected diff (-want +got):\n%s", diff)
		}
	})

	t.Run("convert label with non-existent field path", func(t *testing.T) {
		want := ""
		got, err := Convert("label-test", "test.attr.id.value", &cb)
		if err == nil {
			t.Fatalf("Convert passed with no errors")
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Convert returned unexpected diff (-want +got):\n%s", diff)
		}
	})
}
