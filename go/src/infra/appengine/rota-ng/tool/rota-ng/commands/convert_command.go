// Package commands contains function used by the rota-ng command.
package commands

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"

	"infra/appengine/rota-ng/backend/rota"

	"github.com/kr/pretty"
)

// JSONConvert runs the converter on the provided reader.
func JSONConvert(json io.Reader) (string, error) {
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, json); err != nil {
		return "", err
	}
	rota, err := rota.BuildConfigurationFromJSON(buf.Bytes())
	if err != nil {
		return "", err
	}
	return pretty.Sprint(rota), nil
}

const uploadPath = "/upload"

// LegacyUpload is used to upload a Rota legacy JSON file to the Rota-NG service.
func LegacyUpload(serverURL, filename string, reader io.Reader) error {
	req, err := buildUploadRequest(serverURL, filename, reader)
	if err != nil {
		return err
	}
	var client http.Client
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	pretty.Print(res.Status)
	return res.Body.Close()
}

func buildUploadRequest(serverURL, filename string, reader io.Reader) (*http.Request, error) {
	var buf bytes.Buffer
	multi := multipart.NewWriter(&buf)
	multiFile, err := multi.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(multiFile, reader); err != nil {
		return nil, err
	}
	if err := multi.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", serverURL+uploadPath, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", multi.FormDataContentType())
	return req, nil
}
