package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"strings"

	"cloud.google.com/go/compute/metadata"
	scheduler "cloud.google.com/go/scheduler/apiv1"
	schedulerpb "cloud.google.com/go/scheduler/apiv1/schedulerpb"
	config "go.chromium.org/infra/fleet_pipeline/config" // Import the config package
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"                  // Import grpc codes
	"google.golang.org/grpc/status"                 // Import grpc status
	"google.golang.org/protobuf/encoding/protojson" // Import protojson
)

// Data needed to create a cloud scheduler job
type SchedulerConfig struct {
	projectID      string
	locationID     string
	targetURL      string
	serviceAccount string
}

func (c *SchedulerConfig) Must(ctx context.Context) error {
	if c.serviceAccount == "" {
		return fmt.Errorf("service account is must to set")
	}
	if c.locationID == "" {
		return fmt.Errorf("location id is must to set")
	}
	if c.targetURL == "" {
		return fmt.Errorf("target URL is must to set")
	}
	if c.projectID != "" {
		return nil
	}
	projectID, err := metadata.ProjectIDWithContext(ctx)
	if err != nil {
		return fmt.Errorf("Init scheduler config: Error getting GCP Project ID from metadata: %s", err)
	}
	c.projectID = projectID
	return nil
}

func (c *SchedulerConfig) GetParent() string {
	return fmt.Sprintf("projects/%s/locations/%s", c.projectID, c.locationID)
}

func (c *SchedulerConfig) GetJobName(job string) string {
	return fmt.Sprintf("%s/jobs/%s", c.GetParent(), job)
}

// manageSchedulerJobs creates or updates Cloud Scheduler jobs based on the provided pipelines,
// and deletes any existing jobs that are no longer needed.
func manageSchedulerJobs(ctx context.Context, client *scheduler.CloudSchedulerClient, schedulerCfg *SchedulerConfig, pipelines []*config.Pipeline) error {
	// List existing jobs.
	existingJobs, err := listSchedulerJobs(ctx, client, schedulerCfg.GetParent())
	if err != nil {
		return fmt.Errorf("manageSchedulerJobs: failed to list Cloud Scheduler jobs: %w", err)
	}
	log.Printf("Found %d existing Cloud Scheduler jobs controlled by fleet-pipeline.\n", len(existingJobs))

	// Create a map of job IDs for the new pipelines.
	newJobIDs := make(map[string]bool)
	for _, pipeline := range pipelines {
		jobID, err := generateJobID(pipeline)
		if err != nil {
			return fmt.Errorf("manageSchedulerJobs: failed to generate job ID for pipeline %s: %v", pipeline.Name, err)
		}
		newJobIDs[jobID] = true
	}

	// Create or update Cloud Scheduler jobs for each pipeline.
	for _, pipeline := range pipelines {
		job, err := createOrUpdateSchedulerJob(ctx, client, schedulerCfg, pipeline)
		if err != nil {
			return fmt.Errorf("manageSchedulerJobs: failed to create or update Cloud Scheduler job for pipeline %s: %v", pipeline.Name, err)
		}
		log.Printf("Successfully created or updated Cloud Scheduler job: %s for pipeline %s\n", job.GetName(), pipeline.Name)
	}

	// Delete old jobs.
	jobsToDelete := []*schedulerpb.Job{}
	for _, existingJob := range existingJobs {
		jobID := strings.Split(existingJob.GetName(), "/")[5] // Extract job ID from full name.
		if !newJobIDs[jobID] {
			jobsToDelete = append(jobsToDelete, existingJob)
		}
	}

	log.Printf("Deleting %d old Cloud Scheduler jobs.\n", len(jobsToDelete))
	for _, jobToDelete := range jobsToDelete {
		err := deleteSchedulerJob(ctx, client, jobToDelete.GetName())
		if err != nil {
			return fmt.Errorf("manageSchedulerJobs: failed to delete Cloud Scheduler job %s: %w", jobToDelete.GetName(), err)
		}
	}

	log.Println("Successfully created or updated Cloud Scheduler jobs and deleted old ones.")
	return nil
}

