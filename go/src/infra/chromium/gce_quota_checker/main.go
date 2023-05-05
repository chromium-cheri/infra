// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"google.golang.org/api/iterator"

	compute "cloud.google.com/go/compute/apiv1"
	"cloud.google.com/go/compute/apiv1/computepb"

	"github.com/golang/protobuf/proto"
	gceproviderpb "go.chromium.org/luci/gce/api/config/v1"

	monitoring "cloud.google.com/go/monitoring/apiv3/v2"
	"cloud.google.com/go/monitoring/apiv3/v2/monitoringpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const USAGE = `
$ ./gce_quota_checker [--project some-project-ID] path/to/vms.cfg path/to/another/vms.cfg

This will sum up all deployments in the specified vms.cfg files for the
specified GCP project, then check those against the allowed quotas for the
project. This checks:
- VM instances per region
- instanced per VPC network
- in-use IPs per region
- CPUs per region (N1)
- N2 CPUs per region
- HDD per region
- SSD per region
- local SSD per region + family

Hints:
- region == "us-east1"
- zone == "us-east1-d"
- family == "n1", "n2", "e2", etc

NOTE: need to run 'gcloud auth application-default login' locally first.
`

func parseFlags() (string, bool, []string) {
	gcpProject := flag.String("project", "google.com:chromecompute", "ID of the project to get quota for.")
	isVerbose := flag.Bool("verbose", false, "Prints full quota usage.")
	flag.Usage = func() {
		fmt.Printf("%v\n", USAGE)
		os.Exit(1)
	}
	flag.Parse()
	paths := flag.Args()
	if len(paths) == 0 {
		flag.Usage()
	}
	return *gcpProject, *isVerbose, paths
}

func loadCfg(cfg_path string, configs *gceproviderpb.Configs) {
	in, err := os.ReadFile(cfg_path)
	if err != nil {
		log.Fatalln("Error reading cfg file:", err)
	}
	if err := proto.UnmarshalText(string(in), configs); err != nil {
		log.Fatalln("Failed to parse gce config:", err)
	}
}

func zoneToRegion(zone string, possibleRegions []string) string {
	for _, region := range possibleRegions {
		if strings.HasPrefix(zone, region) {
			return region
		}
	}
	log.Fatalln("Couldn't find region for: ", zone)
	return zone
}

// Returns the family (eg: "e2" or "n1") and the core count of the machine type.
func getFamilyAndCoresFromType(machineType string) (string, int32) {
	if machineType == "g1-small" {
		return "g1", 1
	} else if machineType == "e2-medium" {
		return "e2", 2
	}
	var machineTypeRe = regexp.MustCompile(`^(.*)-.*-(\d+)$`)
	matches := machineTypeRe.FindSubmatch([]byte(machineType))
	if len(matches) != 3 {
		log.Fatalln("Unknown machine type: ", machineType)
	}
	cores, err := strconv.Atoi(string(matches[2]))
	if err != nil {
		log.Fatalln("Uknown core count in machine type: ", machineType)
	}
	return string(matches[1]), int32(cores)
}

// Returns the amount (HDD, remote SSD, local SSD) in GB that the disk will
// take-up.
func getDiskStats(disk *gceproviderpb.Disk) (int64, int64, int64) {
	if disk.Size == 0 {
		log.Fatalln("Disk doesn't have a size: ", disk)
	}
	if disk.Type != "" {
		parts := strings.Split(disk.Type, "/")
		diskType := parts[len(parts)-1]
		if diskType == "local-ssd" {
			return 0, 0, disk.Size
		} else if diskType == "pd-ssd" {
			return 0, disk.Size, 0
		} else {
			log.Fatalln("Unknown disk type: ", diskType)
		}

	}
	return disk.Size, 0, 0
}

func main() {
	ctx := context.Background()

	project, isVerbose, cfgPaths := parseFlags()

	n2CpusPerRegionQuota := make(map[string]int32)
	cpusPerRegionQuota := make(map[string]int32)
	iPsPerRegionQuota := make(map[string]int32)
	instancesPerRegionQuota := make(map[string]int32)
	localSSDPerRegionPerFamilyQuota := make(map[string]map[string]int64)
	hddPerRegionQuota := make(map[string]int64)
	remoteSSDPerRegionQuota := make(map[string]int64)
	instancesPerNetworkQuota := make(map[string]int64)

	// Get regions and their quotas. Simply calling ListRegion will get
	// a variety of quota info for each region, which includes most of
	// what we care about.
	c, err := compute.NewRegionsRESTClient(ctx)
	if err != nil {
		log.Fatalln("Error init'ing gcloud client:", err)
	}
	defer c.Close()
	req := &computepb.ListRegionsRequest{
		Project: project,
	}
	var regions []string
	it := c.List(ctx, req)
	for {
		resp, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Fatalln("Error listing regions:", err)
		}
		regions = append(regions, *resp.Name)
		for _, quota := range resp.Quotas {
			if *quota.Metric == "N2_CPUS" {
				n2CpusPerRegionQuota[*resp.Name] = int32(*quota.Limit)
			} else if *quota.Metric == "CPUS" {
				cpusPerRegionQuota[*resp.Name] = int32(*quota.Limit)
			} else if *quota.Metric == "IN_USE_ADDRESSES" {
				iPsPerRegionQuota[*resp.Name] = int32(*quota.Limit)
			} else if *quota.Metric == "INSTANCES" {
				instancesPerRegionQuota[*resp.Name] = int32(*quota.Limit)
			} else if *quota.Metric == "DISKS_TOTAL_GB" {
				hddPerRegionQuota[*resp.Name] = int64(*quota.Limit)
			} else if *quota.Metric == "SSD_TOTAL_GB" {
				remoteSSDPerRegionQuota[*resp.Name] = int64(*quota.Limit)
			}
		}
	}

	// Get local-SSD per region per vm-family quotas. Need to query a quota
	// metric for this.
	mc, err := monitoring.NewMetricClient(ctx)
	if err != nil {
		log.Fatalln(err)
	}
	defer mc.Close()
	// Get all points in the metric in the past 1 day. This metric doesn't
	// seem to get updated very often, so need a big window.
	startTime := time.Now().UTC().Add(time.Hour * -24)
	endTime := time.Now().UTC()
	monitoringRequest := &monitoringpb.ListTimeSeriesRequest{
		Name:   "projects/" + project,
		Filter: `metric.type = "compute.googleapis.com/quota/local_ssd_total_storage_per_vm_family/limit"`,
		Interval: &monitoringpb.TimeInterval{
			StartTime: &timestamppb.Timestamp{
				Seconds: startTime.Unix(),
			},
			EndTime: &timestamppb.Timestamp{
				Seconds: endTime.Unix(),
			},
		},
	}
	timeSeriesIterator := mc.ListTimeSeries(ctx, monitoringRequest)
	for {
		timeSeriesResp, err := timeSeriesIterator.Next()
		if err == iterator.Done {
			break
		} else if err != nil {
			log.Fatalln(err)
		}
		var machineFamily string
		var region string
		for labelKey, labelVal := range timeSeriesResp.Metric.Labels {
			if labelKey == "vm_family" {
				machineFamily = strings.ToLower(labelVal)
			}
		}
		for labelKey, labelVal := range timeSeriesResp.Resource.Labels {
			if labelKey == "location" {
				region = labelVal
			}
		}
		found := false
		for _, r := range regions {
			if r == region {
				found = true
			}
		}
		if !found {
			continue
		}
		_, ok := localSSDPerRegionPerFamilyQuota[region]
		if !ok {
			localSSDPerRegionPerFamilyQuota[region] = make(map[string]int64)
		}
		localSSDPerRegionPerFamilyQuota[region][machineFamily] = timeSeriesResp.Points[0].Value.GetInt64Value()
	}

	// Get the number of instances per network. Also need to query a quota
	// metric for this.
	startTime = time.Now().UTC().Add(time.Hour * -24)
	endTime = time.Now().UTC()
	monitoringRequest = &monitoringpb.ListTimeSeriesRequest{
		Name:   "projects/" + project,
		Filter: `metric.type="compute.googleapis.com/quota/instances_per_vpc_network/limit"`,
		Interval: &monitoringpb.TimeInterval{
			StartTime: &timestamppb.Timestamp{
				Seconds: startTime.Unix(),
			},
			EndTime: &timestamppb.Timestamp{
				Seconds: endTime.Unix(),
			},
		},
	}
	timeSeriesIterator = mc.ListTimeSeries(ctx, monitoringRequest)
	for {
		timeSeriesResp, err := timeSeriesIterator.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Fatalln(err)
		}
		var networkName string
		for labelKey, labelVal := range timeSeriesResp.Resource.Labels {
			// FIXME: Get this mapping by querying the project?
			if labelKey == "network_id" {
				if labelVal == "655963314494161580" {
					networkName = "c10"
				} else if labelVal == "2688805488330601365" {
					networkName = "c4"
				} else if labelVal == "13012605346896030474" {
					networkName = "default"
				} else if labelVal == "2893051718470468954" {
					networkName = "crbug1320004-test-network"
				} else {
					log.Fatalln("Unknown network id: ", labelVal)
				}
			}
		}
		instancesPerNetworkQuota[networkName] = timeSeriesResp.Points[0].Value.GetInt64Value()
	}

	// Load vms.cfg files
	var configs []*gceproviderpb.Config
	for _, cfgPath := range cfgPaths {
		thisConfig := gceproviderpb.Configs{}
		loadCfg(cfgPath, &thisConfig)
		configs = append(configs, thisConfig.Vms...)
	}

	instancesPerRegionUsage := make(map[string]int32)
	instancesPerNetworkUsage := make(map[string]int32)
	iPsPerRegionUsage := make(map[string]int32)
	cpusPerRegionUsage := make(map[string]int32)
	n2CpusPerRegionUsage := make(map[string]int32)
	hddPerRegionUsage := make(map[string]int64)
	remoteSSDPerRegionUsage := make(map[string]int64)
	localSSDPerRegionPerFamilyUsage := make(map[string]map[string]int64)

	// Parse vms.cfg
	for _, config := range configs {
		if config.Attributes.Project != project {
			continue
		}
		region := zoneToRegion(config.Attributes.Zone, regions)

		// Get max num instances
		maxInstances := config.Amount.Max
		for _, scheduledChange := range config.Amount.Change {
			if scheduledChange.Max > maxInstances {
				maxInstances = scheduledChange.Max
			}
		}
		instancesPerRegionUsage[region] += maxInstances

		// Get network
		if len(config.Attributes.NetworkInterface) != 1 || config.Attributes.NetworkInterface[0].Network == "" {
			log.Fatalln("Unknown network config on ", config.Prefix)
		}
		network := config.Attributes.NetworkInterface[0].Network
		network, _ = strings.CutPrefix(network, "global/networks/")
		instancesPerNetworkUsage[network] += maxInstances

		// Get IP address
		if len(config.Attributes.NetworkInterface[0].AccessConfig) > 1 {
			log.Fatalln("Unknown access config on ", config.Prefix)
		} else if len(config.Attributes.NetworkInterface[0].AccessConfig) == 1 {
			iPsPerRegionUsage[region] += maxInstances
		}

		// Get core count
		parts := strings.Split(config.Attributes.MachineType, "/")
		mt := parts[len(parts)-1]
		family, cores := getFamilyAndCoresFromType(mt)
		maxCores := maxInstances * cores
		if family == "n2" {
			n2CpusPerRegionUsage[region] += maxCores
		} else {
			cpusPerRegionUsage[region] += maxCores
		}

		// Get disk info
		var totalHDD, totalRemoteSSD, totalLocalSSD int64
		for _, disk := range config.Attributes.Disk {
			hdd, remoteSSD, localSSD := getDiskStats(disk)
			totalHDD += hdd
			totalRemoteSSD += remoteSSD
			totalLocalSSD += localSSD
		}
		hddPerRegionUsage[region] += int64(maxInstances) * totalHDD
		remoteSSDPerRegionUsage[region] += int64(maxInstances) * totalRemoteSSD
		_, ok := localSSDPerRegionPerFamilyUsage[region]
		if !ok {
			localSSDPerRegionPerFamilyUsage[region] = make(map[string]int64)
		}
		localSSDPerRegionPerFamilyUsage[region][family] += int64(maxInstances) * totalLocalSSD
	}

	// Compare usages vs quota.
	// FIXME: Make this less repetitive.
	// FIXME: And also prettier?
	cutoffPercent := 90.0 // FIXME: Make this a cmd-line arg?
	quotaErrors := make([]string, 0)
	for network, instances := range instancesPerNetworkUsage {
		max := instancesPerNetworkQuota[network]
		percentage := 100 * float64(instances) / float64(max)
		if percentage >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("Instances in network ", network, " at ", percentage, "%"))
		}
		if isVerbose {
			fmt.Print("Instances per network: ", network, ": ", percentage, "% (", instances, " of ", max, ")\n")
		}
	}
	for region, instances := range instancesPerRegionUsage {
		max := instancesPerRegionQuota[region]
		percentage := 100 * float64(instances) / float64(max)
		if percentage >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("Instances in ", region, " at ", percentage, "%"))
		}
		if isVerbose {
			fmt.Print("Instances per region: ", region, ": ", percentage, "% (", instances, " of ", max, ")\n")
		}
	}
	for region, instances := range iPsPerRegionUsage {
		max := iPsPerRegionQuota[region]
		percentage := 100 * float64(instances) / float64(max)
		if percentage >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("IPs in ", region, " at ", percentage, "%"))
		}
		if isVerbose {
			fmt.Print("IPs per region: ", region, ": ", percentage, "% (", instances, " of ", max, ")\n")
		}
	}
	for region, cpus := range cpusPerRegionUsage {
		max := cpusPerRegionQuota[region]
		percentage := 100 * float64(cpus) / float64(max)
		if percentage >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("CPUs in ", region, " at ", percentage, "%"))
		}
		if isVerbose {
			fmt.Print("CPUs per region: ", region, ": ", percentage, "% (", cpus, " of ", max, ")\n")
		}
	}
	for region, cpus := range n2CpusPerRegionUsage {
		max := n2CpusPerRegionQuota[region]
		percentage := 100 * float64(cpus) / float64(max)
		if percentage >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("N2 CPUs in ", region, " at ", percentage, "%"))
		}
		if isVerbose {
			fmt.Print("N2 CPUs per region: ", region, ": ", percentage, "% (", cpus, " of ", max, ")\n")
		}
	}
	for region, gb := range hddPerRegionUsage {
		max := hddPerRegionQuota[region]
		percentage := 100 * float64(gb) / float64(max)
		if percentage >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("HDD in ", region, " at ", percentage, "%"))
		}
		if isVerbose {
			fmt.Print("HDD GB per region: ", region, ": ", percentage, "% (", gb, " of ", max, ")\n")
		}
	}
	for region, gb := range remoteSSDPerRegionUsage {
		max := remoteSSDPerRegionQuota[region]
		percentage := 100 * float64(gb) / float64(max)
		if percentage >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("Remote SSDs in ", region, " at ", percentage, "%"))
		}
		if isVerbose {
			fmt.Print("Remote SSD GB per region: ", region, ": ", percentage, "% (", gb, " of ", max, ")\n")
		}
	}
	for region, vmFamilyMap := range localSSDPerRegionPerFamilyUsage {
		for vmFamily, gb := range vmFamilyMap {
			max, present := localSSDPerRegionPerFamilyQuota[region][vmFamily]
			if !present {
				continue
			}
			percentage := 100 * float64(gb) / float64(max)
			if percentage >= cutoffPercent {
				quotaErrors = append(quotaErrors, fmt.Sprint("Local SSDs for ", vmFamily, " in ", region, " at ", percentage, "%"))
			}
			if isVerbose {
				fmt.Print("Local SSD GB per region per vm_family: ", vmFamily, " + ", region, ": ", percentage, "% (", gb, " of ", max, ")\n")
			}
		}
	}
	if len(quotaErrors) > 0 {
		fmt.Print("UH OH! One more quotas at or above ", cutoffPercent, "%\n")
		for _, quotaError := range quotaErrors {
			fmt.Println(quotaError)
		}
		os.Exit(1)
	}

}
