// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package experimental

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/maruel/subcommands"
	"google.golang.org/api/sheets/v4"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	"infra/libs/sheet"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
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

		c.Flags.StringVar(&c.dhcpFilepath, "dhcp-filepath", "", "the file path of the dhcp file which contains macaddress for all to-be-imported assets")
		return c
	},
}

type ImportOSNicsRun struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	dhcpFilepath string
}

func (c *ImportOSNicsRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

func (c *ImportOSNicsRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) (err error) {
	if err := c.validateArgs(); err != nil {
		return err
	}

	ctx := cli.GetContext(a, c, env)
	ns, err := c.envFlags.Namespace(nil, ufsUtil.OSNamespace)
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

	hostsToMacAddresses, err := importMacAddress(c.dhcpFilepath)
	if err != nil {
		return err
	}

	sheetClient, err := sheet.NewClient(ctx, hc)
	if err != nil {
		return err
	}
	// resp, err := sheetClient.Get(ctx, "1Lj2HiLT0dLBQXcLoRv3fArnlAkyYxZd6vVfQ-fBaEQI", []string{"ToR+Hydra Map(OS)"})
	// if err != nil {
	// 	return err
	// }

	resp, err := sheetClient.Get(ctx, "17rVvTDxq4uSlXEjmedCuXsGsRTgmpVSMw_umA7YspBg", []string{"ToR Table"})
	if err != nil {
		return err
	}
	rackInfos := parseSwitchInfo(resp)
	// shivasSwitchCmd := "shivas add switch -name %s -capacity 48 -rack %s\n"
	// for _, r := range rackInfos {
	// 	if r.ToR1 != "" {
	// 		fmt.Printf(shivasSwitchCmd, r.ToR1, r.rackName)
	// 	}
	// 	if r.ToR2 != "" {
	// 		fmt.Printf(shivasSwitchCmd, r.ToR2, r.rackName)
	// 	}
	// }

	// Read TOR <=> Host mapping
	resp, err = sheetClient.Get(ctx, "17rVvTDxq4uSlXEjmedCuXsGsRTgmpVSMw_umA7YspBg", []string{"STD (Dual ToR)"})
	if err != nil {
		return err
	}
	DualToRMapping, err := parseSTD(resp)
	if err != nil {
		return err
	}
	resp, err = sheetClient.Get(ctx, "17rVvTDxq4uSlXEjmedCuXsGsRTgmpVSMw_umA7YspBg", []string{"40D (Single ToR)"})
	if err != nil {
		return err
	}
	SingleToRMapping, err := parseSTD(resp)
	if err != nil {
		return err
	}

	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})
	nicInfos, err := parseNicInfo(ctx, rackInfos, hostsToMacAddresses, DualToRMapping, SingleToRMapping, ic)
	if err != nil {
		return err
	}
	return printShivasNicCmd(ctx, ic, nicInfos)
}

type torMapping struct {
	ToR1 map[int]string
	ToR2 map[int]string
}

func parseSTD(torMap *sheets.Spreadsheet) (*torMapping, error) {
	m := &torMapping{
		ToR1: make(map[int]string),
		ToR2: make(map[int]string),
	}
	for _, row := range torMap.Sheets[0].Data[0].RowData {
		if strings.TrimSpace(row.Values[0].FormattedValue) == "1" {
			port, err := strconv.Atoi(strings.TrimSpace(row.Values[1].FormattedValue))
			if err != nil {
				return nil, err
			}
			m.ToR1[port] = strings.TrimSpace(row.Values[2].FormattedValue)
		}
		if strings.TrimSpace(row.Values[0].FormattedValue) == "2" {
			port, err := strconv.Atoi(strings.TrimSpace(row.Values[1].FormattedValue))
			if err != nil {
				return nil, err
			}
			m.ToR2[port] = strings.TrimSpace(row.Values[2].FormattedValue)
		}
	}
	return m, nil
}

func (c *ImportOSNicsRun) validateArgs() error {
	if c.dhcpFilepath == "" {
		return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nThe dhcp file path has to be specified.")
	}
	return nil
}

type rackInfo struct {
	rackName string
	ToR1     string
	ToR2     string
	column   int
	rackType string
}

