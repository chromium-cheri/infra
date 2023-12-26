// Copyright 2023 The Chromium Authors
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

	gceproviderpb "go.chromium.org/luci/gce/api/config/v1"
	"google.golang.org/protobuf/encoding/prototext"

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

type quotaVals struct {
	max  int64
	used int64
}

func (q quotaVals) GetUsagePercent() float64 {
	return 100 * float64(q.used) / float64(q.max)
}

type regionQuotas struct {
	// One-per instance quotas
	instancesQuota quotaVals
	ipsQuota       quotaVals

	// CPUs
	cpusQuota   quotaVals
	n2CpusQuota quotaVals

	// Disk
	hddQuota       quotaVals
	remoteSSDQuota quotaVals
	// GCE tracks this one across both region and VM family (n1, e2, etc).
	localSSDPerFamilyQuota map[string]*quotaVals
}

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

func queryTimeSeriesQuota(ctx context.Context, client *monitoring.MetricClient, quotaName string, project string) *monitoring.TimeSeriesIterator {
	// Get all points in the metric in the past 1 day. Some of the metrics
	// don't seem to get updated very often, so need a big window.
	startTime := time.Now().UTC().Add(time.Hour * -24)
	endTime := time.Now().UTC()
	monitoringRequest := &monitoringpb.ListTimeSeriesRequest{
		Name:   "projects/" + project,
		Filter: fmt.Sprintf(`metric.type = "compute.googleapis.com/quota/%s"`, quotaName),
		Interval: &monitoringpb.TimeInterval{
			StartTime: &timestamppb.Timestamp{
				Seconds: startTime.Unix(),
			},
			EndTime: &timestamppb.Timestamp{
				Seconds: endTime.Unix(),
			},
		},
	}
	return client.ListTimeSeries(ctx, monitoringRequest)
}

