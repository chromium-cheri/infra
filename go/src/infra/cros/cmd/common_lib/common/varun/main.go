package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"time"

	androidlib "infra/cros/cmd/common_lib/android_api"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func main() {
	ctx := context.Background()

	s, err := androidlib.NewAndroidBuildService(ctx, androidlib.SERVICEACCOUNT)
	if err != nil {
		fmt.Println("Error")
	}
	resp, err := s.WorkUnitService.Get("I12600000136469766")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(resp)
}

// GetOAuthClientCredentials gets OAuth client credentials.
func GetOAuthClientCredentials(ctx context.Context, scopeURLs []string) (*google.Credentials, error) {
	// Define the scopes you need
	scopes := []string{
		"https://www.googleapis.com/auth/cloud-platform",
		"https://www.googleapis.com/auth/androidbuild.internal",
	}

	// Load the service account key file
	keyFile := "/usr/local/google/home/varunsrivastav/.config/gcloud/application_default_credentials.json"
	jsonKey, err := os.ReadFile(keyFile)
	if err != nil {
		log.Fatalf("Failed to read key file: %v", err)
	}

	// Create credentials from the key file
	creds, err := google.CredentialsFromJSON(context.Background(), jsonKey, scopes...)
	if err != nil {
		log.Fatalf("Failed to get credentials from JSON: %v", err)
	}

	// Create an OAuth2 token source
	tokenSource := creds.TokenSource

	// Obtain the token
	token, err := tokenSource.Token()
	if err != nil {
		log.Fatalf("Failed to get token: %v", err)
	}

	// Print the access token
	fmt.Printf("Access Token: %s\n", token.AccessToken)
	return creds, nil
}

// GetAuthorizedHTTP creates an authorized HTTP client with OAuth2 credentials.
func GetAuthorizedHTTP(credentials *oauth2.TokenSource, timeout time.Duration) (*http.Client, error) {
	client := &http.Client{
		Timeout: timeout,
		Transport: &oauth2.Transport{
			Source: *credentials,
			Base:   &http.Transport{},
		},
	}
	return client, nil
}

// MakeGetCall makes a GET call to the API endpoint.
func MakeGetCall(client *http.Client) {
	requestURL := "https://androidbuildinternal.googleapis.com/android/internal/build/v3/builds?buildType=submitted&branch=git_main-al-dev"
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
	}
	req.Header.Set("x-goog-user-project", "chromeos-bot")
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error making request: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Error reading response body: %v", err)
	}

	fmt.Println("Response Status:", resp.Status)
	fmt.Println("Response Body:", string(body))
}
