// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"
	gce "go.chromium.org/luci/gce/api/config/v1"

	commonFlags "infra/cmd/mallet/internal/cmd/cmdlib"
	modelspb "infra/cmd/mallet/internal/models"
	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
)

var GcepConfig = &subcommands.Command{
	UsageLine: "gcep",
	CommandRun: func() subcommands.CommandRun {
		c := &gcepConfigRun{
			focusProjects: []string{},
		}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.CommonFlags.Register(&c.Flags)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.targetFileGcep, "config_gcep", "/usr/local/google/home/otabek/cr/data/config/configs/gce-provider/", "Path to target file.")
		c.Flags.StringVar(&c.targetFileGcepDev, "config_gcep_dev", "/usr/local/google/home/otabek/cr/data/config/dev-configs/gce-provider-dev/", "Path to dev target file.")
		c.Flags.StringVar(&c.targetFileBotOS, "config_bots_os", "/usr/local/google/home/otabek/cr/data/config/configs/chromeos-swarming/", "Path to target file.")
		c.Flags.StringVar(&c.targetFileBotSwarm, "config_bots_swarm", "/usr/local/google/home/otabek/cr/data/config/configs/chromium-swarm/", "Path to target file.")
		c.Flags.StringVar(&c.targetFileBotSwarmDev, "config_bots_swarm_dev", "/usr/local/google/home/otabek/cr/data/config/configs/chromium-swarm-dev/", "Path to target file.")
		c.Flags.StringVar(&c.targetFileBotChrome, "config_bots_chrome", "/usr/local/google/home/otabek/cr/data/config/configs/chrome-swarming/", "Path to target file.")
		c.Flags.StringVar(&c.targetFileBotOmnibot, "config_bots_omnibot", "/usr/local/google/home/otabek/cr/data/config/configs/omnibot-swarming-server/", "Path to target file.")
		c.Flags.StringVar(&c.taskName, "task", "", "Path to target file. Example: prefix1, region1")
		c.Flags.StringVar(&c.source, "source", "", "Prod configs only. Options: prod|dev")

		c.Flags.Var(&c.focusProjects, "project", "Project which included to filter.")
		c.Flags.StringVar(&c.valString, "val", "", "Custom data")
		return c
	},
}

type gcepConfigRun struct {
	subcommands.CommandRunBase
	commonFlags.CommonFlags
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	targetFileGcep    string
	targetFileGcepDev string

	targetFileBotOS       string
	targetFileBotSwarm    string
	targetFileBotSwarmDev string
	targetFileBotChrome   string
	targetFileBotOmnibot  string
	taskName              string
	source                string

	focusProjects arrayString
	valString     string
}