func loadCfg(cfgPath string, configs *gceproviderpb.Configs) {
	in, err := os.ReadFile(cfgPath)
	if err != nil {
		log.Fatalln("Error reading cfg file:", err)
	}
	opts := prototext.UnmarshalOptions{
		DiscardUnknown: true,
	}
	if err := opts.Unmarshal(in, configs); err != nil {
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
func getFamilyAndCoresFromType(machineType string) (string, int64) {
	// FIXME: Expand this as new machine types are encountered?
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
	return string(matches[1]), int64(cores)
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

	var regionNames []string
	quotasPerRegion := make(map[string]*regionQuotas)
	quotaPerNetwork := make(map[string]*quotaVals)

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
	it := c.List(ctx, req)
	for {
		resp, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Fatalln("Error listing regions:", err)
		}
		quotas := regionQuotas{localSSDPerFamilyQuota: make(map[string]*quotaVals)}
		for _, quota := range resp.Quotas {
			switch *quota.Metric {
			case "N2_CPUS":
				quotas.n2CpusQuota = quotaVals{max: int64(*quota.Limit)}
			case "CPUS":
				quotas.cpusQuota = quotaVals{max: int64(*quota.Limit)}
			case "IN_USE_ADDRESSES":
				quotas.ipsQuota = quotaVals{max: int64(*quota.Limit)}
			case "INSTANCES":
				quotas.instancesQuota = quotaVals{max: int64(*quota.Limit)}
			case "DISKS_TOTAL_GB":
				quotas.hddQuota = quotaVals{max: int64(*quota.Limit)}
			case "SSD_TOTAL_GB":
				quotas.remoteSSDQuota = quotaVals{max: int64(*quota.Limit)}
			}
		}
		quotasPerRegion[*resp.Name] = &quotas
		regionNames = append(regionNames, *resp.Name)
	}

	// Get local-SSD per region per vm-family quotas. Need to query a quota
	// metric for this. Note: we query the "limit" here and then calculate
	// the expected "usage" later on by reading gce-provider vms.cfg files.
	client, err := monitoring.NewMetricClient(ctx)
	if err != nil {
		log.Fatalln(err)
	}
	defer client.Close()
	timeSeriesIterator := queryTimeSeriesQuota(ctx, client, "local_ssd_total_storage_per_vm_family/limit", project)
	for {
		timeSeriesResp, err := timeSeriesIterator.Next()
		if err == iterator.Done {
			break
		} else if err != nil {
			log.Fatalln(err)
		}
		var machineFamily string
		var region string
		if value, ok := timeSeriesResp.Metric.Labels["vm_family"]; ok {
			machineFamily = strings.ToLower(value)
		}
		if value, ok := timeSeriesResp.Resource.Labels["location"]; ok {
			region = value
		}
		regionQuota, ok := quotasPerRegion[region]
		if !ok {
			continue
		}
		// Points[0] should correspond to the most recent value for the
		// quota, useful in case the quota limit gets bumped for the
		// project.
		regionQuota.localSSDPerFamilyQuota[machineFamily] = &quotaVals{max: timeSeriesResp.Points[0].Value.GetInt64Value()}
	}

	// Get the number of instances per network. Also need to query a quota
	// metric for this.
	timeSeriesIterator = queryTimeSeriesQuota(ctx, client, "instances_per_vpc_network/limit", project)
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
			// Need to map network ID to network name since GCE's
			// monitoring API uses the former while gce-provider
			// uses the latter.
			// FIXME: Get this mapping by querying the project?
			if labelKey == "network_id" {
				switch labelVal {
				case "655963314494161580":
					networkName = "c10"
				case "2688805488330601365":
					networkName = "c4"
				case "13012605346896030474":
					networkName = "default"
				case "2893051718470468954":
					networkName = "crbug1320004-test-network"
				default:
					log.Fatalln("Unknown network id: ", labelVal)
				}
				break
			}
		}
		quotaPerNetwork[networkName] = &quotaVals{max: timeSeriesResp.Points[0].Value.GetInt64Value()}
	}

	// Load vms.cfg files
	var configs []*gceproviderpb.Config
	for _, cfgPath := range cfgPaths {
		thisConfig := gceproviderpb.Configs{}
		loadCfg(cfgPath, &thisConfig)
		configs = append(configs, thisConfig.Vms...)
	}

	// Parse vms.cfg
	for _, config := range configs {
		if config.Attributes.Project != project {
			continue
		}
		region := zoneToRegion(config.Attributes.Zone, regionNames)

		// Get max num instances
		maxInstances := config.Amount.Max
		for _, scheduledChange := range config.Amount.Change {
			if scheduledChange.Max > maxInstances {
				maxInstances = scheduledChange.Max
			}
		}
		quotasPerRegion[region].instancesQuota.used += int64(maxInstances)

		// Get network
		if len(config.Attributes.NetworkInterface) != 1 || config.Attributes.NetworkInterface[0].Network == "" {
			log.Fatalln("Unknown network config on ", config.Prefix)
		}
		network := config.Attributes.NetworkInterface[0].Network
		network, _ = strings.CutPrefix(network, "global/networks/")
		quotaPerNetwork[network].used += int64(maxInstances)

		// Get IP address
		if len(config.Attributes.NetworkInterface[0].AccessConfig) > 1 {
			log.Fatalln("Unknown access config on ", config.Prefix)
		} else if len(config.Attributes.NetworkInterface[0].AccessConfig) == 1 {
			quotasPerRegion[region].ipsQuota.used += int64(maxInstances)
		}

		// Get core count
		parts := strings.Split(config.Attributes.MachineType, "/")
		mt := parts[len(parts)-1]
		family, cores := getFamilyAndCoresFromType(mt)
		maxCores := int64(maxInstances) * cores
		if family == "n2" {
			quotasPerRegion[region].n2CpusQuota.used += maxCores
		} else {
			quotasPerRegion[region].cpusQuota.used += maxCores
		}

		// Get disk info
		var totalHDD, totalRemoteSSD, totalLocalSSD int64
		for _, disk := range config.Attributes.Disk {
			hdd, remoteSSD, localSSD := getDiskStats(disk)
			totalHDD += hdd
			totalRemoteSSD += remoteSSD
			totalLocalSSD += localSSD
		}
		quotasPerRegion[region].hddQuota.used += int64(maxInstances) * totalHDD
		quotasPerRegion[region].remoteSSDQuota.used += int64(maxInstances) * totalRemoteSSD
		if totalLocalSSD > 0 {
			quotasPerRegion[region].localSSDPerFamilyQuota[family].used += int64(maxInstances) * totalLocalSSD
		}
	}

	// Compare usages vs quota.
	// FIXME: Make this prettier?
	cutoffPercent := 90.0 // FIXME: Make this a cmd-line arg?
	quotaErrors := make([]string, 0)
	for network, quota := range quotaPerNetwork {
		percent := quota.GetUsagePercent()
		if percent >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("Instances in network ", network, " at ", percent, "%"))
		}
		if isVerbose && percent > 0 {
			fmt.Print("Instances per network: ", network, ": ", percent, "% (", quota.used, " of ", quota.max, ")\n")
		}
	}
	for region, quotas := range quotasPerRegion {
		percent := quotas.instancesQuota.GetUsagePercent()
		if percent >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("Instances in ", region, " at ", percent, "%"))
		}
		if isVerbose && percent > 0 {
			fmt.Print("Instances per region: ", region, ": ", percent, "% (", quotas.instancesQuota.used, " of ", quotas.instancesQuota.max, ")\n")
		}

		percent = quotas.ipsQuota.GetUsagePercent()
		if percent >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("IPs in ", region, " at ", percent, "%"))
		}
		if isVerbose && percent > 0 {
			fmt.Print("IPs per region: ", region, ": ", percent, "% (", quotas.ipsQuota.used, " of ", quotas.ipsQuota.max, ")\n")
		}

		percent = quotas.cpusQuota.GetUsagePercent()
		if percent >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("CPUs in ", region, " at ", percent, "%"))
		}
		if isVerbose && percent > 0 {
			fmt.Print("CPUs per region: ", region, ": ", percent, "% (", quotas.cpusQuota.used, " of ", quotas.cpusQuota.max, ")\n")
		}

		percent = quotas.n2CpusQuota.GetUsagePercent()
		if percent >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("N2 CPUs in ", region, " at ", percent, "%"))
		}
		if isVerbose && percent > 0 {
			fmt.Print("N2 CPUs per region: ", region, ": ", percent, "% (", quotas.n2CpusQuota.used, " of ", quotas.n2CpusQuota.max, ")\n")
		}

		percent = quotas.hddQuota.GetUsagePercent()
		if percent >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("HDD in ", region, " at ", percent, "%"))
		}
		if isVerbose && percent > 0 {
			fmt.Print("HDD GB per region: ", region, ": ", percent, "% (", quotas.hddQuota.used, " of ", quotas.hddQuota.max, ")\n")
		}

		percent = quotas.remoteSSDQuota.GetUsagePercent()
		if percent >= cutoffPercent {
			quotaErrors = append(quotaErrors, fmt.Sprint("Remote SSDs in ", region, " at ", percent, "%"))
		}
		if isVerbose && percent > 0 {
			fmt.Print("Remote SSD GB per region: ", region, ": ", percent, "% (", quotas.remoteSSDQuota.used, " of ", quotas.remoteSSDQuota.max, ")\n")
		}

		for vmFamily, quota := range quotas.localSSDPerFamilyQuota {
			percent = quota.GetUsagePercent()
			if percent >= cutoffPercent {
				quotaErrors = append(quotaErrors, fmt.Sprint("Local SSDs for ", vmFamily, " in ", region, " at ", percent, "%"))
			}
			if isVerbose && percent > 0 {
				fmt.Print("Local SSD GB per region per vm_family: ", vmFamily, " + ", region, ": ", percent, "% (", quota.used, " of ", quota.max, ")\n")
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
