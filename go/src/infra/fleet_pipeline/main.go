package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/cron"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"

	"go.chromium.org/infra/fleet_pipeline/config"
)

var (
	configDir               = flag.String("config-dir", "./configs", "The directory containing configuration files")
	schedulerProject        = flag.String("scheduler-project", "", "GCP project and location for Cloud Scheduler (default is the current project).")
	schedulerLocation       = flag.String("scheduler-location", "us-central1", "GCP location for Cloud Scheduler.")
	schedulerServiceAccount = flag.String("scheduler-service-account", "", "the service account used by the Cloud Scheduler")
	targetURL               = flag.String("target-url", "", "target URL of the Cloud Run to trigger")
	devDrivers              = flag.Bool("use-dev-drivers", false, "always use the dev instance of drivers")
	local                   = flag.Bool("dev", false, "in local dev env")
)

func main() {
	modules := []module.Module{
		cron.NewModuleFromFlags(),
	}

	server.Main(nil, modules, func(srv *server.Server) error {
		schedulerCfg := &SchedulerConfig{
			projectID:      *schedulerProject,
			locationID:     *schedulerLocation,
			targetURL:      *targetURL,
			serviceAccount: *schedulerServiceAccount,
		}
		if err := schedulerCfg.Must(srv.Context); err != nil {
			return fmt.Errorf("scheduler config not complete: %s", err)
		}
		if !*local {
			if err := updateSchedulerHandler(srv.Context, *configDir, schedulerCfg); err != nil {
				return fmt.Errorf("update scheduler failed: %w", err)
			}
		}

		srv.Routes.POST("/exec-pipeline", nil, func(c *router.Context) {
			execPipelineHandler(srv.Context, c.Writer, c.Request, *devDrivers)
		})

		cron.RegisterHandler("update-scheduler", func(ctx context.Context) error {
			return updateSchedulerHandler(ctx, *configDir, schedulerCfg)
		})

		return nil
	})
}

func ctxWithRequest(ctx context.Context, request *http.Request) context.Context {
	newCtx, cancel := context.WithCancel(ctx)
	go func() {
		select {
		case <-ctx.Done():
			log.Printf("main context closed")
		case <-request.Context().Done():
			log.Print("request context closed")
		}
		cancel()
	}()
	return newCtx
}

// handles the /exec endpoint.
func execPipelineHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, devDrivers bool) {
	// Read the request body.
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error reading request body: %v", err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Unmarshal the JSON data into the Pipeline struct.
	pipeline := &config.Pipeline{}
	err = protojson.Unmarshal(body, pipeline)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error unmarshalling JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Log the received configuration.
	log.Printf("Received pipeline %q (owned by %v)", pipeline.GetName(), pipeline.GetOwner())

	// Execute the pipeline.
	result, err := execPipeline(ctx, pipeline, devDrivers)
	if err != nil {
		// executePipeline already logs the error, so we just return it.
		http.Error(w, fmt.Sprintf("Pipeline execution %q (owned by %v) failed: %v", pipeline.GetName(), pipeline.GetOwner(), err), http.StatusInternalServerError)
		return
	}

	// Marshal the result to JSON.
	responseJSON, err := json.Marshal(result)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error marshalling JSON response: %v", err), http.StatusInternalServerError)
		return
	}

	// Set the content type and write the response.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(responseJSON)
}

// updateSchedulerHandler handles the /update-scheduler endpoint.
func updateSchedulerHandler(ctx context.Context, configDir string, config *SchedulerConfig) error {
	if err := loadConfigsAndUpdateSchedulers(ctx, configDir, config); err != nil {
		return fmt.Errorf("Error updating scheduler: %v", err)
	}
	return nil
}

// execPipeline executes a pipeline based on the provided configuration.
func execPipeline(ctx context.Context, pipeline *config.Pipeline, devDrivers bool) (map[string]interface{}, error) {
	// Log the configuration.
	log.Printf("Executing pipeline with configuration: %+v\n", pipeline)

	// Simulate pipeline execution based on configuration (replace with your actual logic).
	if pipeline.GetName() != "" && pipeline.GetOwner() != nil {
		log.Printf("Pipeline %q: owned by %v", pipeline.GetName(), pipeline.GetOwner())
	}

	payload, err := createPipeline(ctx, pipeline, devDrivers)
	if err != nil {
		result := map[string]interface{}{
			"status":  "failed",
			"message": fmt.Sprintf("Pipeline %q executed failed: %s", pipeline.GetName(), err),
		}
		log.Printf("Pipeline %q failed: %v.", pipeline.GetName(), result)
		return result, nil
	}

	log.Printf("Pipeline %q done.", pipeline.GetName())
	details := ""
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		details = fmt.Sprintf("serialize payload to json failed: %s", err)
	}
	details = string(jsonPayload)
	result := map[string]interface{}{
		"status":  "success",
		"message": fmt.Sprintf("Pipeline %q executed successfully", pipeline.GetName()),
		"details": details,
	}
	return result, nil
}

// startUpdateSchedulerJob starts a background job that calls updateScheduler every 10 minutes.
// It exits the loop when the input context is done.
func startUpdateSchedulerJob(ctx context.Context, configDir string, schedulerCfg *SchedulerConfig) {
	err := loadConfigsAndUpdateSchedulers(ctx, configDir, schedulerCfg)
	if err != nil {
		log.Printf("Error updating scheduler: %v\n", err)
		return
	}

	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop() // Ensure the ticker is stopped when the function exits.

	for {
		select {
		case <-ticker.C:
			// Call updateScheduler and handle any error.
			err := loadConfigsAndUpdateSchedulers(ctx, configDir, schedulerCfg)
			if err != nil {
				log.Printf("Error updating scheduler: %v\n", err)
				return
			}
		case <-ctx.Done():
			// Context is cancelled, exit the loop.
			log.Println("Update Scheduler job stopped.")
			return
		}
	}
}
