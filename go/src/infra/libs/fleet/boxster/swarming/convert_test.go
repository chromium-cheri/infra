// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"testing"

	"github.com/golang/protobuf/jsonpb"
	"github.com/google/go-cmp/cmp"
	"go.chromium.org/chromiumos/config/go/payload"
)

// TODO (justinsuen): jsonpb throws an error when working with the
// publicReplication field. "json: cannot unmarshal string into Go value of type
// map[string]json.RawMessage." The field is removed just for the unittests here
// but should not affect the functionality of the library as the protos will be
// directly unmarshaled from the datastore instead of a string representation.
const exampleTextFlatConfig = `
{
	"brandSwConfig": {
		"brandId": {
			"value": "ZZCR"
		}
	},
	"deviceBrand": {
		"brandCode": "ZZCR",
		"brandName": "TBD",
		"designId": {
			"value": "Ambassador"
		},
		"id": {
			"value": "ZZCR"
		}
	},
	"hwComponents": [
		{
			"audioCodec": {
				"name": "i2c-10EC5682:00"
			},
			"hwidLabel": "i2c_10EC5682_00",
			"hwidType": "audio_codec",
			"id": {
				"value": "i2c_10EC5682_00"
			},
			"name": "i2c-10EC5682:00"
		},
		{
			"audioCodec": {
				"name": "ehdaudio0D2"
			},
			"hwidLabel": "ehdaudio0D2",
			"hwidType": "audio_codec",
			"id": {
				"value": "ehdaudio0D2"
			},
			"name": "ehdaudio0D2"
		},
		{
			"audioCodec": {
				"name": "dmic-codec"
			},
			"hwidLabel": "dmic_codec",
			"hwidType": "audio_codec",
			"id": {
				"value": "dmic_codec"
			},
			"name": "dmic-codec"
		},
		{
			"audioCodec": {
				"name": "0000:00:1f.3"
			},
			"hwidLabel": "0000_00_1f_3",
			"hwidType": "audio_codec",
			"id": {
				"value": "0000_00_1f_3"
			},
			"name": "0000:00:1f.3"
		},
		{
			"bluetooth": {
				"usb": {
					"bcdDevice": "0002",
					"productId": "0026",
					"vendorId": "8087"
				}
			},
			"hwidLabel": "bluetooth_720a1fee",
			"hwidType": "bluetooth",
			"id": {
				"value": "bluetooth_720a1fee"
			},
			"name": "bluetooth_720a1fee"
		},
		{
			"hwidLabel": "IntelR_CoreTM_i7_10510U_CPU_1_80GHz",
			"hwidType": "cpu",
			"id": {
				"value": "IntelR_CoreTM_i7_10510U_CPU_1_80GHz"
			},
			"name": "IntelR_CoreTM_i7_10510U_CPU_1_80GHz",
			"soc": {
				"cores": 8,
				"family": {
					"arch": "X86_64",
					"name": "I7-10510U"
				},
				"model": "Intel(R) Core(TM) i7-10510U CPU @ 1.80GHz"
			}
		},
		{
			"hwidLabel": "HMA851S6JJR6N-VK_4096mb_0",
			"hwidType": "dram",
			"id": {
				"value": "HMA851S6JJR6N-VK_4096mb_0"
			},
			"memory": {
				"partNumber": "HMA851S6JJR6N-VK",
				"profile": {
					"sizeMegabytes": 4096,
					"type": "DDR4"
				}
			},
			"name": "HMA851S6JJR6N-VK_4096mb_0"
		},
		{
			"hwidLabel": "HMA851S6JJR6N-VK_4096mb_1",
			"hwidType": "dram",
			"id": {
				"value": "HMA851S6JJR6N-VK_4096mb_1"
			},
			"memory": {
				"partNumber": "HMA851S6JJR6N-VK",
				"profile": {
					"sizeMegabytes": 4096,
					"type": "DDR4"
				}
			},
			"name": "HMA851S6JJR6N-VK_4096mb_1"
		},
		{
			"hwidLabel": "HMA851S6DJR6N-XN_4096mb_0",
			"hwidType": "dram",
			"id": {
				"value": "HMA851S6DJR6N-XN_4096mb_0"
			},
			"memory": {
				"partNumber": "HMA851S6DJR6N-XN",
				"profile": {
					"sizeMegabytes": 4096,
					"type": "DDR4"
				}
			},
			"name": "HMA851S6DJR6N-XN_4096mb_0"
		},
		{
			"hwidLabel": "HMA851S6DJR6N-XN_4096mb_1",
			"hwidType": "dram",
			"id": {
				"value": "HMA851S6DJR6N-XN_4096mb_1"
			},
			"memory": {
				"partNumber": "HMA851S6DJR6N-XN",
				"profile": {
					"sizeMegabytes": 4096,
					"type": "DDR4"
				}
			},
			"name": "HMA851S6DJR6N-XN_4096mb_1"
		},
		{
			"hwidLabel": "M471A5244CB0-CWE_4096mb_0",
			"hwidType": "dram",
			"id": {
				"value": "M471A5244CB0-CWE_4096mb_0"
			},
			"memory": {
				"partNumber": "M471A5244CB0-CWE",
				"profile": {
					"sizeMegabytes": 4096,
					"type": "DDR4"
				}
			},
			"name": "M471A5244CB0-CWE_4096mb_0"
		},
		{
			"hwidLabel": "M471A5244CB0-CWE_4096mb_1",
			"hwidType": "dram",
			"id": {
				"value": "M471A5244CB0-CWE_4096mb_1"
			},
			"memory": {
				"partNumber": "M471A5244CB0-CWE",
				"profile": {
					"sizeMegabytes": 4096,
					"type": "DDR4"
				}
			},
			"name": "M471A5244CB0-CWE_4096mb_1"
		},
		{
			"ec": {
				"partNumber": "NPCX796F"
			},
			"hwidLabel": "NPCX796F",
			"hwidType": "embedded_controller",
			"id": {
				"value": "NPCX796F"
			},
			"manufacturerId": {
				"value": "Nuvoton"
			},
			"name": "NPCX796F"
		},
		{
			"hwidLabel": "W25Q128_V_M",
			"hwidType": "flash_chip",
			"id": {
				"value": "W25Q128_V_M"
			},
			"manufacturerId": {
				"value": "Winbond"
			},
			"name": "W25Q128_V_M",
			"systemFlashChip": {
				"partNumber": "W25Q128.V..M"
			}
		},
		{
			"hwidLabel": "storage_2560b6d9",
			"hwidType": "storage",
			"id": {
				"value": "storage_2560b6d9"
			},
			"name": "storage_2560b6d9",
			"storage": {
				"sectors": "250069680"
			}
		},
		{
			"hwidLabel": "SanDisk_SD9SN8W1",
			"hwidType": "storage",
			"id": {
				"value": "SanDisk_SD9SN8W1"
			},
			"name": "SanDisk SD9SN8W1",
			"storage": {
				"sectors": "250069680",
				"type": "SATA"
			}
		},
		{
			"hwidLabel": "storage_5d18aee1",
			"hwidType": "storage",
			"id": {
				"value": "storage_5d18aee1"
			},
			"name": "storage_5d18aee1",
			"storage": {
				"sectors": "250069680"
			}
		},
		{
			"hwidLabel": "storage_3104_5906",
			"hwidType": "storage",
			"id": {
				"value": "storage_3104_5906"
			},
			"name": "SSSTC CVB-8D128",
			"storage": {
				"sectors": "250069680",
				"type": "SATA"
			}
		},
		{
			"hwidLabel": "wireless_cc0c5701",
			"hwidType": "wireless",
			"id": {
				"value": "wireless_cc0c5701"
			},
			"name": "wireless_cc0c5701",
			"wifi": {
				"pci": {
					"deviceId": "0x02f0",
					"revisionId": "0x00",
					"vendorId": "0x8086"
				}
			}
		}
	],
	"hwDesign": {
		"configs": [
			{
				"hardwareFeatures": {
					"barreljack": {
						"present": "PRESENT"
					},
					"formFactor": {
						"formFactor": "CHROMEBOX"
					},
					"fwConfig": {
						"mask": 15,
						"value": 1
					},
					"usbA": {
						"count": {
							"value": 5
						}
					},
					"usbC": {
						"count": {
							"value": 1
						}
					}
				},
				"hardwareTopology": {
					"barreljack": {
						"description": {
							"EN": "90W BJ adapter"
						},
						"hardwareFeature": {
							"barreljack": {
								"present": "PRESENT"
							},
							"fwConfig": {
								"mask": 15,
								"value": 1
							}
						},
						"id": "90W",
						"type": "BARRELJACK"
					},
					"formFactor": {
						"description": {
							"EN": "Desktop chrome device."
						},
						"hardwareFeature": {
							"formFactor": {
								"formFactor": "CHROMEBOX"
							}
						},
						"id": "CHROMEBOX",
						"type": "FORM_FACTOR"
					},
					"motherboardUsb": {
						"description": {
							"EN": "1 Type C, 5 Type A USB"
						},
						"hardwareFeature": {
							"usbA": {
								"count": {
									"value": 5
								}
							},
							"usbC": {
								"count": {
									"value": 1
								}
							}
						},
						"id": "USB_C1_5A",
						"type": "MOTHERBOARD_USB"
					},
					"wifi": {
						"description": {
							"EN": "CNVi-based wifi module"
						},
						"hardwareFeature": {},
						"id": "WIFI_CNVI",
						"type": "WIFI"
					}
				},
				"id": {
					"value": "Ambassador:33554437"
				}
			}
		],
		"id": {
			"value": "Ambassador"
		},
		"name": "Ambassador",
		"programId": {
			"value": "Ambassador"
		}
	},
	"hwDesignConfig": {
		"hardwareFeatures": {
			"barreljack": {
				"present": "PRESENT"
			},
			"formFactor": {
				"formFactor": "CHROMEBOX"
			},
			"fwConfig": {
				"mask": 15,
				"value": 1
			},
			"usbA": {
				"count": {
					"value": 5
				}
			},
			"usbC": {
				"count": {
					"value": 1
				}
			}
		},
		"hardwareTopology": {
			"barreljack": {
				"description": {
					"EN": "90W BJ adapter"
				},
				"hardwareFeature": {
					"barreljack": {
						"present": "PRESENT"
					},
					"fwConfig": {
						"mask": 15,
						"value": 1
					}
				},
				"id": "90W",
				"type": "BARRELJACK"
			},
			"formFactor": {
				"description": {
					"EN": "Desktop chrome device."
				},
				"hardwareFeature": {
					"formFactor": {
						"formFactor": "CHROMEBOX"
					}
				},
				"id": "CHROMEBOX",
				"type": "FORM_FACTOR"
			},
			"motherboardUsb": {
				"description": {
					"EN": "1 Type C, 5 Type A USB"
				},
				"hardwareFeature": {
					"usbA": {
						"count": {
							"value": 5
						}
					},
					"usbC": {
						"count": {
							"value": 1
						}
					}
				},
				"id": "USB_C1_5A",
				"type": "MOTHERBOARD_USB"
			},
			"wifi": {
				"description": {
					"EN": "CNVi-based wifi module"
				},
				"hardwareFeature": {},
				"id": "WIFI_CNVI",
				"type": "WIFI"
			}
		},
		"id": {
			"value": "Ambassador:33554437"
		}
	},
	"program": {
		"designConfigConstraints": [
			{
				"features": {
					"embeddedController": {
						"ecType": "EC_CHROME",
						"present": "PRESENT"
					},
					"formFactor": {
						"formFactor": "CHROMEBOX"
					}
				},
				"level": "REQUIRED"
			},
			{
				"features": {
					"embeddedController": {
						"ecType": "EC_CHROME",
						"present": "PRESENT"
					},
					"formFactor": {
						"formFactor": "CHROMEBASE"
					}
				},
				"level": "REQUIRED"
			}
		],
		"designConfigIdSegments": [
			{
				"designId": {
					"value": "Ambassador"
				},
				"maxId": 33619967,
				"minId": 33554432
			},
			{
				"designId": {
					"value": "Genesis"
				},
				"maxId": 16842751,
				"minId": 16777216
			},
			{
				"designId": {
					"value": "Scout"
				},
				"maxId": 67174399,
				"minId": 67108864
			},
			{
				"designId": {
					"value": "Moonbuggy"
				},
				"maxId": 50397183,
				"minId": 50331648
			}
		],
		"deviceSignerConfigs": [
			{
				"brandId": {
					"value": "ZZCR"
				},
				"keyId": "DEFAULT"
			},
			{
				"brandId": {
					"value": "ANWJ"
				},
				"keyId": "DEFAULT"
			},
			{
				"brandId": {
					"value": "NCZK"
				},
				"keyId": "DEFAULT"
			},
			{
				"brandId": {
					"value": "BMTG"
				},
				"keyId": "AMBASSADORC"
			},
			{
				"brandId": {
					"value": "AMWG"
				},
				"keyId": "AMBASSADORD"
			},
			{
				"brandId": {
					"value": "GPAJ"
				},
				"keyId": "AMBASSADORE"
			}
		],
		"firmwareConfigurationSegments": [
			{
				"mask": 15,
				"name": "Barrel-jack power"
			},
			{
				"mask": 16,
				"name": "USB A Port 4"
			},
			{
				"mask": 224,
				"name": "Thermal solution"
			}
		],
		"id": {
			"value": "Ambassador"
		},
		"mosysPlatformName": "Puff",
		"name": "Ambassador"
	},
	"swConfig": {
		"audioConfigs": [
			{
				"boardFile": "common/audio/cras-config/board.ini",
				"cardConfigFile": "common/audio/cras-config/card_settings",
				"cardName": "sof-sof_rt5682",
				"dspFile": "common/audio/cras-config/dsp.ini",
				"moduleFile": "common/audio/alsa-module-config/alsa-ambassador.conf",
				"ucmFile": "common/audio/ucm-config/sof-sof_rt5682/HiFi.conf",
				"ucmMasterFile": "common/audio/ucm-config/sof-sof_rt5682/sof-sof_rt5682.conf"
			}
		],
		"designConfigId": {
			"value": "Ambassador:33554437"
		},
		"firmware": {
			"ecRoPayload": {
				"firmwareImageName": "Ambassador_EC",
				"type": "EC",
				"version": {
					"major": 13324,
					"minor": 283
				}
			},
			"mainRoPayload": {
				"firmwareImageName": "Ambassador",
				"type": "MAIN",
				"version": {
					"major": 13324,
					"minor": 283
				}
			}
		},
		"firmwareBuildConfig": {
			"buildTargets": {
				"bmpblk": "ambassador",
				"coreboot": "ambassador",
				"depthcharge": "puff",
				"ec": "ambassador",
				"libpayload": "ambassador"
			}
		},
		"idScanConfig": {
			"firmwareSku": 33554437,
			"smbiosNameMatch": "Ambassador"
		},
		"powerConfig": {
			"preferences": {
				"disable-dark-resume": "0",
				"external-display-only": "1",
				"suspend-to-idle": "1",
				"usb_min_ac_watts": "90"
			}
		},
		"uiConfig": {
			"requisition": "REQUISITION_MEETHW"
		}
	}
}
`

