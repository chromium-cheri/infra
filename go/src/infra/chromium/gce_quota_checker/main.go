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

	compute "cloud.google.com/go/compute/apiv1"
	"cloud.google.com/go/compute/apiv1/computepb"
	monitoring "cloud.google.com/go/monitoring/apiv3/v2"
	"cloud.google.com/go/monitoring/apiv3/v2/monitoringpb"
	"google.golang.org/api/iterator"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/types/known/timestamppb"
	//"google.golang.org/genproto/googleapis/type/dayofweek"

	gceproviderpb "go.chromium.org/luci/gce/api/config/v1"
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

type scheduledChanges struct {
	// multiplier == how much quota is consumed by a single instance. eg:
	// For per-instance quotas this will be "1".
	// For CPU quotas, this will be the number of CPUs in the prefix's
	//  machine-type.
	multiplier int64
	changes    []*gceproviderpb.Schedule
	prefix     string
}

type quotaVals struct {
	max  int64
	used int64
	desc string
	// New stuff
	constantUse      int64
	prefixToSchedule map[string]*scheduledChanges
	cachedMax        int64
}

func newQuotaVals(max int64, desc string) *quotaVals {
	return &quotaVals{
		max:              max,
		desc:             desc,
		prefixToSchedule: make(map[string]*scheduledChanges),
	}
}

func (q quotaVals) GetUsagePercent() float64 {
	q.FindMax()
	return 100 * float64(q.used) / float64(q.max)
}

func (q quotaVals) GetDescPretty() string {
	return fmt.Sprintf("%s at %.2f%% (%d of %d)", q.desc, q.GetUsagePercent(), q.used, q.max)
}

func (q quotaVals) AddSchedule(prefix string, multiplier int64, changes []*gceproviderpb.Schedule) {
	if len(changes) == 0 {
		return
	}
	q.prefixToSchedule[prefix] = &scheduledChanges{
		multiplier: multiplier,
		changes:    changes,
		prefix:     prefix,
	}
}

func toTime(s *gceproviderpb.Schedule) time.Time {
	timeParts := strings.SplitN(s.Start.Time, ":", 2)
	hr, _ := strconv.Atoi(timeParts[0])
	min, _ := strconv.Atoi(timeParts[1])
	loc, _ := time.LoadLocation(s.Start.GetLocation())
	// Bit of a hack, but re-use the Weekday's enum val as the day of the month.
	return time.Date(2000, 1, int(s.Start.Day.Number()), hr, min, 0, 0, loc)

}
func compareTimes(a *gceproviderpb.Schedule, b *gceproviderpb.Schedule) int {
	// t<u == -1
	// t=u == 0
	// t>u == +1
	return toTime(a).Compare(toTime(b))
}

