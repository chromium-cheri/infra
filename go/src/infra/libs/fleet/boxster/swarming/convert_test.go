// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.chromium.org/chromiumos/config/go/payload"
)

const exampleTextConfigBundle = `
{
	"brandConfigs": [
		{
			"brandId": {
				"value": "ZZCR"
			}
		},
		{
			"brandId": {
				"value": "ANWJ"
			},
			"scanConfig": {
				"whitelabelTag": "asus"
			}
		},
		{
			"brandId": {
				"value": "NCZK"
			},
			"scanConfig": {
				"whitelabelTag": "ctl"
			}
		}
	],
	"components": [
		{
			"audioCodec": {
				"name": "i2c-10EC5682:00"
			},
			"id": {
				"value": "i2c_10EC5682_00"
			},
			"name": "i2c-10EC5682:00"
		},
		{
			"audioCodec": {
				"name": "ehdaudio0D2"
			},
			"id": {
				"value": "ehdaudio0D2"
			},
			"name": "ehdaudio0D2"
		},
		{
			"audioCodec": {
				"name": "dmic-codec"
			},
			"id": {
				"value": "dmic_codec"
			},
			"name": "dmic-codec"
		},
		{
			"audioCodec": {
				"name": "0000:00:1f.3"
			},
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
			"id": {
				"value": "bluetooth_720a1fee"
			},
			"name": "bluetooth_720a1fee"
		},
		{
			"id": {
				"value": "IntelR_CoreTM_i7_10510U_CPU_1_80GHz"
			},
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
			"id": {
				"value": "HMA851S6JJR6N-VK"
			},
			"memory": {
				"partNumber": "HMA851S6JJR6N-VK",
				"profile": {
					"sizeMegabytes": 4096,
					"type": "DDR4"
				}
			}
		},
		{
			"id": {
				"value": "HMA851S6DJR6N-XN"
			},
			"memory": {
				"partNumber": "HMA851S6DJR6N-XN",
				"profile": {
					"sizeMegabytes": 4096,
					"type": "DDR4"
				}
			}
		},
		{
			"id": {
				"value": "M471A5244CB0-CWE"
			},
			"memory": {
				"partNumber": "M471A5244CB0-CWE",
				"profile": {
					"sizeMegabytes": 4096,
					"type": "DDR4"
				}
			}
		},
		{
			"ecFlashChip": {
				"partNumber": "NPCX796F"
			},
			"id": {
				"value": "NPCX796F"
			},
			"manufacturerId": {
				"value": "Nuvoton"
			}
		},
		{
			"ec": {
				"partNumber": "NPCX796F"
			},
			"id": {
				"value": "NPCX796F"
			},
			"manufacturerId": {
				"value": "Nuvoton"
			},
			"name": "NPCX796F"
		},
		{
			"id": {
				"value": "W25Q128.V..M"
			},
			"manufacturerId": {
				"value": "Winbond"
			},
			"systemFlashChip": {
				"partNumber": "W25Q128.V..M"
			}
		},
		{
			"id": {
				"value": "storage_2560b6d9"
			},
			"name": "storage_2560b6d9",
			"storage": {
				"sectors": "250069680"
			}
		},
		{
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
			"id": {
				"value": "storage_5d18aee1"
			},
			"name": "storage_5d18aee1",
			"storage": {
				"sectors": "250069680"
			}
		},
		{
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
			"id": {
				"value": "2_0_0_0"
			},
			"name": "2_0_0_0",
			"tpm": {
				"manufacturerInfo": "43524f53",
				"version": "2.0.0.0"
			}
		},
		{
			"id": {
				"value": "usb_hosts_250bedda"
			},
			"name": "usb_hosts_250bedda",
			"usbHost": {
				"bcdDevice": "0x00",
				"productId": "0x02ed",
				"vendorId": "0x8086"
			}
		},
		{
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
	"designList": [
		{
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
							"mask": 31,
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
								"fwConfig": {
									"mask": 16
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
							"id": "USB_C1_5A",
							"type": "MOTHERBOARD_USB"
						}
					},
					"id": {
						"value": "Ambassador:33554437"
					},
					"publicReplication": {
						"publicFields": "id"
					}
				}
			],
			"id": {
				"value": "Ambassador"
			},
			"name": "Ambassador",
			"programId": {
				"value": "Ambassador"
			},
			"publicReplication": {
				"publicFields": "id,name,programId"
			}
		}
	],
	"deviceBrandList": [
		{
			"brandCode": "ZZCR",
			"brandName": "TBD",
			"designId": {
				"value": "Ambassador"
			},
			"id": {
				"value": "ZZCR"
			}
		},
		{
			"brandCode": "ANWJ",
			"brandName": "TBD",
			"designId": {
				"value": "Ambassador"
			},
			"id": {
				"value": "ANWJ"
			}
		},
		{
			"brandCode": "NCZK",
			"brandName": "TBD",
			"designId": {
				"value": "Ambassador"
			},
			"id": {
				"value": "NCZK"
			}
		}
	],
	"partnerList": [
		{
			"id": {
				"value": "Nuvoton"
			},
			"name": "Nuvoton"
		},
		{
			"id": {
				"value": "Winbond"
			},
			"name": "Winbond"
		}
	],
	"programList": [
		{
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
					"keyId": "AMBASSADORA"
				},
				{
					"brandId": {
						"value": "NCZK"
					},
					"keyId": "AMBASSADORB"
				},
				{
					"designId": {
						"value": "Ambassador"
					},
					"keyId": "DEFAULT"
				},
				{
					"designId": {
						"value": "Genesis"
					},
					"keyId": "DEFAULT"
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
			"name": "Ambassador",
			"publicReplication": {
				"publicFields": "name,id"
			}
		}
	],
	"softwareConfigs": [
		{
			"audioConfigs": [
				{
					"boardFile": "common/audio/cras-config/board.ini",
					"cardConfigFile": "common/audio/cras-config/card_settings",
					"cardName": "sof-sof_rt5682",
					"dspFile": "common/audio/cras-config/dsp.ini",
					"moduleFile": "common/audio/alsa-module-config/alsa-ambassador.conf",
					"publicReplication": {
						"publicFields": "cardName"
					},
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
			"publicReplication": {
				"publicFields": "designConfigId"
			},
			"uiConfig": {
				"requisition": "REQUISITION_MEETHW"
			}
		}
	]
}
`

func TestConvert(t *testing.T) {
	t.Parallel()

	var cb payload.ConfigBundle
	if err := json.Unmarshal([]byte(exampleTextConfigBundle), &cb); err != nil {
		t.Fatalf("Error unmarshalling example text: %s", err)
	}

	t.Run("convert label with existing correct field path - single value", func(t *testing.T) {
		want := "label-design_id:Genesis"
		got, err := Convert("label-design_id", "design_list.id.value", &cb)
		if err != nil {
			t.Fatalf("Convert failed: %s", err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Convert returned unexpected diff (-want +got):\n%s", diff)
		}
	})

	// t.Run("convert label with existing correct field path - single value containing oneof", func(t *testing.T) {
	// 	want := "label-cpu:Intel(R) Core(TM) xxxxxx"
	// 	got, err := Convert("label-cpu", "components.type.model", &cb)
	// 	if err != nil {
	// 		t.Fatalf("Convert failed: %s", err)
	// 	}
	// 	if diff := cmp.Diff(want, got); diff != "" {
	// 		t.Errorf("Convert returned unexpected diff (-want +got):\n%s", diff)
	// 	}
	// })

	t.Run("convert label with existing correct field path - array of values", func(t *testing.T) {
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
