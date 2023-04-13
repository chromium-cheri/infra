// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/*

Need to run `gcloud auth application-default login` locally first.

Note:
- region == "us-east1"
- zone == "us-east1-d"
- family == "n1", "n2", "e2", etc

This checks:
- VM instances per region
- instanced per VPC network
- in-use IPs per region
- CPUs per region (N1)
- N2 CPUs per region
- HDD per region
- SSD per region
- local SSD per region + family
*/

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

func parseFlags() (string, []string) {
	gcpProject := flag.String("project", "google.com:chromecompute", "ID of the project to get quota for.")
	flag.Parse()
	paths := flag.Args()
	if len(paths) == 0 {
		log.Fatalln("Need to pass in VM cfg files to parse")
	}
	return *gcpProject, paths
}

var machineTypeRe = regexp.MustCompile(`^(.*)-.*-(\d+)$`)

func loadCfg(cfg_path string, configs *gceproviderpb.Configs) {
	in, err := os.ReadFile(cfg_path)
	if err != nil {
		log.Fatalln("Error reading file:", err)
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

func getFamilyAndCoresFromType(machineType string) (string, int32) {
	if machineType == "g1-small" {
		return "g1", 1
	} else if machineType == "e2-medium" {
		return "e2", 2
	}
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

	project, cfgPaths := parseFlags()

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
		}
		if err != nil {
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
	// metric for this. Only needs a 2 hour lookback, since it seems this
	// metric is updated more frequently.
	startTime = time.Now().UTC().Add(time.Hour * -2)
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
	exceeded := false
	cutoff := 90.0 // FIXME: Make this a cmd-line arg?
	fmt.Println("Instances per network:")
	for network, instances := range instancesPerNetworkUsage {
		max := instancesPerNetworkQuota[network]
		percentage := 100 * float64(instances) / float64(max)
		if percentage >= cutoff {
			exceeded = true
		}
		fmt.Print("\t", network, ":\n\t\t", percentage, "% (", instances, " of ", max, ")\n")
	}
	fmt.Println("Instances per region:")
	for region, instances := range instancesPerRegionUsage {
		max := instancesPerRegionQuota[region]
		percentage := 100 * float64(instances) / float64(max)
		if percentage >= 90 {
			exceeded = true
		}
		fmt.Print("\t", region, ":\n\t\t", percentage, "% (", instances, " of ", max, ")\n")
	}
	fmt.Println("IPs per region:")
	for region, instances := range iPsPerRegionUsage {
		max := iPsPerRegionQuota[region]
		percentage := 100 * float64(instances) / float64(max)
		if percentage >= 90 {
			exceeded = true
		}
		fmt.Print("\t", region, ":\n\t\t", percentage, "% (", instances, " of ", max, ")\n")
	}
	fmt.Println("CPUs per region:")
	for region, cpus := range cpusPerRegionUsage {
		max := cpusPerRegionQuota[region]
		percentage := 100 * float64(cpus) / float64(max)
		if percentage >= 90 {
			exceeded = true
		}
		fmt.Print("\t", region, ":\n\t\t", percentage, "% (", cpus, " of ", max, ")\n")
	}
	fmt.Println("N2 CPUs per region:")
	for region, cpus := range n2CpusPerRegionUsage {
		max := n2CpusPerRegionQuota[region]
		percentage := 100 * float64(cpus) / float64(max)
		if percentage >= 90 {
			exceeded = true
		}
		fmt.Print("\t", region, ":\n\t\t", percentage, "% (", cpus, " of ", max, ")\n")
	}
	fmt.Println("HDD GB per region:")
	for region, gb := range hddPerRegionUsage {
		max := hddPerRegionQuota[region]
		percentage := 100 * float64(gb) / float64(max)
		if percentage >= 90 {
			exceeded = true
		}
		fmt.Print("\t", region, ":\n\t\t", percentage, "% (", gb, " of ", max, ")\n")
	}
	fmt.Println("Remote SSD GB per region:")
	for region, gb := range remoteSSDPerRegionUsage {
		max := remoteSSDPerRegionQuota[region]
		percentage := 100 * float64(gb) / float64(max)
		if percentage >= 90 {
			exceeded = true
		}
		fmt.Print("\t", region, ":\n\t\t", percentage, "% (", gb, " of ", max, ")\n")
	}
	fmt.Println("Local SSD GB per region per vm_family:")
	for region, vmFamilyMap := range localSSDPerRegionPerFamilyUsage {
		for vmFamily, gb := range vmFamilyMap {
			max, present := localSSDPerRegionPerFamilyQuota[region][vmFamily]
			if !present {
				continue
			}
			percentage := 100 * float64(gb) / float64(max)
			if percentage >= 90 {
				exceeded = true
			}
			fmt.Print("\t", vmFamily, " + ", region, ":\n\t\t", percentage, "% (", gb, " of ", max, ")\n")
		}
	}
	if exceeded {
		log.Fatalln("UH OH")
	}

}
