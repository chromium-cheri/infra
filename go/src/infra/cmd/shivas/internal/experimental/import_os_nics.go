// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package experimental

import (
	"fmt"
	"sort"
	"strings"

	"github.com/maruel/subcommands"
	"google.golang.org/api/sheets/v4"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"

	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	"infra/libs/sheet"
)

// ImportOSNicsCmd contains audit-duts command specification
var ImportOSNicsCmd = &subcommands.Command{
	UsageLine: "import-os-nics",
	ShortDesc: "import OS nic info",
	LongDesc: `import OS nic info based on https://docs.google.com/spreadsheets/d/1Lj2HiLT0dLBQXcLoRv3fArnlAkyYxZd6vVfQ-fBaEQI/edit?pli=1&resourcekey=0-ZLPb7FgibPlqG_QH9SrMRA#gid=1219489772.
	./shivas import-os-nics ...`,
	CommandRun: func() subcommands.CommandRun {
		c := &ImportOSNicsRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)
		return c
	},
}

type ImportOSNicsRun struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags
}

func (c *ImportOSNicsRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

func (c *ImportOSNicsRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) (err error) {
	ctx := cli.GetContext(a, c, env)
	ns, err := c.envFlags.Namespace(nil, "")
	if err != nil {
		return err
	}
	ctx = utils.SetupContext(ctx, ns)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		fmt.Printf("Using UFS service %s\n", e.UnifiedFleetService)
	}
	// ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
	// 	C:       hc,
	// 	Host:    e.UnifiedFleetService,
	// 	Options: site.DefaultPRPCOptions,
	// })

	sheetClient, err := sheet.NewClient(ctx, hc)
	if err != nil {
		return err
	}
	resp, err := sheetClient.Get(ctx, "1Lj2HiLT0dLBQXcLoRv3fArnlAkyYxZd6vVfQ-fBaEQI", []string{"ToR+Hydra Map(OS)"})
	// resp, err := sheetClient.Get(ctx, "1RktUvLfr1_VmbZbaeivMLeIeH7yoCmgcQ3Nf7VAz0_E", []string{"ToR+Hydra Map(OS)"})
	if err != nil {
		return err
	}
	rackInfos := parseSwitchInfo(resp)
	fmt.Println(rackInfos)

	return nil
}

type rackInfo struct {
	rackName string
	ToR1     string
	ToR2     string
	column   int
}

func parseSwitchInfo(torMap *sheets.Spreadsheet) []*rackInfo {
	res := []*rackInfo{}
	perRowRackMap := make(map[int]*rackInfo)
	perRowMaxRackNum := 25
	for _, row := range torMap.Sheets[0].Data[0].RowData {
		firstColumn := strings.TrimSpace(row.Values[0].FormattedValue)
		// Skip empty line
		if firstColumn == "" {
			continue
		}

		if firstColumn == "footprint" {
			curIndex := 1
			for curIndex <= perRowMaxRackNum {
				rackName := strings.TrimSpace(row.Values[curIndex+3].FormattedValue)
				if rackName != "" {
					perRowRackMap[curIndex] = &rackInfo{rackName: rackName, column: curIndex}
				}
				curIndex++
			}
		}
		if firstColumn == "ToR2" {
			curIndex := 1
			for curIndex <= perRowMaxRackNum {
				tor2 := strings.TrimSpace(row.Values[curIndex+3].FormattedValue)
				if tor2 != "" && ifSwitch(tor2) {
					perRowRackMap[curIndex].ToR2 = tor2
				}
				curIndex++
			}
		}
		if firstColumn == "ToR1" {
			curIndex := 1
			for curIndex <= perRowMaxRackNum {
				tor1 := strings.TrimSpace(row.Values[curIndex+3].FormattedValue)
				if tor1 != "" && ifSwitch(tor1) {
					perRowRackMap[curIndex].ToR1 = tor1
				}
				curIndex++
			}

			tempRacks := make([]*rackInfo, 0)
			for _, v := range perRowRackMap {
				tempRacks = append(tempRacks, v)
			}
			sort.SliceStable(tempRacks, func(i, j int) bool {
				return tempRacks[i].column < tempRacks[j].column
			})
			for _, v := range tempRacks {
				res = append(res, v)
			}
			// reset the per-row map
			perRowRackMap = make(map[int]*rackInfo)
		}
	}
	count := 0
	for _, r := range res {
		fmt.Println(r)
		if r.ToR1 != "" || r.ToR2 != "" {
			count++
		}
	}
	fmt.Println(count)
	return nil
}

func ifSwitch(tor string) bool {
	return strings.Contains(tor, "xq") || strings.Contains(tor, "sfo36")
}