func (q quotaVals) FindMax() int64 {
	if q.cachedMax != 0 {
		return q.cachedMax
	}
	if len(q.prefixToSchedule) == 0 {
		return q.constantUse
	}
	// Step through the scheduled changes for this quota one change at a
	// time, starting from the earliest change in the week. At each new
	// change, push it onto the currentSchedules set and remove old elements
	// as needed so that it represents the set of all scheduled changes
	// for that moment in time. And at each step, record what the max
	// deployment is.
	currentSchedules := make(map[*gceproviderpb.Schedule]bool)
	for true {
		var earliestChange *gceproviderpb.Schedule
		var earliestPrefix string
		for prefix, sched := range q.prefixToSchedule {
			if len(sched.changes) == 0 {
				continue
			}
			if earliestChange == nil {
				earliestChange = sched.changes[0]
				earliestPrefix = prefix
				continue
			}
			if compareTimes(earliestChange, sched.changes[0]) < 0 {
				earliestChange = sched.changes[0]
				earliestPrefix = prefix
			}
		}
		log.Println("for quota ", q.desc, earliestPrefix, earliestChange)
		currentSchedules[earliestChange] = true
		break
	}
	return 1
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

func parseFlags() (string, float64, bool, []string) {
	gcpProject := flag.String("project", "google.com:chromecompute", "ID of the project to get quota for.")
	isVerbose := flag.Bool("verbose", false, "Prints full quota usage.")
	cutoffPercent := flag.Float64("cutoff-percent", 100.0, "Percentage of a quota's consumption to fail on.")
	flag.Usage = func() {
		fmt.Printf("%v\n", USAGE)
		os.Exit(1)
	}
	flag.Parse()
	paths := flag.Args()
	if len(paths) == 0 || *cutoffPercent < 0.0 || *cutoffPercent > 100.0 {
		flag.Usage()
	}
	return *gcpProject, *cutoffPercent, *isVerbose, paths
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

func loadCfg(cfgPath string) *gceproviderpb.Configs {
	in, err := os.ReadFile(cfgPath)
	if err != nil {
		log.Fatalln("Error reading cfg file:", err)
	}
	configs := &gceproviderpb.Configs{}
	opts := prototext.UnmarshalOptions{
		DiscardUnknown: true,
	}
	if err := opts.Unmarshal(in, configs); err != nil {
		log.Fatalln("Failed to parse gce config:", err)
	}
	return configs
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

// getFamilyAndCoresFromType returns the family (eg: "e2" or "n1") and the
// core count of the machine type.
func getFamilyAndCoresFromType(machineType string) (string, int64) {
	// FIXME: Expand this as new machine types are encountered?
	if machineType == "g1-small" {
		return "g1", 1
	} else if machineType == "e2-medium" {
		return "e2", 2
	}
	// Regex matches e.g. "n1-standard-8" and pulls out "n1" as the family
	// and "8" as the core count.
	machineTypeRe := regexp.MustCompile(`^([^-]+)-[^-]+-(\d+)$`)
	matches := machineTypeRe.FindStringSubmatch(machineType)
	if len(matches) != 3 {
		log.Fatalln("Unknown machine type: ", machineType)
	}
	cores, err := strconv.Atoi(matches[2])
	if err != nil {
		log.Fatalln("Unknown core count in machine type: ", machineType)
	}
	return matches[1], int64(cores)
}

// getDiskStats returns the amount (HDD, remote SSD, local SSD) in GB that the
// disk will take-up.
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
	// If no type is specified, safe to assume it's HDD.
	return disk.Size, 0, 0
}

func getRegionQuotas(ctx context.Context, project string) (map[string]*regionQuotas, []string) {
	// Get regions and their quotas. Simply calling ListRegion will get
	// a variety of quota info for each region, which includes most of
	// what we care about.
	var regionNames []string
	quotasPerRegion := make(map[string]*regionQuotas)
	c, err := compute.NewRegionsRESTClient(ctx)
	if err != nil {
		log.Fatalln("Error init'ing gcloud client:", err)
	}
	defer func() {
		if err = c.Close(); err != nil {
			log.Fatalln(err)
		}
	}()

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
		region := *resp.Name
		for _, quota := range resp.Quotas {
			switch *quota.Metric {
			case "N2_CPUS":
				quotas.n2CpusQuota = *newQuotaVals(int64(*quota.Limit), "N2 CPUs in "+region)
			case "CPUS":
				quotas.cpusQuota = *newQuotaVals(int64(*quota.Limit), "CPUs in "+region)
			case "IN_USE_ADDRESSES":
				quotas.ipsQuota = *newQuotaVals(int64(*quota.Limit), "IPs in "+region)
			case "INSTANCES":
				quotas.instancesQuota = *newQuotaVals(int64(*quota.Limit), "Instances in "+region)
			case "DISKS_TOTAL_GB":
				quotas.hddQuota = *newQuotaVals(int64(*quota.Limit), "HDD in "+region)
			case "SSD_TOTAL_GB":
				quotas.remoteSSDQuota = *newQuotaVals(int64(*quota.Limit), "Remote SSDs in "+region)
			}
		}
		quotasPerRegion[region] = &quotas
		regionNames = append(regionNames, region)
	}
	return quotasPerRegion, regionNames
}

func getLocalSSDQuotas(ctx context.Context, project string, quotasPerRegion map[string]*regionQuotas) {
	// Get local-SSD per region per vm-family quotas. Need to query a quota
	// metric for this. Note: we query the "limit" here and then calculate
	// the expected "usage" later on by reading gce-provider vms.cfg files.
	client, err := monitoring.NewMetricClient(ctx)
	if err != nil {
		log.Fatalln(err)
	}
	defer func() {
		if err = client.Close(); err != nil {
			log.Fatalln(err)
		}
	}()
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
		regionQuota.localSSDPerFamilyQuota[machineFamily] = newQuotaVals(timeSeriesResp.Points[0].Value.GetInt64Value(), "Local SSDs for "+machineFamily+" in "+region)
	}
}

