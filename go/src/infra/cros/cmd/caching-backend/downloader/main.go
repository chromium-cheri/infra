// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// downloader is fleetware cache service tool.
// It serve in between cache server and google storage.
// Run `downloader -port <port> -credential-file <service account credential file> ` to start the server.
// After started, it listens on a TCP port and/or an Unix domain socket. The latter performs better when work
// with a local hosted reverse proxy server, e.g. Nginx.

// The server accepts below requests:
//   - GET /download/<bucket>/path/to/file
//       Download the file from google storage.
//   - GET /extract/<bucket>/path/to/archive?file=path/to/file
//       Extract a file form a compressed/uncompressed TAR archive.
package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

var (
	credentialFile    = flag.String("credential-file", "", "credential json file. Example: ./service-credential.json")
	archiveServerPort = flag.String("port", "8080", "archive server listening port e.g 80, 8080")
	cacheServerURL    = flag.String("cache-server-url", "127.0.0.1:8082", "cache-server url e.g http://localhost:8082")
)

type archiveServer struct {
	gsClient       storage.Client
	url            string
	cacheServerURL string
}

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("Exiting due to an error: %s", err)
	}
	log.Printf("Exiting successfully")
}

func innerMain() error {
	ctx := context.Background()
	ctx = cancelOnSignals(ctx)
	flag.Parse()
	gsClient, err := storage.NewClient(ctx, option.WithCredentialsFile(*credentialFile))
	defer gsClient.Close()
	if err != nil {
		return fmt.Errorf("google storage client error: %s", err)
	}
	c := &archiveServer{
		gsClient:       *gsClient,
		cacheServerURL: *cacheServerURL,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/download/", c.downloadHandler)
	log.Println("starting archive-server...")
	err = http.ListenAndServe(fmt.Sprintf(":%s", *archiveServerPort), mux)
	return err
}

// downloadHandler handles the /download/bucket/path/to/file requests.
// It writes file stat to header for HEAD, GET method.
// It writes file content to body for GET method.
func (c *archiveServer) downloadHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute*30)
	defer cancel()
	log.Printf("Run download request: %s", r.URL.Path)
	_, bucket, object, err := c.parseURL(r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	// Handle only HEAD, GET requests
	if r.Method == http.MethodHead || r.Method == http.MethodGet {
		gsObject := c.gsClient.Bucket(bucket).Object(object)
		objAttr, err := gsObject.Attrs(ctx)
		if err != nil {
			log.Println("object attribute failed: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, fmt.Sprintf("object attribute failed %s", err))
			return
		}
		// write to HEADER
		w.Header().Set("Content-Type", objAttr.ContentType)
		w.Header().Set("Content-Length", strconv.FormatInt(objAttr.Size, 10))
		w.Header().Set("Accept-Ranges", "bytes")
		if objAttr.MD5 != nil {
			w.Header().Set("Content-Hash-MD5", base64.StdEncoding.EncodeToString(objAttr.MD5))
		}
		b := make([]byte, 4)
		binary.BigEndian.PutUint32(b, objAttr.CRC32C)
		w.Header().Set("Content-Hash-CRC32C", base64.StdEncoding.EncodeToString(b))
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			// Write to Body
			var rc *storage.Reader
			if r.Header.Get("Range") != "" {
				// Range should be bytes=lower-upper
				lower, upper, err := c.parseRange(r.Header.Get("Range"))
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					io.WriteString(w, fmt.Sprintf("parse range failed: %s", err))
					return
				}
				rc, err = gsObject.NewRangeReader(ctx, lower, upper-lower)
			}
			rc, err = gsObject.NewReader(ctx)
			defer rc.Close()
			if err != nil {
				if err.Error() == "storage: object doesn't exist" {
					w.WriteHeader(http.StatusNotFound)
				} else {
					w.WriteHeader(http.StatusInternalServerError)
				}
				log.Println("reader failed: %v", err)
				io.WriteString(w, err.Error())
				return
			}
			if _, err := io.Copy(w, rc); err != nil {
				log.Println("copy to body failed: %s", err)
				io.WriteString(w, err.Error())
				return
			}
		}
	} else {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, fmt.Sprintf("download doest not support %s method", r.Method))
		log.Printf("download does not support %s method", r.Method)
	}
}

// parseRange parse range value and return range lower, upper bound.
// It only support single range bytes=lower-upper format.
// Not yet support multiple range bytes=lower1-upper1,lower2-upper2
func (c *archiveServer) parseRange(s string) (lower int64, upper int64, err error) {
	//s should be bytes=lower-upper
	i := strings.Index(s, "-")
	if s[:6] != "bytes=" || i == -1 {
		return lower, upper, fmt.Errorf("invalid range format")
	}
	lower, err = strconv.ParseInt(s[6:i], 10, 64)
	if err != nil {
		return lower, upper, fmt.Errorf("invalid lower value")
	}
	upper, err = strconv.ParseInt(s[i+1:], 10, 64)
	if err != nil {
		return lower, upper, fmt.Errorf("invalid upper value")
	}
	if lower > upper {
		return lower, upper, fmt.Errorf("invalid lower, upper values")
	}
	return lower, upper, nil
}

func (c *archiveServer) parseURL(url string) (action string, bucket string, objectPath string, err error) {
	// Typical path for download is /download/bucket/...object-path/
	// After spliting fields would be like ["", "download", bucket, ...object-path]
	fields := strings.Split(url, "/")
	if len(fields) < 2 {
		err = fmt.Errorf("invalid url")
	} else {
		action = fields[1]
		bucket = fields[2]
		objectPath = strings.Join(fields[3:], "/")
	}
	return action, bucket, objectPath, err
}
