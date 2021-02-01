package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/idtoken"

	epb "github.com/google/cloudprober/probes/external/proto"

	"github.com/google/cloudprober/probes/external/serverutils"
	"google.golang.org/protobuf/proto"
)

var server = flag.Bool("server", false, "Whether to run in server mode")

const (
	base = "https://api-dot-monorail-dev.appspot.com/prpc/"
	aud  = "https://monorail-dev.appspot.com"
	// Download a service account certs JSON file.
	jsonCert = "service-account-key.json"
)

func main() {
	// Set GOOGLE_APPLICATION_CREDENTIALS when testing/running outside of GCE/GAE
	// os.Setenv("GOOGLE_APPLICATION_CREDENTIALS", jsonCert)
	flag.Parse()
	if *server {
		serverutils.Serve(func(request *epb.ProbeRequest, reply *epb.ProbeReply) {
			payload, err := probe(request.Options)
			reply.Payload = proto.String(payload)
			if err != nil {
				reply.ErrorMessage = proto.String(err.Error())
			}
		})
	}
	options := []*epb.ProbeRequest_Option{}
	payload, err := probe(options)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(payload)
}

func probe(options []*epb.ProbeRequest_Option) (string, error) {

	var payload []string
	var method, expected string
	var body []byte
	for _, opt := range options {
		switch {
		case *opt.Name == "method":
			method = *opt.Value
		case *opt.Name == "request":
			body = []byte(*opt.Value)
		case *opt.Name == "response":
			expected = *opt.Value
		default:
			return "", fmt.Errorf("Unrecognized name: %s %v", opt.Value, options)
		}
	}

	startTime := time.Now()

	response, err := pRPCCall(body, method)
	if err != nil {
		return "", err
	}

	payload = append(payload, fmt.Sprintf(
		"get_latency_ms %f\n", float64(time.Since(startTime).Nanoseconds())/1e6))

	fmt.Printf("response: %v", response)
	fmt.Printf("expected: %v", expected)
	// TODO: compare  `response` with `expected` and raise error or
	// return result in payload as `prpc_call_success`
	success := 1
	payload = append(payload, fmt.Sprintf("prpc_call_success %d\n", success))

	return strings.Join(payload, "\n"), nil
}

func pRPCCall(body []byte, method string) (string, error) {
	ctx := context.Background()
	client := &http.Client{}

	// creds.TokenSource.Token().AccessToken is an access token.
	creds, err := google.FindDefaultCredentials(ctx, "openid", "email")
	if err != nil {
		return "", err
	}
	token, err := creds.TokenSource.Token()
	if err != nil {
		return "", fmt.Errorf("TokenSource.Token: %v", err)
	}

	pay, err := idtoken.Validate(ctx, token.AccessToken, aud)

	path := fmt.Sprintf("monorail.v3.%s", method)
	req, err := http.NewRequest("POST", base+path, bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("http.NewRequest: %v", err)
	}
	// token.AccessToken is an ID token, despite its name.
	req.Header.Add("authorization", "Bearer "+token.AccessToken)
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")

	response, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("client.Do: %v", err)
	}
	defer response.Body.Close()

	buf := new(bytes.Buffer)
	buf.ReadFrom(response.Body)
	return buf.String(), nil
}

func pRPCCall1(body []byte, method string) (string, error) {

	path := fmt.Sprintf("monorail.v3.%s", method)
	req, err := http.NewRequest("POST", base+path, bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("http.NewRequest: %v", err)
	}

	ctx := context.Background()

	// client is a http.Client that automatically adds an "Authorization" header
	// to any requests made.
	client, err := idtoken.NewClient(ctx, aud)
	if err != nil {
		return "", fmt.Errorf("idtoken.NewClient: %v", err)
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")

	response, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("client.Do: %v", err)
	}
	defer response.Body.Close()

	buf := new(bytes.Buffer)
	buf.ReadFrom(response.Body)
	return buf.String(), nil
}