func getNetworkQuotas(ctx context.Context, project string) map[string]*quotaVals {
	// Get the number of instances per network. Also need to query a quota
	// metric for this.
	client, err := monitoring.NewMetricClient(ctx)
	if err != nil {
		log.Fatalln(err)
	}
	defer func() {
		if err = client.Close(); err != nil {
			log.Fatalln(err)
		}
	}()
	quotasPerNetwork := make(map[string]*quotaVals)
	timeSeriesIterator := queryTimeSeriesQuota(ctx, client, "instances_per_vpc_network/limit", project)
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
		quotasPerNetwork[networkName] = newQuotaVals(timeSeriesResp.Points[0].Value.GetInt64Value(), "Instances in network "+networkName)
	}
	return quotasPerNetwork
}

func parseCfgFiles(project string, cfgPaths []string, regionNames []string, quotasPerRegion map[string]*regionQuotas, quotasPerNetwork map[string]*quotaVals) {
	// Read vms.cfg. The 'configs' slice is used to flatten all configs
	// across all possible cfg files.
	var configs []*gceproviderpb.Config
	for _, cfgPath := range cfgPaths {
		thisConfig := loadCfg(cfgPath)
		configs = append(configs, thisConfig.Vms...)
	}

	// Parse vms.cfg
	for _, config := range configs {
		if config.Attributes.Project != project {
			continue
		}
		region := zoneToRegion(config.Attributes.Zone, regionNames)

		// TESTING
		if len(config.Amount.Change) > 0 {
			var prevStart *time.Time
			for _, s := range config.Amount.Change {
				now := time.Time{}
				timeParts := strings.SplitN(s.Start.Time, ":", 2)
				hr, _ := strconv.Atoi(timeParts[0])
				min, _ := strconv.Atoi(timeParts[1])
				loc, _ := time.LoadLocation(s.Start.GetLocation())
				// Bit of a hack, but re-use the Weekday's enum val as the day of the month.
				start := time.Date(now.Year(), now.Month(), int(s.Start.Day.Number()), hr, min, 0, 0, loc)
				if prevStart != nil && prevStart.Compare(start) > 0 {
					log.Fatalln("Schedule of changes for the following prefix is out of order: ", config.Prefix)
				}
				prevStart = &start
			}
		}

		// Get max num instances
		maxInstances := config.Amount.Max
		for _, scheduledChange := range config.Amount.Change {
			if scheduledChange.Max > maxInstances {
				maxInstances = scheduledChange.Max
			}
		}
		quotasPerRegion[region].instancesQuota.used += int64(maxInstances)
		quotasPerRegion[region].instancesQuota.AddSchedule(config.Prefix, 1, config.Amount.Change)

		// Get network
		if len(config.Attributes.NetworkInterface) != 1 || config.Attributes.NetworkInterface[0].Network == "" {
			log.Fatalln("Unknown network config on ", config.Prefix)
		}
		network := config.Attributes.NetworkInterface[0].Network
		network, _ = strings.CutPrefix(network, "global/networks/")
		quotasPerNetwork[network].used += int64(maxInstances)
		quotasPerNetwork[network].AddSchedule(config.Prefix, 1, config.Amount.Change)

		// Get IP address
		if len(config.Attributes.NetworkInterface[0].AccessConfig) > 1 {
			log.Fatalln("Unknown access config on ", config.Prefix)
		} else if len(config.Attributes.NetworkInterface[0].AccessConfig) == 1 {
			quotasPerRegion[region].ipsQuota.used += int64(maxInstances)
			quotasPerRegion[region].ipsQuota.AddSchedule(config.Prefix, 1, config.Amount.Change)
		}

		// Get core count
		parts := strings.Split(config.Attributes.MachineType, "/")
		mt := parts[len(parts)-1]
		family, cores := getFamilyAndCoresFromType(mt)
		maxCores := int64(maxInstances) * cores
		if family == "n2" {
			quotasPerRegion[region].n2CpusQuota.used += maxCores
			quotasPerRegion[region].n2CpusQuota.AddSchedule(config.Prefix, cores, config.Amount.Change)
		} else {
			quotasPerRegion[region].cpusQuota.used += maxCores
			quotasPerRegion[region].cpusQuota.AddSchedule(config.Prefix, cores, config.Amount.Change)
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
		quotasPerRegion[region].hddQuota.AddSchedule(config.Prefix, totalHDD, config.Amount.Change)
		quotasPerRegion[region].remoteSSDQuota.used += int64(maxInstances) * totalRemoteSSD
		quotasPerRegion[region].remoteSSDQuota.AddSchedule(config.Prefix, totalRemoteSSD, config.Amount.Change)
		// Not all regions/machine types have local SSD quota. So
		// quotasPerRegion[region].localSSDPerFamilyQuota[family] might
		// not have an entry initialized if there's no deployment of
		// local SSDs for that region + family combo.
		if totalLocalSSD > 0 {
			quotasPerRegion[region].localSSDPerFamilyQuota[family].used += int64(maxInstances) * totalLocalSSD
			quotasPerRegion[region].localSSDPerFamilyQuota[family].AddSchedule(config.Prefix, totalLocalSSD, config.Amount.Change)
		}
	}
}

func findQuotaErrors(quotasPerRegion map[string]*regionQuotas, quotasPerNetwork map[string]*quotaVals, cutoffPercent float64, isVerbose bool) []string {
	var quotaErrors []string
	// Flatten all quotas into a single slice for easier iterating.
	var allQuotas []quotaVals
	for _, quota := range quotasPerNetwork {
		allQuotas = append(allQuotas, *quota)
	}
	for _, quotas := range quotasPerRegion {
		allQuotas = append(
			allQuotas,
			quotas.instancesQuota,
			quotas.ipsQuota,
			quotas.cpusQuota,
			quotas.n2CpusQuota,
			quotas.hddQuota,
			quotas.remoteSSDQuota,
		)
		for _, quota := range quotas.localSSDPerFamilyQuota {
			allQuotas = append(allQuotas, *quota)
		}
	}
	for _, quota := range allQuotas {
		percent := quota.GetUsagePercent()
		desc := quota.GetDescPretty()
		if percent > cutoffPercent {
			quotaErrors = append(quotaErrors, desc)
		}
		// We're tracking quotas with zero usage (eg: CPUs in obscure
		// EMEA regions). So filter them out by only printing quotas
		// with some usage.
		if isVerbose && percent > 0 {
			fmt.Println(desc)
		}
	}
	return quotaErrors
}

func main() {
	ctx := context.Background()
	project, cutoffPercent, isVerbose, cfgPaths := parseFlags()

	// Query GCE for all relevant quotas for the project.
	quotasPerRegion, regionNames := getRegionQuotas(ctx, project)
	getLocalSSDQuotas(ctx, project, quotasPerRegion)
	quotasPerNetwork := getNetworkQuotas(ctx, project)

	// Parse vms.cfgs and determine max quota usage for all deployments for
	// the oroject.
	parseCfgFiles(project, cfgPaths, regionNames, quotasPerRegion, quotasPerNetwork)

	// Find where used > max for all quotas.
	quotaErrors := findQuotaErrors(quotasPerRegion, quotasPerNetwork, cutoffPercent, isVerbose)
	if len(quotaErrors) > 0 {
		if isVerbose {
			fmt.Println()
		}
		fmt.Fprintf(os.Stderr, "UH OH! One more quotas at or above %.2f\n", cutoffPercent)
		for _, quotaError := range quotaErrors {
			fmt.Fprintln(os.Stderr, quotaError)
		}
		os.Exit(1)
	}
}