// Run initiates execution of local recovery.
func (c *gcepConfigRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

const (
	machineTypePrefixLength = len("zones/{{.Zone}}/machineTypes/")
	counts                  = "COUNT"
	cpu                     = "CPU"
	ram                     = "RAM(GB)"
	disks                   = "DISKS"
)

// innerRun executes internal logic of control.
func (c *gcepConfigRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if c.targetFileGcep == "" {
		return errors.Reason("target file is not provided").Err()
	}
	configs, err := c.loadGcepConfigs()
	if err != nil {
		return errors.Annotate(err, "inner run").Err()
	}
	if len(configs.GetVms()) == 0 {
		return errors.Reason("inner run: no vms found").Err()
	}
	if len(c.focusProjects) > 0 {
		var vms []*gce.Config
		projectMap := make(map[string]bool)
		for _, p := range c.focusProjects {
			projectMap[p] = true
		}
		for _, vm := range configs.GetVms() {
			if !projectMap[vm.GetAttributes().GetProject()] {
				continue
			}
			vms = append(vms, vm)
		}
		configs.Vms = vms
	}
	bots, pools, err := c.loadBotConfigs()
	if err != nil {
		return errors.Annotate(err, "inner run").Err()
	}
	m := newCounter()

	switch c.taskName {
	case "":
		fmt.Fprintln(a.GetOut(), "Please specify one taskname from following:")
		fmt.Fprintln(a.GetOut(), "\t- custom: experimental task")
		fmt.Fprintln(a.GetOut(), "\t- csv")
		fmt.Fprintln(a.GetOut(), "\t- account_count")
		fmt.Fprintln(a.GetOut(), "\t- autoscale: list of prefixes with possible scale")
		fmt.Fprintln(a.GetOut(), "\t- autoscale-time-based: list of projects with used time-based scaling")
		fmt.Fprintln(a.GetOut(), "\t- autoscale-prefixes: list of prefixes with used time-based scaling")
		fmt.Fprintln(a.GetOut(), "\t- autoscale-mixed")
		fmt.Fprintln(a.GetOut(), "\t- prefix1: list of prefixes without region")
		fmt.Fprintln(a.GetOut(), "\t- prefix2-with-project: list of prefixes with projects")
		fmt.Fprintln(a.GetOut(), "\t- project: list of projects")
		fmt.Fprintln(a.GetOut(), "\t- project-swarming: list of projects per swarming")
		fmt.Fprintln(a.GetOut(), "\t- project-region")
		fmt.Fprintln(a.GetOut(), "\t- project-region-cpu")
		fmt.Fprintln(a.GetOut(), "\t- project-zone")
		fmt.Fprintln(a.GetOut(), "\t- project-zone-cpu")
		fmt.Fprintln(a.GetOut(), "\t- project-zone-disk")
		fmt.Fprintln(a.GetOut(), "\t- project-zone+cpu_type")
		fmt.Fprintln(a.GetOut(), "\t- project-zone+machine_type")
		fmt.Fprintln(a.GetOut(), "\t- project-machine_type")
		fmt.Fprintln(a.GetOut(), "\t- project-cpu_type")
		fmt.Fprintln(a.GetOut(), "\t- project-email: list of projects with service account")
		fmt.Fprintln(a.GetOut(), "\t- project-scopes")
		fmt.Fprintln(a.GetOut(), "\t- secure_boot")
		fmt.Fprintln(a.GetOut(), "\t- resource_group: list of resource groups")
		fmt.Fprintln(a.GetOut(), "\t- resource_group_with_project")
		fmt.Fprintln(a.GetOut(), "\t- resource_group_swarming")
		fmt.Fprintln(a.GetOut(), "\t- region1: list of regions")
		fmt.Fprintln(a.GetOut(), "\t- region1-components: list components per region")
		fmt.Fprintln(a.GetOut(), "\t- region-per-project")
		fmt.Fprintln(a.GetOut(), "\t- zone1: list of zones")
		fmt.Fprintln(a.GetOut(), "\t- zone2-with-machine-type: list zone with used machines and count of them")
		fmt.Fprintln(a.GetOut(), "\t- zone3-with-machine-components: list zone and use of components")
		fmt.Fprintln(a.GetOut(), "\t- zone4-uniq: in prefix")
		fmt.Fprintln(a.GetOut(), "\t- machine1: list of uniq type of machines")
		fmt.Fprintln(a.GetOut(), "\t- machine2-components: list components used overral per machine-type")
		fmt.Fprintln(a.GetOut(), "\t- machine3-cpu-type-components: list components used per cpu types")
		fmt.Fprintln(a.GetOut(), "\t- machine4-disks-count: list machine with count of disks used")
		fmt.Fprintln(a.GetOut(), "\t- disks1: list type of disks")
		fmt.Fprintln(a.GetOut(), "\t- disks-single")
		fmt.Fprintln(a.GetOut(), "\t- disks1-skip1: list type of disks, skip first disk")
		fmt.Fprintln(a.GetOut(), "\t- disks1-no_first: list type of disks")
		fmt.Fprintln(a.GetOut(), "\t- disks2-count: disk count usage")
		fmt.Fprintln(a.GetOut(), "\t- disks3-extra: disk count usage")
		fmt.Fprintln(a.GetOut(), "\t- disks-many-prefix:")
		fmt.Fprintln(a.GetOut(), "\t- min_cpu_platform: usage")
		fmt.Fprintln(a.GetOut(), "\t- min_cpu_platform-prefixes: usage")
		fmt.Fprintln(a.GetOut(), "\t- network_interface: info")
		fmt.Fprintln(a.GetOut(), "\t- images: image info")
		fmt.Fprintln(a.GetOut(), "\t- swarming-pools: swarming pool per projects")
		fmt.Fprintln(a.GetOut(), "\t- swarming-pools-prefixes: pools to prefixes")
		fmt.Fprintln(a.GetOut(), "\t- swarming-pools-dup: pools between projects")
		fmt.Fprintln(a.GetOut(), "\t- rbe_split: possible split by swarming and pools")
		fmt.Fprintln(a.GetOut(), "\t- rbe_split-per-project: possible split by projects and pools")
		fmt.Fprintln(a.GetOut(), "\t- rbe_split-per-network: possible split by projects+network+swarming")
		fmt.Fprintln(a.GetOut(), "\t- rbe_split-per-resource_group: possible split by projects+network+resource_group")
		fmt.Fprintln(a.GetOut(), "\t- gcep-pools: count of the pools manage for converter")
		fmt.Fprintln(a.GetOut(), "\t- lifetime: values of lifetime")
		fmt.Fprintln(a.GetOut(), "\t- labels: values")

	case "custom":
		for _, vm := range configs.GetVms() {
			if !strings.Contains(vm.Attributes.GetMachineType(), "/e2-") {
				continue
			}
			if len(vm.Attributes.GetNetworkInterface()) > 1 {
				continue
			}
			if len(vm.Attributes.GetNetworkInterface()) > 0 && vm.Attributes.GetNetworkInterface()[0].GetNetwork() != "" {
				continue
			}
			m.add(vm.GetPrefix())
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "csv":
		pm := prefixToPoolsMap(bots)
		rm := prefixToRealm(bots, pools)
		var records []*record
		for _, vm := range configs.GetVms() {
			prefix := vm.GetPrefix()
			records = append(records, &record{
				vm:    vm,
				pools: pm[prefix],
				realm: rm[prefix],
			})
		}
		return cvs(records)

	case "metadata_keys":
		for _, vm := range configs.GetVms() {
			for _, md := range vm.Attributes.GetMetadata() {
				str := md.GetFromFile()
				if str == "" {
					str = md.GetFromText()
				}
				parts := strings.Split(str, ":")
				p := fmt.Sprintf("%s|%s", vm.GetAttributes().Project, parts[0])
				m.addCount(p, float32(getMax(vm)))
			}
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "metadata_key":
		if c.valString == "" {
			panic("-val not specifed")
		}
		vals := make(map[string]bool)
		var file, text bool
		for _, vm := range configs.GetVms() {
			for _, md := range vm.Attributes.GetMetadata() {
				str := md.GetFromFile()
				fromFile := true
				if str == "" {
					str = md.GetFromText()
					fromFile = false
				}
				parts := strings.Split(str, ":")
				if c.valString == parts[0] {
					k := vm.Attributes.Project + "|" + str[len(parts[0])+1:]
					vals[k] = true
					text = text || !fromFile
					file = file || fromFile
				}
			}
		}
		if file {
			fmt.Println("Metadate from file")
		}
		if text {
			fmt.Println("Metadate from text")
		}
		for k, _ := range vals {
			fmt.Println("=================================================")
			fmt.Println(k)
		}
		fmt.Println("=================================================")

	case "metadata_key_cloud_set":
		cloudKeys := []string{
			// "disable-legacy-endpoints",
			"enable-guest-attributes",
			"enable-oslogin",
			"startup-script",
			"user-data",
		}
		keyMap := make(map[string]bool, len(cloudKeys))
		for _, k := range cloudKeys {
			keyMap[k] = true
		}
		for _, vm := range configs.GetVms() {
			data := make(map[string]string)
			for _, md := range vm.Attributes.GetMetadata() {
				str := md.GetFromFile()
				if str == "" {
					str = md.GetFromText()
				}
				key := strings.Split(str, ":")[0]
				if keyMap[key] {
					data[key] = str[len(key)+1:]
				}
			}
			var p string
			if c.valString == "project" {
				p = vm.Attributes.Project + "]"
			}
			p += cleanImage(vm) + "]"
			if len(data) > 0 {
				for _, k := range cloudKeys {
					if v, ok := data[k]; ok {
						if len(v) > 50 {
							p += k
						} else {
							p += k + "=" + v
						}
						p += "|"
					}
				}
			}
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("]"))

	case "secure_boot":
		var total int32
		for _, vm := range configs.GetVms() {
			if vm.Attributes.GetEnableSecureBoot() {
				p := fmt.Sprintf("%50s|\t%s", vm.GetAttributes().GetProject(), vm.GetPrefix())
				total += getMax(vm)
				m.addCount(p, float32(getMax(vm)))
			}
		}
		m.addCount("--all--     |Total", float32(total))
		c.print(a, m.toSliceWithSeparator("|"))

	case "account_count":
		for _, vm := range configs.GetVms() {
			var emails []string
			for _, a := range vm.Attributes.GetServiceAccount() {
				if a.Email != "" {
					emails = append(emails, a.Email)
				}
			}
			p := fmt.Sprintf("%50s|\t%d", vm.GetAttributes().GetProject(), len(emails))
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "account_per_project":
		for _, vm := range configs.GetVms() {
			var emails []string
			for _, a := range vm.Attributes.GetServiceAccount() {
				if a.Email != "" {
					emails = append(emails, a.Email)
				}
			}
			p := fmt.Sprintf("%50s|\t%70s|\t%50s", vm.GetAttributes().GetProject(), strings.Join(emails, "|"), vm.GetSwarming())
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "phase1":
		for _, vm := range configs.GetVms() {
			supportedMachine := strings.Contains(vm.Attributes.GetMachineType(), "/e2-") || strings.Contains(vm.Attributes.GetMachineType(), "/n1-") || strings.Contains(vm.Attributes.GetMachineType(), "/n2-")
			if !supportedMachine {
				continue
			}
			if len(vm.Attributes.GetNetworkInterface()) > 1 {
				continue
			}
			n := vm.Attributes.GetNetworkInterface()[0].GetNetwork()
			if !(n == "" || n == "global/networks/default") {
				continue
			}
			if zoneToRegion(vm.GetAttributes().GetZone()) != "us-central1" {
				continue
			}
			p := fmt.Sprintf("%s|%s|%s|%d|%s", vm.Attributes.GetProject(), zoneToRegion(vm.GetAttributes().GetZone()), vm.GetPrefix(), getMax(vm), vm.GetLifetime())
			m.add(p)
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "phases":
		pm := prefixToPoolsMap(bots)
		for _, vm := range configs.GetVms() {
			machine := vm.GetAttributes().GetMachineType()[machineTypePrefixLength:]
			region := zoneToRegion(vm.GetAttributes().GetZone())
			project := vm.Attributes.GetProject()
			prefix := vm.GetPrefix()
			lifetime := vm.GetLifetime()
			local_disk := "-no-local-"
			disks := vm.Attributes.GetDisk()
			for i := 1; i < len(disks); i++ {
				dt := disks[i].Type
				if dt == "" {
					continue
				}
				local_disk = dt[len("zones/{{.Zone}}/diskTypes/"):]
			}
			network := "-default"
			for _, ne := range vm.Attributes.GetNetworkInterface() {
				p := ne.GetNetwork()
				if p == "" {
					continue
				}
				network = p[strings.LastIndex(p, "/"):]
			}
			swPool := pm[prefix]
			p := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s", project, region, machine, lifetime, local_disk, network, swPool, prefix)
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "autoscale":
		for _, vm := range configs.GetVms() {
			if vm.Amount.GetMin() == vm.Amount.GetMax() {
				continue
			}
			p := vm.Attributes.GetProject()
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSlice())

	case "autoscale-prefixes":
		for _, vm := range configs.GetVms() {
			if vm.Amount.GetMin() == vm.Amount.GetMax() {
				continue
			}
			p := fmt.Sprintf("%s|%s", vm.Attributes.GetProject(), cleanPrefix(vm))
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "autoscale-mixed":
		for _, vm := range configs.GetVms() {
			var yes bool
			for _, c := range vm.Amount.GetChange() {
				if c.GetMax() != c.GetMin() {
					yes = true
					break
				}
			}
			if !yes {
				continue
			}
			p := fmt.Sprintf("%s|%s", vm.Attributes.GetProject(), cleanPrefix(vm))
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "autoscale-time-based":
		for _, vm := range configs.GetVms() {
			if len(vm.Amount.GetChange()) == 0 {
				continue
			}
			p := fmt.Sprintf("%s|%s", vm.Attributes.GetProject(), cleanPrefix(vm))
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "prefix1":
		for _, vm := range configs.GetVms() {
			p := cleanPrefix(vm)
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSlice())

	case "prefix2-with-project":
		for _, vm := range configs.GetVms() {
			prefix := cleanPrefix(vm)
			project := vm.GetAttributes().GetProject()
			swarming := vm.GetSwarming()
			image := getImage(vm)
			p := fmt.Sprintf("%s|%s|%s|%s", project, prefix, swarming, image)
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "disks1":
		for _, vm := range configs.GetVms() {
			countMax := float32(getMax(vm))
			for _, d := range vm.Attributes.GetDisk() {
				dt := d.GetType()
				if dt == "" {
					dt = "!not-specified"
				} else {
					dt = dt[len("zones/{{.Zone}}/diskTypes/"):]
				}
				t := fmt.Sprintf("%s|%s", dt, d.GetInterface())
				m.addCount(t, countMax)
			}
		}
		c.print(a, m.toSlice())

	case "disks1-skip1":
		for _, vm := range configs.GetVms() {
			countMax := float32(getMax(vm))
			disks := vm.Attributes.GetDisk()
			for i := 1; i < len(disks); i++ {
				d := disks[i]
				dt := d.GetType()
				if dt == "" {
					dt = "!not-specified"
				} else {
					dt = dt[len("zones/{{.Zone}}/diskTypes/"):]
				}
				t := fmt.Sprintf("%s|%s", dt, d.GetInterface())
				m.addCount(t, countMax)
			}
		}
		c.print(a, m.toSlice())

	case "disks1-no_first":
		for _, vm := range configs.GetVms() {
			if len(vm.Attributes.GetDisk()) == 0 {
				m.addCount(cleanPrefix(vm), float32(getMax(vm)))
			}
		}
		c.print(a, m.toSlice())

	case "disks2-count":
		for _, vm := range configs.GetVms() {
			disksCount := len(vm.Attributes.GetDisk())
			p := fmt.Sprintf("%d disks", disksCount)
			countMax := float32(getMax(vm))
			m.addCount(p, countMax)
		}
		c.print(a, m.toSlice())

	case "disks3-extra":
		for _, vm := range configs.GetVms() {
			countMax := float32(getMax(vm))
			disks := vm.Attributes.GetDisk()
			// skip first always
			for i := 1; i < len(disks); i++ {
				if image := disks[i].GetImage(); image != "" {
					m.addCount(image, countMax)
				}
			}
		}
		c.print(a, m.toSlice())

	case "disks-many-prefix":
		for _, vm := range configs.GetVms() {
			if len(vm.Attributes.GetDisk()) > 1 {
				m.add(cleanPrefix(vm))
			}
		}
		c.print(a, m.toSlice())

	case "disks-single":
		for _, vm := range configs.GetVms() {
			if len(vm.Attributes.GetDisk()) == 1 {
				m.add(fmt.Sprintf("%s|%s", vm.Attributes.GetProject(), vm.GetPrefix()))
			}
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "min_cpu_platform":
		for _, vm := range configs.GetVms() {
			p := vm.Attributes.GetMinCpuPlatform()
			if p == "" {
				p = "!not-specified"
			}
			countMax := float32(getMax(vm))
			m.addCount(p, countMax)
		}
		c.print(a, m.toSlice())

	case "min_cpu_platform-prefixes":
		for _, vm := range configs.GetVms() {
			p := vm.Attributes.GetMinCpuPlatform()
			if p == "" {
				continue
			}
			p = fmt.Sprintf("%s|%s", cleanPrefix(vm), p)
			m.add(p)
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "network_interface":
		for _, vm := range configs.GetVms() {
			countMax := float32(getMax(vm))
			for _, ne := range vm.Attributes.GetNetworkInterface() {
				p := ne.GetNetwork()
				if p == "" {
					p = "---empty--"
				} else {
					p = p[strings.LastIndex(p, "/"):]
				}
				p = fmt.Sprintf("%s|%s", vm.Attributes.GetProject(), p)
				m.addCount(p, countMax)
			}
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "network_interface-config":
		for _, vm := range configs.GetVms() {
			countMax := float32(getMax(vm))
			for _, ne := range vm.Attributes.NetworkInterface {
				v := ""
				for _, c := range ne.GetAccessConfig() {
					v = v + c.GetType().String()
				}
				p := fmt.Sprintf("%v", v)
				if p == "" {
					p = "!empty"
				}
				m.addCount(p, countMax)
			}
		}
		c.print(a, m.toSlice())

	case "resource_group":
		for _, vm := range configs.GetVms() {
			m.addCount(resourceGroup(vm), float32(getMax(vm)))
		}
		c.print(a, m.toSlice())

	case "resource_group_with_project":
		for _, vm := range configs.GetVms() {
			p := fmt.Sprintf("%s|%s", resourceGroup(vm), vm.Attributes.GetProject())
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "resource_group_swarming":
		for _, vm := range configs.GetVms() {
			p := fmt.Sprintf("%s|%s", resourceGroup(vm), vm.Swarming)
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "region1":
		for _, vm := range configs.GetVms() {
			region := zoneToRegion(vm.GetAttributes().GetZone())
			m.addCount(region, float32(getMax(vm)))
		}
		c.print(a, m.toSlice())

	case "region1-components":
		printComponents(a, configs, "region", func(vm *gce.Config) string {
			return zoneToRegion(vm.GetAttributes().GetZone())
		})

	case "region-per-project":
		for _, vm := range configs.GetVms() {
			p := fmt.Sprintf("%s|%s", vm.Attributes.GetProject(), zoneToRegion(vm.GetAttributes().GetZone()))
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "zone1":
		for _, vm := range configs.GetVms() {
			p := vm.GetAttributes().GetZone()
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSlice())

	case "zone2-with-machine-type":
		for _, vm := range configs.GetVms() {
			p := fmt.Sprintf("%s %s", vm.GetAttributes().GetZone(), vm.GetAttributes().GetMachineType()[machineTypePrefixLength:])
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSlice())

	case "zone3-with-machine-components":
		printComponents(a, configs, "zone", func(vm *gce.Config) string {
			return vm.GetAttributes().GetZone()
		})

	case "zone4-uniq":
		bb := make(map[string]bool)
		for _, vm := range configs.GetVms() {
			p := fmt.Sprintf("%s|%s", zoneToRegion(vm.GetAttributes().GetZone()), cleanPrefix(vm))
			if bb[p] {
				m.add(p)
			}
			bb[p] = true
		}
		c.print(a, m.toSlice())

	case "machine1":
		for _, vm := range configs.GetVms() {
			p := vm.GetAttributes().GetMachineType()
			p = p[machineTypePrefixLength:]
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSlice())

	case "machine2-components":
		printComponents(a, configs, "machine-type", func(vm *gce.Config) string {
			return vm.GetAttributes().GetMachineType()[machineTypePrefixLength:]
		})

	case "machine3-cpu-type-components":
		printComponents(a, configs, "cpu-type", func(vm *gce.Config) string {
			mt := vm.GetAttributes().GetMachineType()[machineTypePrefixLength:]
			return mt[:strings.Index(mt, "-")]
		})
	case "machine4-disks-count":
		for _, vm := range configs.GetVms() {
			mt := vm.GetAttributes().GetMachineType()[machineTypePrefixLength:]
			mt = mt[:strings.Index(mt, "-")]
			disksCount := len(vm.Attributes.GetDisk())
			p := fmt.Sprintf("%s-%d", mt, disksCount)
			countMax := float32(getMax(vm))
			m.addCount(p, countMax)
		}
		c.print(a, m.toSlice())

	case "project":
		pmax := make(map[string]int32)
		pmin := make(map[string]int32)
		total := "!-- total --!"
		p := func(key string, min, max int32) {
			vmax := pmax[key]
			pmax[key] = vmax + max

			vmin := pmin[key]
			pmin[key] = vmin + min
		}
		for _, vm := range configs.GetVms() {
			min := getMin(vm)
			max := getMax(vm)
			p(vm.GetAttributes().GetProject(), min, max)
			p(total, min, max)
		}
		for k, v := range pmax {
			p := fmt.Sprintf("%s|%v|%v", k, pmin[k], v)
			m.add(p)
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "project-swarming":
		for _, vm := range configs.GetVms() {
			p := fmt.Sprintf("%s|%s", vm.GetSwarming(), vm.GetAttributes().GetProject())
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "project-region":
		printBySplit(a, configs, "project", "count", func(vm *gce.Config) string {
			return vm.GetAttributes().GetProject()
		}, func(vm *gce.Config) string {
			return zoneToRegion(vm.GetAttributes().GetZone())
		})

	case "project-region-cpu":
		printBySplit(a, configs, "project", "cpu", func(vm *gce.Config) string {
			return vm.GetAttributes().GetProject()
		}, func(vm *gce.Config) string {
			return zoneToRegion(vm.GetAttributes().GetZone())
		})

	case "project-zone":
		printBySplit(a, configs, "project", "count", func(vm *gce.Config) string {
			return vm.GetAttributes().GetProject()
		}, func(vm *gce.Config) string {
			return vm.GetAttributes().GetZone()
		})

	case "project-zone-cpu":
		printBySplit(a, configs, "project", "cpu", func(vm *gce.Config) string {
			return vm.GetAttributes().GetProject()
		}, func(vm *gce.Config) string {
			return vm.GetAttributes().GetZone()
		})

	case "project-zone-disk":
		printBySplit(a, configs, "project", "disk", func(vm *gce.Config) string {
			return vm.GetAttributes().GetProject()
		}, func(vm *gce.Config) string {
			return vm.GetAttributes().GetZone()
		})

	case "project-zone+machine_type":
		printBySplit(a, configs, "zone", "cpu", func(vm *gce.Config) string {
			return vm.GetAttributes().GetZone()
		}, func(vm *gce.Config) string {
			mt := vm.GetAttributes().GetMachineType()[machineTypePrefixLength:]
			return strings.Split(mt, "-")[0]
		})

	case "project-machine_type":
		printBySplit(a, configs, "project", "cpu", func(vm *gce.Config) string {
			return vm.GetAttributes().GetProject()
		}, func(vm *gce.Config) string {
			mt := vm.GetAttributes().GetMachineType()[machineTypePrefixLength:]
			return strings.Split(mt, "-")[0]
		})

	case "project-cpu_type":
		printBySplit(a, configs, "project", "count", func(vm *gce.Config) string {
			return vm.GetAttributes().GetProject()
		}, func(vm *gce.Config) string {
			return vm.Attributes.GetMinCpuPlatform()
		})

	case "project-zone+cpu_type":
		printBySplit(a, configs, "zone", "count", func(vm *gce.Config) string {
			return vm.Attributes.GetZone()
		}, func(vm *gce.Config) string {
			return vm.Attributes.GetMinCpuPlatform()
		})

	case "project-email":
		for _, vm := range configs.GetVms() {
			p := fmt.Sprintf("%s|%s", vm.GetAttributes().GetProject(), vm.Attributes.GetServiceAccount()[0].GetEmail())
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "project-scopes":
		for _, vm := range configs.GetVms() {
			m.add("-total-")
			for _, a := range vm.Attributes.GetServiceAccount() {
				for _, s := range a.GetScope() {
					m.add(s[len("https://www.googleapis.com/auth/"):])
				}
			}
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "images":
		for _, vm := range configs.GetVms() {
			image := getImage(vm)
			m.addCount(image, float32(getMax(vm)))
		}
		c.print(a, m.toSlice())

	case "swarming-realm":
		pm := prefixToRealm(bots, pools)
		for _, vm := range configs.GetVms() {
			project := vm.Attributes.GetProject()
			prefix := vm.GetPrefix()
			pool := pm[prefix]
			p := fmt.Sprintf("%s|%s", pool, project)
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "swarming-pools":
		pm := prefixToPoolsMap(bots)
		for _, vm := range configs.GetVms() {
			project := vm.Attributes.GetProject()
			prefix := vm.GetPrefix()
			pool := pm[prefix]
			p := fmt.Sprintf("%s|%s", pool, project)
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "swarming-pools-prefixes":
		pm := prefixToPoolsMap(bots)
		for _, vm := range configs.GetVms() {
			prefix := vm.GetPrefix()
			pools := pm[prefix]
			if len(pools) > 1 {
				panic("prefix:" + prefix + " used for 2 swarming pools:" + strings.Join(pools, "|"))
			}
			p := fmt.Sprintf("%s|%s|%s", pools, cleanPrefix(vm), vm.Attributes.GetProject())
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "swarming-pools-dup":
		pm := prefixToPoolsMap(bots)
		all := make(map[string]map[string][]string)
		for _, vm := range configs.GetVms() {
			project := vm.Attributes.GetProject()
			prefix := vm.GetPrefix()
			for _, pool := range pm[prefix] {
				if poolMap, ok := all[pool]; !ok {
					mp := make(map[string][]string)
					mp[project] = []string{prefix}
					all[pool] = mp
				} else if prefixes, ok := poolMap[project]; ok {
					// the project already there we are good
					poolMap[project] = append(prefixes, prefix)
				} else {
					// That is new project which used the same pool.
					// That is the problem!
					// The first add other projects and then current one.
					for otherProject, otherPrefixes := range poolMap {
						for _, otherPrefix := range otherPrefixes {
							p := fmt.Sprintf("%s|%s|%s", pool, otherProject, otherPrefix)
							m.add(p)
						}
					}
					p := fmt.Sprintf("%s|%s|%s", pool, project, cleanPrefix)
					m.add(p)
				}
			}
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "rbe_split":
		// find project by swarming
		// swarming:prefix+region
		p := make(map[string]map[string]bool)
		for _, vm := range configs.GetVms() {
			sw := vm.GetSwarming()
			if _, ok := p[sw]; !ok {
				p[sw] = make(map[string]bool)
			}
			p[sw][cleanPrefix(vm)+zoneToRegion(vm.GetAttributes().GetZone())] = true
		}
		fmt.Fprintf(a.GetOut(), "Total %d projects required\n", len(p))
		for k, v := range p {
			fmt.Fprintf(a.GetOut(), "%s: %d pools\n", k, len(v))
		}

	case "rbe_split-per-project":
		p := make(map[string]map[string]bool)
		for _, vm := range configs.GetVms() {
			sw := vm.Attributes.GetProject()
			if _, ok := p[sw]; !ok {
				p[sw] = make(map[string]bool)
			}
			p[sw][cleanPrefix(vm)] = true
		}
		fmt.Fprintf(a.GetOut(), "Total %d projects required\n", len(p))
		for k, v := range p {
			fmt.Fprintf(a.GetOut(), "%s: %d pools\n", k, len(v))
		}

	case "rbe_split-per-network":
		for _, vm := range configs.GetVms() {
			var network string
			if len(vm.Attributes.GetNetworkInterface()) > 0 {
				network = vm.Attributes.GetNetworkInterface()[0].GetNetwork()
				if network != "" {
					network = network[strings.LastIndex(network, "/")+1:]
				} else {
					network = "gcp-default"
				}
			}
			// project|swarming|network
			p := fmt.Sprintf("%s|%s|%s", vm.Attributes.GetProject(), vm.GetSwarming(), network)
			m.addCount(p, 1)
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "rbe_split-per-resource_group":
		for _, vm := range configs.GetVms() {
			var network string
			if len(vm.Attributes.GetNetworkInterface()) > 0 {
				network = vm.Attributes.GetNetworkInterface()[0].GetNetwork()
				if network != "" {
					network = network[strings.LastIndex(network, "/")+1:]
				} else {
					network = "gcp-default"
				}
			}
			// projects+swarming+network+resource_group
			p := fmt.Sprintf("%s|%s|%s|%s", vm.Attributes.GetProject(), vm.GetSwarming(), network, resourceGroup(vm))
			m.addCount(p, float32(getMax(vm)))
		}
		c.print(a, m.toSliceWithSeparator("|"))

	case "gcep-pools":
		p := make(map[string]bool)
		for _, vm := range configs.GetVms() {
			p[cleanPrefix(vm)] = true
		}
		fmt.Fprintf(a.GetOut(), "Total %d projects required\n", len(p))

	case "lifetime":
		for _, vm := range configs.GetVms() {
			v := vm.GetLifetime().String()
			if v == "" {
				v = "-not specified-"
			}
			m.add(v)
		}
		c.print(a, m.toSlice())

	case "labels":
		for _, vm := range configs.GetVms() {
			for k, v := range vm.GetAttributes().GetLabel() {
				if k == "gce_project" {
					continue
				}
				m.addCount(k+"|"+v, float32(getMax(vm)))
			}
		}
		c.print(a, m.toSlice())

	default:
		if c.taskName != "" {
			fmt.Fprintf(a.GetErr(), "Task name %q not supported yet!", c.taskName)
		} else {
			fmt.Fprintln(a.GetErr(), "Task name empty, Please specify!")
		}
	}
	return nil
}

func resourceGroup(vm *gce.Config) string {
	for k, v := range vm.GetAttributes().GetLabel() {
		if k == "resource_group" {
			return v
		}
	}
	return "unspecified"
}

func prefixToRealm(bots *modelspb.BotGroups, pools *modelspb.PoolGroups) map[string]string {
	pmPools := prefixToPoolsMap(bots)
	nsw := make(map[string][]string, len(pmPools))
	for k, pools := range pmPools {
		for _, pool := range pools {
			kl := nsw[pool]
			kl = append(kl, k)
			nsw[pool] = kl
		}
	}
	pm := make(map[string]string)
	for _, pool := range pools.GetPool() {
		realm := pool.GetRealm()
		if realm == "" {
			realm = pool.DefaultTaskRealm
		}
		for _, n := range pool.GetName() {
			if kl, ok := nsw[pool.Swarming+"|"+n]; ok {
				for _, prefix := range kl {
					// if _, ok := pm[prefix]; ok && prefix != "crossk-" {
					// 	panic(" !!  " + prefix + " already has: " + realm + " !!")
					// }
					pm[prefix] = fmt.Sprintf("%s|%s", pool.Swarming, realm)
				}
			}
		}
	}
	return pm
}

// Return
// key=prefix
// value=swarmign-pool
func prefixToPoolsMap(bots *modelspb.BotGroups) map[string][]string {
	pm := make(map[string][]string)
	for _, bot := range bots.GetBotGroup() {
		if len(bot.GetBotIdPrefix()) == 0 {
			continue
		}
		var pools []string
		for _, dims := range bot.GetDimensions() {
			if dp := strings.Split(dims, ":"); len(dp) > 1 && dp[0] == "pool" {
				pools = append(pools, bot.Name+"|"+dp[1])
			}
		}
		for _, prefix := range bot.GetBotIdPrefix() {
			if _, ok := pm[prefix]; ok && prefix != "crossk-" {
				panic(" !!  " + prefix + " already present in " + strings.Join(pools, "|") + " !!")
			}
			pm[prefix] = pools
		}
	}
	return pm
}

func zoneToRegion(zone string) string {
	i := strings.LastIndex(zone, "-")
	return zone[:i]
}

func getMax(vm *gce.Config) int32 {
	max := vm.GetAmount().GetMax()
	for _, g := range vm.GetAmount().GetChange() {
		if g.GetMax() > max {
			max = g.GetMax()
		}
	}
	return max
}

func getMin(vm *gce.Config) int32 {
	min := vm.GetAmount().GetMin()
	for _, g := range vm.GetAmount().GetChange() {
		if g.GetMin() < min {
			min = g.GetMin()
		}
	}
	return min
}

func cleanPrefix(vm *gce.Config) string {
	prefix := vm.GetPrefix()
	prefix = strings.Replace(prefix, "-"+vm.Attributes.GetZone(), "", -1)
	prefix = strings.TrimRight(prefix, "-")
	// if i := strings.Index(prefix, "-us-"); i > 0 {
	// 	prefix = prefix[:i]
	// }
	return prefix
}

func getImage(vm *gce.Config) string {
	return cleanImageName(vm, vm.GetAttributes().GetDisk()[0])
}

func cleanImageName(vm *gce.Config, disk *gce.Disk) string {
	image := disk.GetImage()
	if image == "" {
		return ""
	}
	image = image[:strings.LastIndex(image, "-")]
	image = image[:strings.LastIndex(image, "-")]
	if strings.HasPrefix(image, "global") {
		return vm.Attributes.GetProject() + "/" + image
	}
	return image
}

func cleanImage(vm *gce.Config) string {
	image := vm.Attributes.GetDisk()[0].GetImage()
	if image == "" {
		return ""
	}
	imageParts := strings.Split(image, "/")
	imageFullname := strings.Split(imageParts[len(imageParts)-1], "-")
	imageName := strings.Join(imageFullname[:len(imageFullname)-2], "-")
	return imageName
}

func printComponents(a subcommands.Application, configs *gce.Configs, delimeterName string, getDelimiter func(*gce.Config) string) {
	v := make(map[string]counter)
	for _, vm := range configs.GetVms() {
		delimeter := getDelimiter(vm)
		if _, ok := v[delimeter]; !ok {
			v[delimeter] = newCounter()
		}
		m := v[delimeter]
		mt := vm.GetAttributes().GetMachineType()[machineTypePrefixLength:]
		data := gcpMachines[mt]
		maxCount := float32(getMax(vm))
		m.addCount(counts, maxCount)
		m.addCount(cpu, data[0]*maxCount)
		m.addCount(ram, data[1]*maxCount)
		if len(data) > 2 {
			m.addCount(disks, float32(len(vm.GetAttributes().GetDisk()))*maxCount)
		}
	}
	fmt.Fprintf(a.GetOut(), "%-15s|%10s|%10s|%10s|%10s\n", delimeterName, "count", cpu, ram, disks)
	var keys []string
	for key := range v {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		val := v[key]
		fmt.Fprintf(a.GetOut(), "%-15s|%10.1f|%10.1f|%10.1f|%10.1f\n", key, val[counts], val[cpu], val[ram], val[disks])
	}
}
func printBySplit(a subcommands.Application, configs *gce.Configs, delimeterName, resource string, getDelimiter func(*gce.Config) string, getSpliter func(*gce.Config) string) {
	v := make(map[string]counter)
	splitMap := make(map[string]bool)
	for _, vm := range configs.GetVms() {
		splitMap[getSpliter(vm)] = true
	}
	for _, vm := range configs.GetVms() {
		delimeter := getDelimiter(vm)
		if _, ok := v[delimeter]; !ok {
			v[delimeter] = newCounter()
		}
		m := v[delimeter]
		split := getSpliter(vm)
		mt := vm.GetAttributes().GetMachineType()[machineTypePrefixLength:]
		data := gcpMachines[mt]
		maxCount := float32(getMax(vm))
		switch resource {
		case "count":
			m.addCount(split, maxCount)
		case "cpu":
			m.addCount(split, data[0]*maxCount)
		case "ram":
			m.addCount(split, data[1]*maxCount)
		case "disk":
			var d int64
			for _, disk := range vm.GetAttributes().GetDisk() {
				d += disk.GetSize()
			}
			m.addCount(split, float32(d)*maxCount)
		}
	}
	var regions []string
	for region := range splitMap {
		regions = append(regions, region)
	}
	sort.Strings(regions)
	title := fmt.Sprintf("%-15s", delimeterName)
	for _, r := range regions {
		title += fmt.Sprintf("|%10s", r)
	}
	fmt.Fprintln(a.GetOut(), title)
	var keys []string
	for key := range v {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		val := v[key]
		row := fmt.Sprintf("%-15s", key)
		for _, r := range regions {
			row += fmt.Sprintf("|%10.1f", val[r])
		}
		fmt.Fprintln(a.GetOut(), row)
	}
}

func (c *gcepConfigRun) print(a subcommands.Application, s []string) {
	sort.Strings(s)
	for _, k := range s {
		fmt.Fprintf(a.GetOut(), "%s\n", k)
	}
}

func (c *gcepConfigRun) readFile(dir, fn string, t proto.Message) error {
	file := filepath.Join(dir, fn)
	f, err := os.ReadFile(file)
	if err != nil {
		return errors.Annotate(err, "read file").Err()
	}
	if err := proto.UnmarshalText(string(f), t); err != nil {
		return errors.Annotate(err, "failed to load %q", file).Err()
	}
	log.Printf("Finished parsing %q!\n", file)
	return nil
}

type counter map[string]float32

func newCounter() counter {
	return make(counter)
}

func (m counter) add(k string) {
	c := m[k]
	c += 1
	m[k] = c
}

func (m counter) addCount(k string, i float32) {
	c := m[k]
	c += i
	m[k] = c
}

func (m counter) toKeys() []string {
	var s []string
	for k := range m {
		s = append(s, k)
	}
	return s
}

func (m counter) toSlice() []string {
	return m.toSliceWithSeparator(":")
}

func (m counter) toSliceWithSeparator(separator string) []string {
	var s []string
	for k, v := range m {
		s = append(s, fmt.Sprintf("%v\t%s%v", k, separator, v))
	}
	return s
}

// data from http://cs/h/chromium/infra/infra_superproject/+/main:data/config/starlark/common/lib/gce.star
// Values specified in order:
// 0- CPUs
// 1- RAM GB
// 2 and ... Local SSDs count Allowed
var gcpMachines = map[string][]float32{
	"c2-standard-16":   {16, 64, 2, 4, 8},
	"c2-standard-30":   {30, 120, 4, 8},
	"c2-standard-60":   {60, 240, 8},
	"c2d-standard-112": {112, 448, 8},
	"e2-highmem-8":     {8, 64, 0},
	"e2-highmem-16":    {16, 128, 0},
	"e2-standard-2":    {2, 8, 0},
	"e2-standard-4":    {4, 16, 0},
	"e2-standard-8":    {8, 32, 0},
	"e2-standard-16":   {16, 64, 0},
	"e2-standard-32":   {32, 128, 0},
	"n1-standard-1":    {1, 3.75, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-standard-2":    {2, 7.5, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-standard-4":    {4, 15, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-standard-8":    {8, 30, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-standard-16":   {16, 60, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-standard-32":   {32, 120, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-standard-64":   {64, 240, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-highcpu-4":     {4, 3.6, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-highcpu-8":     {8, 7.2, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-highmem-2":     {2, 13, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-highmem-8":     {8, 52, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-highmem-16":    {16, 104, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n1-highmem-32":    {32, 208, 1, 2, 3, 4, 5, 6, 7, 8, 16, 24},
	"n2-standard-2":    {2, 8, 1, 2, 4, 8, 16, 24},
	"n2-standard-4":    {4, 16, 1, 2, 4, 8, 16, 24},
	"n2-standard-8":    {8, 32, 1, 2, 4, 8, 16, 24},
	"n2-standard-16":   {16, 64, 2, 4, 8, 16, 24},
	"n2-standard-32":   {32, 128, 4, 8, 16, 24},
	"n2-standard-64":   {64, 256, 8, 16, 24},
	"n2-standard-128":  {128, 512, 16, 24},
	"n2-highmem-8":     {8, 64, 1, 2, 4, 8, 16, 24},
	"n2-highmem-16":    {16, 128, 2, 4, 8, 16, 24},
	"n2-highmem-32":    {32, 256, 4, 8, 16, 24},
	"n2-highmem-64":    {64, 512, 8, 16, 24},
	"n2d-standard-2":   {2, 8, 1, 2, 4, 8, 16, 24},
	"n2d-standard-8":   {8, 32, 1, 2, 4, 8, 16, 24},
	"n2d-standard-16":  {16, 64, 1, 2, 4, 8, 16, 24},
	"n2d-standard-32":  {32, 128, 2, 4, 8, 16, 24},
	"n2d-standard-128": {128, 512},
	"t2d-standard-48":  {48, 192, 0},
	"t2d-standard-60":  {60, 240, 0},
	"t2a-standard-8":   {8, 32, 0},
	"t2a-standard-16":  {16, 64, 0},
	"t2a-standard-48":  {48, 192, 0},

	// # Used by ChromeOS".
	"custom-32-65536":    {32, 64},
	"e2-small":           {.5, 2},
	"e2-medium":          {1, 4},
	"e2-custom-32-65536": {32, 64},
	"f1-micro":           {.2, .6},
	"g1-small":           {.5, 1.7},
	"g2-standard-4":      {4, 16, 1},
	"n2-highcpu-64":      {64, 64, 4, 8, 16, 24},
	"n2d-highcpu-64":     {64, 64, 4, 8, 16, 24},
	"n2d-highmem-64":     {64, 512, 4, 8, 16, 24},
	"n2d-standard-64":    {64, 256, 4, 8, 16, 24},
	"n2d-standard-224":   {224, 896, 4, 8, 16, 24},
}

func (c *gcepConfigRun) loadGcepConfigs() (*gce.Configs, error) {
	if c.targetFileGcep == "" {
		return nil, errors.Reason("target file is not provided").Err()
	}
	configs := &gce.Configs{}
	if c.targetFileGcep != "" && c.source != "dev" {
		configsProd := &gce.Configs{}
		if err := c.readFile(c.targetFileGcep, "vms.cfg", configsProd); err != nil {
			return nil, errors.Annotate(err, "load target  GCEP file").Err()
		}
		for _, vm := range configsProd.GetVms() {
			if vm.Attributes.Label == nil {
				vm.Attributes.Label = make(map[string]string)
			}
			vm.Attributes.Label["gce_project"] = "prod"
			configs.Vms = append(configs.Vms, vm)
		}
	}
	if c.targetFileGcepDev != "" && c.source != "prod" {
		configsDev := &gce.Configs{}
		if err := c.readFile(c.targetFileGcepDev, "vms.cfg", configsDev); err != nil {
			return nil, errors.Annotate(err, "load target  GCEP file").Err()
		}
		for _, vm := range configsDev.GetVms() {
			if vm.Attributes.Label == nil {
				vm.Attributes.Label = make(map[string]string)
			}
			vm.Attributes.Label["gce_project"] = "dev"
			configs.Vms = append(configs.Vms, vm)
		}
	}
	return configs, nil
}

func (c *gcepConfigRun) readBotsPools(dir, name string, bots *modelspb.BotGroups, pools *modelspb.PoolGroups) error {
	if dir == "" {
		return nil
	}
	bots1 := &modelspb.BotGroups{}
	if err := c.readFile(dir, "bots.cfg", bots1); err != nil {
		return errors.Annotate(err, "read bots and pools %s", dir).Err()
	}
	for _, g := range bots1.GetBotGroup() {
		g.Name = name
		bots.BotGroup = append(bots.BotGroup, g)
	}

	pools1 := &modelspb.PoolGroups{}
	if err := c.readFile(dir, "pools.cfg", pools1); err != nil {
		return errors.Annotate(err, "read bots and pools %s", dir).Err()
	}
	for _, g := range pools1.GetPool() {
		g.Swarming = name
		pools.Pool = append(pools.Pool, g)
	}
	return nil
}

func (c *gcepConfigRun) loadBotConfigs() (*modelspb.BotGroups, *modelspb.PoolGroups, error) {
	bots := &modelspb.BotGroups{}
	pools := &modelspb.PoolGroups{}
	if err := c.readBotsPools(c.targetFileBotOS, "chromeos-swarming", bots, pools); err != nil {
		return nil, nil, errors.Annotate(err, "load configs").Err()
	}
	if err := c.readBotsPools(c.targetFileBotSwarm, "chromium-swarm", bots, pools); err != nil {
		return nil, nil, errors.Annotate(err, "load configs").Err()
	}
	if err := c.readBotsPools(c.targetFileBotSwarmDev, "chromium-swarm-dev", bots, pools); err != nil {
		return nil, nil, errors.Annotate(err, "load configs").Err()
	}
	if err := c.readBotsPools(c.targetFileBotChrome, "chrome-swarming", bots, pools); err != nil {
		return nil, nil, errors.Annotate(err, "load configs").Err()
	}
	if err := c.readBotsPools(c.targetFileBotOmnibot, "omnibot-swarming-server", bots, pools); err != nil {
		return nil, nil, errors.Annotate(err, "load configs").Err()
	}
	return bots, pools, nil
}

type arrayString []string

func (i *arrayString) String() string {
	return "my string representation"
}

func (i *arrayString) Set(value string) error {
	*i = append(*i, value)
	return nil
}

type record struct {
	vm    *gce.Config
	pools []string
	realm string
}

func cvsHeader() []string {
	return []string{
		"project",
		"Swarming",
		"Swarming-pool",
		"Prefix",
		"Region",
		"lifetime",
		"machine-type",
		"machine-family",
		"local_disk",
		"network",
		"max-vm-instances",
		"min-vm-instances",
		"max-cores",
		"min-cores",
		"vm-cores",
		"serviceAccount",
		"vm_image",
		"resource_group",
		"scaling",
		"account_count",
		"metadatas",
		"metadata_keys",
		"metadatas_count",
		"realm",
		"assigned_owner",
		"config_source",
		"secure_boot",
	}
}
func (r *record) Row() []string {
	machine := r.vm.GetAttributes().GetMachineType()[machineTypePrefixLength:]
	region := zoneToRegion(r.vm.GetAttributes().GetZone())
	project := r.vm.Attributes.GetProject()
	prefix := r.vm.GetPrefix()
	lifetime := r.vm.GetLifetime().GetDuration()
	local_disk := "-no-local-"
	disks := r.vm.Attributes.GetDisk()
	for i := 1; i < len(disks); i++ {
		dt := disks[i].Type
		if dt == "" {
			continue
		}
		local_disk = dt[len("zones/{{.Zone}}/diskTypes/"):]
	}
	network := "-default"
	for _, ne := range r.vm.Attributes.GetNetworkInterface() {
		p := ne.GetNetwork()
		if p == "" {
			continue
		}
		network = p[strings.LastIndex(p, "/"):]
	}
	data := gcpMachines[machine]
	maxInstances := float32(getMax(r.vm))
	minInstances := float32(getMin(r.vm))
	if len(data) == 0 {
		panic("Fail to get data for " + machine)
	}
	scalingType := "fixed"
	if len(r.vm.Amount.Change) > 1 {
		scalingType = "time-based"
	} else if r.vm.GetAmount().Max != r.vm.GetAmount().Min {
		scalingType = "auto-scaling"
	}
	vmCores := data[0]
	maxCores := vmCores * maxInstances
	minCores := vmCores * minInstances
	var swarmingPool string
	if len(r.pools) > 0 {
		var spools []string
		for _, pool := range r.pools {
			spools = append(spools, strings.Split(pool, "|")[1])
		}
		swarmingPool = strings.Join(spools, "|")
	}
	var accounts []string
	for _, a := range r.vm.Attributes.GetServiceAccount() {
		if a.Email != "" {
			accounts = append(accounts, a.Email)
		}
	}
	var metadatas []string
	var metadataKeys []string
	for _, m := range r.vm.Attributes.GetMetadata() {
		if text := m.GetFromText(); text != "" {
			metadataKeys = append(metadataKeys, strings.Split(text, ":")[0])
			metadatas = append(metadatas, text)
		}
		if file := m.GetFromFile(); file != "" {
			metadataKeys = append(metadataKeys, strings.Split(file, ":")[0])
			metadatas = append(metadatas, file)
		}
	}
	config_source := r.vm.Attributes.Label["gce_project"]
	return []string{
		project,
		r.vm.Swarming,
		swarmingPool,
		prefix,
		region,
		lifetime,
		machine,
		machine[:strings.Index(machine, "-")],
		local_disk,
		network,
		fmt.Sprintf("%10.1f", maxInstances),
		fmt.Sprintf("%10.1f", minInstances),
		fmt.Sprintf("%10.1f", maxCores),
		fmt.Sprintf("%10.1f", minCores),
		fmt.Sprintf("%10.1f", vmCores),
		strings.Join(accounts, "|"),
		cleanImageName(r.vm, r.vm.Attributes.Disk[0]),
		resourceGroup(r.vm),
		scalingType,
		fmt.Sprintf("%10d", len(accounts)),
		strings.Join(metadatas, "|"),
		strings.Join(metadataKeys, "|"),
		fmt.Sprintf("%10d", len(metadatas)),
		r.realm,
		strings.Join(r.vm.Owner, "|"),
		config_source,
		fmt.Sprintf("%v", r.vm.GetAttributes().GetEnableSecureBoot()),
	}
}

func cvs(records []*record) error {
	file, err := os.Create("/tr/plx.csv")
	if err != nil {
		return err
	}
	defer file.Close()
	// Create writer
	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header.
	if err := writer.Write(cvsHeader()); err != nil {
		return err
	}
	for _, r := range records {
		if err := writer.Write(r.Row()); err != nil {
			return err
		}
	}
	return nil
}
