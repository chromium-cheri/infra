package nlytesyncer

// TODO: move it to configs because it is expected to be configured on env level.
// TODO: kill switch flag in config for cron or functionality as we do not want to enable it on prod, only on dev for now.
const (
	nlyteAPIBaseURL  = "https://nlyte-dev.corp.google.com/nlyte"
	nlyteURLTemplate = nlyteAPIBaseURL + "/integration/api/odata"
)
