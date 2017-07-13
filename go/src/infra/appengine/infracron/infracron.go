package infracron

import (
	"net/http"

	"golang.org/x/net/context"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/dataflow/v1b3"
	"google.golang.org/appengine"
	"google.golang.org/appengine/log"
)

const dataflowEventsTemplatesPath = "gs://dataflow-chrome-infra-events/templates"
const eventsProject = "chrome-infra-events"

func init() {
	http.HandleFunc("/dataflow/cq_attempts", cqAttempts)
}

func dataflowJobCreate(ctx context.Context, project string, cjftr *dataflow.CreateJobFromTemplateRequest) *dataflow.ProjectsTemplatesCreateCall {
	ts := google.AppEngineTokenSource(ctx, dataflow.CloudPlatformScope)
	c := oauth2.NewClient(ctx, ts)

	svc, err := dataflow.New(c)
	if err != nil {
		log.Errorf(ctx, err.Error())
		return nil
	}

	pts := dataflow.NewProjectsTemplatesService(svc)
	return pts.Create(project, cjftr)
}

func cqAttempts(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	templateName := "cq_attempts"
	cjftr := dataflow.CreateJobFromTemplateRequest{
		JobName: templateName,
		GcsPath: dataflowEventsTemplatesPath + "/" + templateName,
	}
	job := dataflowJobCreate(ctx, eventsProject, &cjftr)

	_, err := job.Do()
	if err != nil {
		log.Errorf(ctx, err.Error())
		return
	}
}