type hostInfo struct {
	hostName    string
	switchName  string
	macAddr     string
	port        int
	machineName string
}

func parseSwitchInfo(torMap *sheets.Spreadsheet) []*rackInfo {
	var rackInfos []*rackInfo
	for i, row := range torMap.Sheets[0].Data[0].RowData {
		if i == 0 {
			continue
		}
		rackInfos = append(rackInfos, &rackInfo{
			rackName: strings.TrimSpace(row.Values[1].FormattedValue),
			ToR1:     strings.TrimSpace(row.Values[7].FormattedValue),
			ToR2:     strings.TrimSpace(row.Values[6].FormattedValue),
			rackType: strings.TrimSpace(row.Values[5].FormattedValue),
		})
	}
	return rackInfos
}

func printShivasNicCmd(ctx context.Context, ic ufsAPI.FleetClient, nicInfo []*hostInfo) error {
	var nicNames []string
	for _, n := range nicInfo {
		nicNames = append(nicNames, fmt.Sprintf("%s:eth0", n.hostName))
	}
	nics := utils.ConcurrentGet(ctx, ic, nicNames, utils.GetSingleNic)
	nicExists := make(map[string]*ufspb.Nic, 0)
	for _, h := range nics {
		nic := h.(*ufspb.Nic)
		nicExists[ufsUtil.RemovePrefix(nic.Name)] = nic
	}
	shivasAddNicCmd := "shivas add nic -name %s -switch %s -mac %s -machine %s -switch-port %d\n"
	shivasUpdateNicCmd := "./shivas update nic -name %s -switch %s -mac %s -machine %s -switch-port %d\n"
	shivasDeleteNicCmd := "./shivas delete nic %s\n"
	var nicsToAdd []string
	var nicsToUpdate []string
	var nicsToDelete []string
	for _, n := range nicInfo {
		nicName := fmt.Sprintf("%s:eth0", n.hostName)
		nic := nicExists[nicName]
		if n.machineName == "" {
			if nic != nil {
				// the host doesn't exist anymore but its nic is not deleted correspondingly
				nicsToDelete = append(nicsToDelete, fmt.Sprintf(shivasDeleteNicCmd, nicName))
			}
			continue
		}
		if n.macAddr == "" {
			continue
			// return fmt.Errorf("%s is deployed but cannot find its macaddress", n.hostName)
		}
		if nic == nil {
			nicsToAdd = append(nicsToAdd, fmt.Sprintf(shivasAddNicCmd, nicName, n.switchName, n.macAddr, n.machineName, n.port))
		} else {
			if nic.GetSwitchInterface().GetSwitch() == n.switchName && strings.ToLower(nic.GetMacAddress()) == strings.ToLower(n.macAddr) && nic.GetMachine() == n.machineName && nic.GetSwitchInterface().GetPortName() == strconv.Itoa(n.port) {
				continue
			}
			nicsToUpdate = append(nicsToUpdate, fmt.Sprintf(shivasUpdateNicCmd, nicName, n.switchName, n.macAddr, n.machineName, n.port))
		}
	}
	for _, cmd := range nicsToDelete {
		fmt.Printf(cmd)
	}
	// for _, cmd := range nicsToAdd {
	// 	fmt.Printf(cmd)
	// }
	// for _, cmd := range nicsToUpdate {
	// 	fmt.Printf(cmd)
	// }
	return nil
}

