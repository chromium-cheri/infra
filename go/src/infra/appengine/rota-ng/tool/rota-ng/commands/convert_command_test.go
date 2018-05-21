package commands

import (
	"io"
	"net/http"
	"testing"
)

func TestLegacyUpload(t *testing.T) {
	tests := []struct {
		name      string
		fail      bool
		serverURL string
		reader    io.Reader
		response  http.Response
		wantReq   http.Request
	}{}

	for _, tst := range tests {
	}
}
