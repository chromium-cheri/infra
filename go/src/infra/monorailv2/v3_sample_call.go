package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"google.golang.org/api/idtoken"
)

const (
	base = "https://api-dot-monorail-dev.appspot.com/prpc/"
	aud  = "https://monorail-dev.appspot.com"
	// Download a service account certs JSON file.
	jsonCert = "service-account-key.json"
)

func makeCall(body []byte, service string, method string) (string, error) {
	ctx := context.Background()
	client := &http.Client{}

	// Other options like WithHTTPClient(), WithCustomClaims(), WithCredentialsJSON()
	clientOption := idtoken.WithCredentialsFile(jsonCert)
	tokenSource, err := idtoken.NewTokenSource(ctx, aud, clientOption)
	if err != nil {
		return "", fmt.Errorf("idtoken.NewTokenSource: %v", err)
	}

	token, err := tokenSource.Token()
	if err != nil {
		return "", fmt.Errorf("TokenSource.Token: %v", err)
	}

	// pay, err := idtoken.Validate(ctx, token.AccessToken, aud)

	path := fmt.Sprintf("monorail.v3.%s/%s", service, method)

	req, err := http.NewRequest("POST", base+path, bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("http.NewRequest: %v", err)
	}
	// token.AccessToken is an ID token, despite its name.
	req.Header.Add("authorization", "Bearer "+token.AccessToken)
	req.Header.Add("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("client.Do: %v", err)
	}
	return fmt.Sprintf("Response: %v", response), nil

}

func main() {
	bodyJSON := []byte(`{"name": "projects/chromium/issues/11108"}`)
	service := "Issues"
	method := "GetIssue"
	response, err := makeCall(bodyJSON, service, method)
	fmt.Println(response)
	fmt.Println(err)
}