// createOrUpdateSchedulerJob creates or updates a Cloud Scheduler job to invoke an HTTP endpoint with a POST request and JSON data.
// The job ID is derived from the SHA256 hash of the serialized JSON.
func createOrUpdateSchedulerJob(ctx context.Context, client *scheduler.CloudSchedulerClient, schedulerCfg *SchedulerConfig, pipeline *config.Pipeline) (*schedulerpb.Job, error) {

	jobID, err := generateJobID(pipeline)
	if err != nil {
		return nil, fmt.Errorf("createOrUpdateSchedulerJob: %w", err)
	}

	jsonBytes, err := protojson.Marshal(pipeline)
	if err != nil {
		return nil, fmt.Errorf("createOrUpdateSchedulerJob: error marshaling pipeline struct to JSON: %w", err)
	}

	job := &schedulerpb.Job{
		Name:     schedulerCfg.GetJobName(jobID),
		Schedule: pipeline.GetCronSchedule(),
		TimeZone: "UTC",
		Target: &schedulerpb.Job_HttpTarget{
			HttpTarget: &schedulerpb.HttpTarget{
				Uri:        schedulerCfg.targetURL,
				HttpMethod: schedulerpb.HttpMethod_POST,
				Body:       jsonBytes,
				Headers: map[string]string{
					"Content-Type": "application/json",
				},
				AuthorizationHeader: &schedulerpb.HttpTarget_OidcToken{
					OidcToken: &schedulerpb.OidcToken{ServiceAccountEmail: schedulerCfg.serviceAccount},
				},
			},
		},
		State: schedulerpb.Job_ENABLED,
		// Label: map[string]string{"controlled-by": "fleet-pipeline"},
	}

	return createOrUpdateJob(ctx, client, schedulerCfg, job)
}

// createOrUpdateJob performs the core logic of creating or updating the Cloud Scheduler job.
func createOrUpdateJob(ctx context.Context, client *scheduler.CloudSchedulerClient, schedulerCfg *SchedulerConfig, job *schedulerpb.Job) (*schedulerpb.Job, error) {
	getReq := &schedulerpb.GetJobRequest{
		Name: job.GetName(),
	}
	_, err := client.GetJob(ctx, getReq)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			createReq := &schedulerpb.CreateJobRequest{
				Parent: schedulerCfg.GetParent(),
				Job:    job,
			}
			createdJob, err := client.CreateJob(ctx, createReq)
			if err != nil {
				return nil, fmt.Errorf("createOrUpdateJob: error creating Cloud Scheduler job: %w", err)
			}
			return createdJob, nil
		}
		return nil, fmt.Errorf("createOrUpdateJob: error getting Cloud Scheduler job: %w", err)
	}

	updateReq := &schedulerpb.UpdateJobRequest{
		Job: job,
	}
	updatedJob, err := client.UpdateJob(ctx, updateReq)
	if err != nil {
		return nil, fmt.Errorf("createOrUpdateJob: error updating Cloud Scheduler job: %w", err)
	}
	return updatedJob, nil
}

// generateJobID generates a unique job ID from the pipeline configuration.
func generateJobID(pipeline *config.Pipeline) (string, error) {
	jsonBytes, err := protojson.Marshal(pipeline)
	if err != nil {
		return "", fmt.Errorf("generateJobID: error marshaling pipeline struct to JSON: %w", err)
	}
	hash := md5.Sum(jsonBytes)
	return fmt.Sprintf("pipeline-scheduler-%s", hex.EncodeToString(hash[:])), nil
}

// newSchedulerClient creates a new Cloud Scheduler client.
func newSchedulerClient(ctx context.Context) (*scheduler.CloudSchedulerClient, error) {
	client, err := scheduler.NewCloudSchedulerClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("newSchedulerClient: error creating Cloud Scheduler client: %w", err)
	}
	return client, nil
}

// listSchedulerJobs lists all Cloud Scheduler jobs in the given location that are controlled by fleet-pipeline.
func listSchedulerJobs(ctx context.Context, client *scheduler.CloudSchedulerClient, parent string) ([]*schedulerpb.Job, error) {
	req := &schedulerpb.ListJobsRequest{
		Parent: parent,
	}
	var jobs []*schedulerpb.Job
	it := client.ListJobs(ctx, req)
	for {
		job, err := it.Next()
		if err == io.EOF || err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("listSchedulerJobs: error listing Cloud Scheduler jobs: %w", err)
		}
		jobID := strings.Split(job.GetName(), "/")[5] // Extract job ID from full name.
		if !strings.HasPrefix(jobID, "pipeline-scheduler-"){
			continue
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

// deleteSchedulerJob deletes a Cloud Scheduler job.
func deleteSchedulerJob(ctx context.Context, client *scheduler.CloudSchedulerClient, jobName string) error {
	req := &schedulerpb.DeleteJobRequest{
		Name: jobName,
	}
	err := client.DeleteJob(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			log.Printf("Job %s not found, skipping deletion.\n", jobName)
			return nil // job not found is not an error in this case.
		}
		return fmt.Errorf("deleteSchedulerJob: error deleting Cloud Scheduler job %s: %w", jobName, err)
	}
	log.Printf("Deleted Cloud Scheduler job: %s\n", jobName)
	return nil
}
