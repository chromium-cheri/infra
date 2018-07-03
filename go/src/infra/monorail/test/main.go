package main

import (
	"context"
	"fmt"
	"infra/monorail"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

func main() {
	ctx := context.Background()
	authDefaults := chromeinfra.DefaultAuthOptions()

	client, err := auth.NewAuthenticator(ctx, auth.OptionalLogin, authDefaults).Client()
	if err != nil {
		return
	}
	fmt.Printf("Got client!\n")
	c := monorail.NewEndpointsClient(client,
		"https://monorail-prod.appspot.com/_ah/api/monorail/v1")
	r, err := c.ListComments(ctx, &monorail.ListCommentsRequest{Issue: &monorail.IssueRef{IssueId: 859707, ProjectId: "chromium"}})
	if err != nil {
		fmt.Printf("error %s\n", err)
	} else {
		fmt.Printf("Result: %v\n", r.Items[3])
	}
}