func TestConvert(t *testing.T) {
	t.Parallel()

	var cb payload.FlatConfig
	if err := jsonpb.UnmarshalString(exampleTextFlatConfig, &cb); err != nil {
		t.Fatalf("Error unmarshalling example text: %s", err)
	}

	t.Run("convert label with existing correct field path - single value", func(t *testing.T) {
		want := "label-design_id:Ambassador"
		got, err := Convert("label-design_id", "hw_design.id.value", "FlatConfigSource", "", &cb)
		if err != nil {
			t.Fatalf("Convert failed: %s", err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Convert returned unexpected diff (-want +got):\n%s", diff)
		}
	})

	t.Run("convert label with existing correct field path - no matching values", func(t *testing.T) {
		want := ""
		got, err := Convert("label-ec_type", "hw_design_config.hardware_features.embedded_controller.ec_type", "FlatConfigSource", "", &cb)
		if err != nil {
			t.Fatalf("Convert failed: %s", err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Convert returned unexpected diff (-want +got):\n%s", diff)
		}
	})

	t.Run("convert label with existing correct field path - filter based on component", func(t *testing.T) {
		want := "label-wifi_chip:wireless_cc0c5701"
		got, err := Convert("label-wifi_chip", "hwid_label", "HwidSource", "wireless", &cb)
		if err != nil {
			t.Fatalf("Convert failed: %s", err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Convert returned unexpected diff (-want +got):\n%s", diff)
		}
	})

	t.Run("convert label with existing correct field path - filter based on component; array of values", func(t *testing.T) {
		want := "label-storage:storage_2560b6d9,SanDisk_SD9SN8W1,storage_5d18aee1,storage_3104_5906"
		got, err := Convert("label-storage", "hwid_label", "HwidSource", "storage", &cb)
		if err != nil {
			t.Fatalf("Convert failed: %s", err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Convert returned unexpected diff (-want +got):\n%s", diff)
		}
	})

	t.Run("convert label with non-existent field path", func(t *testing.T) {
		want := ""
		got, err := Convert("label-test", "test.attr.id.value", "FlatConfigSource", "", &cb)
		if err == nil {
			t.Fatalf("Convert passed with no errors")
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Convert returned unexpected diff (-want +got):\n%s", diff)
		}
	})
}