func parseNicInfo(ctx context.Context, racks []*rackInfo, hostsToMacAddresses map[string]string, DualToRMapping, SingleToRMapping *torMapping, ic ufsAPI.FleetClient) ([]*hostInfo, error) {
	res := make([]*hostInfo, 0)
	hostnames := make([]string, 0)
	var torToUse map[int]string
	for _, rack := range racks {
		if rack.ToR1 != "" {
			if rack.rackType == "STD" {
				torToUse = DualToRMapping.ToR1
			} else if rack.rackType == "40D" {
				torToUse = SingleToRMapping.ToR1
			}
			r, hosts, err := getHostsForTor1(rack.rackName, rack.ToR1, torToUse)
			if err != nil {
				return nil, err
			}
			res = append(res, r...)
			hostnames = append(hostnames, hosts...)
		}
		if rack.ToR2 != "" {
			if rack.rackType == "STD" {
				torToUse = DualToRMapping.ToR2
			} else if rack.rackType == "40D" {
				torToUse = SingleToRMapping.ToR2
			}
			r, hosts, err := getHostsForTor1(rack.rackName, rack.ToR2, torToUse)
			if err != nil {
				return nil, err
			}
			res = append(res, r...)
			hostnames = append(hostnames, hosts...)
		}
	}
	hosts := utils.ConcurrentGet(ctx, ic, hostnames, utils.GetSingleMachineLSE)
	hostsToMachines := make(map[string]string, 0)
	for _, h := range hosts {
		dut := h.(*ufspb.MachineLSE)
		hostsToMachines[ufsUtil.RemovePrefix(dut.Name)] = dut.GetMachines()[0]
	}

	for _, r := range res {
		r.macAddr = hostsToMacAddresses[r.hostName]
		r.machineName = hostsToMachines[r.hostName]
	}
	return res, nil
}

// Port mapping for Tor1 and Tor2:
// https://docs.google.com/spreadsheets/d/17rVvTDxq4uSlXEjmedCuXsGsRTgmpVSMw_umA7YspBg/edit#gid=956279489
func getHostsForTor1(rackName, tor string, torMap map[int]string) ([]*hostInfo, []string, error) {
	prefix, err := getHostnamePrefix(rackName)
	if err != nil {
		return nil, nil, err
	}

	res := make([]*hostInfo, 0)
	hostnames := make([]string, 0)
	for k, v := range torMap {
		hostname := prefix + v
		hostnames = append(hostnames, hostname)
		res = append(res, &hostInfo{
			hostName:   hostname,
			switchName: tor,
			port:       k,
		})
	}
	return res, hostnames, nil
}

func getHostsForTor2(rackName, tor string) ([]*hostInfo, []string, error) {
	prefix, err := getHostnamePrefix(rackName)
	if err != nil {
		return nil, nil, err
	}
	res := make([]*hostInfo, 0)
	hostnames := make([]string, 0)
	for i := 1; i <= 14; i++ {
		hostname := prefix + "host" + strconv.Itoa(27-(i-1)*2)
		res = append(res, &hostInfo{
			hostName:   hostname,
			switchName: tor,
			port:       i,
		})
		hostnames = append(hostnames, hostname)
	}
	for i := 35; i <= 48; i++ {
		hostname := prefix + "host" + strconv.Itoa(28-(i-35)*2)
		res = append(res, &hostInfo{
			hostName:   hostname,
			switchName: tor,
			port:       i,
		})
		hostnames = append(hostnames, hostname)
	}
	return res, hostnames, nil
}

func getHostnamePrefix(rackName string) (string, error) {
	// rackName is in format "03-12"
	// Split the string into two parts, the first part is the row number and the second part is the rack number.
	parts := strings.Split(rackName, "-")
	// Convert the row number to a string.
	rowInt, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", err
	}
	rackInt, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", err
	}
	row := strconv.Itoa(rowInt)
	rack := strconv.Itoa(rackInt)
	// Compose the new string.
	return "chromeos8-row" + row + "-rack" + rack + "-", nil
}

func importMacAddress(dhcpFilepath string) (map[string]string, error) {
	res := make(map[string]string)
	// Open a local file, this local file should be the same as https://source.corp.google.com/chrome-golo/services/dhcpd/sfo36-cr/dhcp-vlan400-production
	f, err := os.Open(dhcpFilepath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err != nil {
		return res, err
	}

	// Create a regular expression to match the lines that we want to print.
	re := regexp.MustCompile(`host (.+) { hardware ethernet (.+); fixed-address (.+); ddns-hostname (.+); option host-name (.+);\s*}\s*|\}`)

	// Read each line of the file.
	for scanner := bufio.NewScanner(f); scanner.Scan(); {
		// Match the line against the regular expression.
		match := re.FindStringSubmatch(scanner.Text())

		// If the line matches the regular expression, print the hostname and mac address.
		if match != nil {
			res[match[1]] = match[2]
		}
	}
	return res, nil
}

func ifSwitch(tor string) bool {
	return strings.Contains(tor, ".sfo36")
}
