package bugs

import (
	"fmt"
	"infra/monorail"
	"net/http"
)

func NewClient(httpClient *http.Client, hostname string) monorail.MonorailClient {
	return monorail.NewEndpointsClient(
		httpClient,
		fmt.Sprintf("https://%s/_ah/api/monorail/v1", hostname),
	)
}
