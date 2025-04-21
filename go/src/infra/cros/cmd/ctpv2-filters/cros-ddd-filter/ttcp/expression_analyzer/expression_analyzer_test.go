// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"log"
	"testing"

	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/datasets/swarmingdata"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/inventory/croslab"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/testingtools"
)

func generateSwarmingDrFromHwid(hwids []string) swarmingdata.SwarmDataResources {
	resc := swarmingdata.SwarmDataResources{SwarmDb: []swarmingdata.SwarmingBot{}}
	for _, hwid := range hwids {
		bot := swarmingdata.SwarmingBot{
			DutId:  hwid,
			Values: []swarmingdata.LabelObj{{Label: "hwid", Val: hwid}},
		}
		resc.SwarmDb = append(resc.SwarmDb, bot)
	}
	return resc
}
func getMockedInventory(_ string, _ string, logger *log.Logger) (swarmingdata.SwarmDataResources, error) {
	hwids := []string{
		"AKALI C5B-A4B-E3K-62Q-A8E",
		"AKALI360 C4B-A3A-C3K-P24-I9W",
		"AKEMI-AOKF D6B-D4C-E5E-T7X-M2A-Q7E",
		"ALEENA C5B-A2C-C4P-62E-A73",
		"AMPTON C3B-A2B-D2K-U9I-A4Q",
		"ANAHERA-TYOO C5B-B7B-E4D-473-G2F-K4Q-A3R",
		"APEL C4B-B2C-D3Q-A2E-K9T",
		"ARCADA-YHYU 0-4-77-1F2 C6B-B4D-J4E-O3N-G2D-A5Q",
		"ASTRONAUT D4B-A3D-B4P-J6P-A6A-A47",
		"ASUKA D25-A3C-J2N-W6W-G3K-A7P",
		"ATLAS G8B-A5K-B4L-72H-446",
		"BABYMEGA D7B-B2C-B4S-J8A-A2A",
		"BABYTIGER C6B-A3F-A4Q-534-A46",
		"BANSHEE-UZTQ C5B-A3B-H4H-H8A-A87",
		"BARD C2B-A5D-D3P-M2Q-A7T",
		"BARLA C3B-A4D-B3K-A4F-S34",
		"BEADRIX-HEXN B2B-A2D-C3B-D3A-A76",
		"BEETLEY-GNBB C4C-J3C-D4D-G4N-Q65",
		"BERKNIP-CQFV C6C-D2C-E4E-52A-I7A-A5F",
		"BLACKTIP E4B-B2B-E2P-Z4Y-S3E-A57",
		"BLACKTIP360 E4B-B2B-B2F-B85-S9I-A3R",
		"BLACKTIPLTE B3B-B2B-E2F-Y2Y-S2I-A7D",
		"BLIPPER-SBBR B5B-E2A-D3D-G2U-M4E-A8Z",
		"BLOOG C4B-A2E-A4K-Q8F-Y9D",
		"BLOOGLET C2B-A3F-D2K-T3Q-U4A-A2X",
		"BLOOGUARD E5B-A5G-B3P-A5R-584-L8Q",
		"BLORB C3B-A4B-G9I-Q65-I6A-A9F",
		"BLUE C4B-A4D-C2P-62V-Y2B-A2C",
		"BLUEBIRD C4B-A2D-C3K-H6A-A8O",
		"BOB E2Q-A6A-A7I-E9Q-A9L",
		"BOBBA C4B-A3F-F4Q-E5I-A7K-I96",
		"BOBBA360 C4B-A2G-G4T-C2U-C9I",
		"BOOKEM-LPEW B2H-G2F-C4C-N3U-A3A-A3M",
		"BOTEN-YGHA E5B-F4C-H4I-69W-42A-I4E-A9Y",
		"BRUCE C4B-A2A-C3K-62I-A6R",
		"BRYA-ZZCR B6B-G9F-F4F-L26-N4Y-A5S",
		"BRYATI50-ZZCR A5B-A4F-E3E-T8Q-K4A-A3S",
		"BUGZZY-HQLQ C5D-A2A-D4D-C6A-A5B",
		"BURNET-QLDV C4B-C2C-C4C-I9N-C8D",
		"CAREENA C5C-A4I-E4Q-Y3Y-O6Q-A2B-Q6T",
		"CAROLINE C25-A7B-E4F-29Q-A5S",
		"CASTA C6B-A2B-B4P-U85",
		"CAVE D25-A3A-A4E-476",
		"CERISE-TJKH B2D-A2B-C3C-S6A-A2O",
		"CHELL C2V-B3R-K6A-A87",
		"CHRONICLER-FYSO B5B-A3F-D4E-U2N-Y53",
		"COACHZ-GVLR C5M-D2C-J4J-75A-A2L",
		"COLLIS-WMMD C5B-H3C-D4D-J9E-A2F",
	}
	resc := generateSwarmingDrFromHwid(hwids)
	return resc, nil
}

func TestExpressionAnalyzerE2E(t *testing.T) {
	ttcpExpression := "{\"name\" : \"HWID:cpu_field:distinct_values\"}"

	croslab.GetInventory = getMockedInventory

	args := []string{
		"--variants", ttcpExpression,
		"--classesandcategoriespath", testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip"),
		"--buildmetadatapath", testingtools.GetResourceInWorkspaceDir(t, "/build_metadata/generated/build_metadata.jsonproto"),
		"--dlmmetadatapath", testingtools.GetResourceInWorkspaceDir(t, "/dlm_devices_metadata/generated/dlm_devices.json"),
		"--outpath", "computedVariants.json",
		"--index", testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/external/hwid_db/projects.yaml"),
		"--inventoryswarming",
	}

	args = append(args, "--dbpaths")
	args = append(args,
		testingtools.GetResourceGlobInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/external/hwid_db/v3/*.internal")...)
	mainInt(args)
}
