// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// downloader is fleetware cache service tool.
// It serves in between cache server and google storage.
// To start the server:
// downloader -port <port> -credential-file <service account credential file>
// After started, it listens on a TCP port.

// The server accepts below requests:
//   - GET /download/<bucket>/path/to/file
//     Download the file from google storage.
//   - GET /extract/<bucket>/path/to/archive?file=path/to/file
//     Extract a file form a compressed/uncompressed TAR archive.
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
)

var (
	credentialFile      = flag.String("credential-file", "", "credential json file. Example: ./service-credential.json")
	archiveServerPort   = flag.Int("port", 8080, "archive server listening port.")
	cacheServerURL      = flag.String("cache-server-url", "http://127.0.0.1:8082", "cache-server url.")
	shutdownGracePeriod = flag.Int("shutdown-grace-period", 30, "The time duration in minutes allowed for tasks to complete before archive-server shutdown completely.")
)

type archiveServer struct {
	gsClient       gsClient
	cacheServerURL string
}

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("Exiting due to an error: %s", err)
	}
	log.Printf("Exiting successfully")
}

func innerMain() error {
	flag.Parse()
	ctx := context.Background()
	gsClient, err := newRealClient(ctx, *credentialFile)
	defer gsClient.Close()
	if err != nil {
		return fmt.Errorf("google storage client error: %s", err)
	}
	c := &archiveServer{
		gsClient:       gsClient,
		cacheServerURL: *cacheServerURL,
	}
	mux := http.NewServeMux()
	svr := http.Server{Addr: fmt.Sprintf(":%v", *archiveServerPort), Handler: mux}
	idleConnsClosed := make(chan struct{})
	ctx = cancelOnSignals(ctx, &idleConnsClosed, &svr, time.Duration(*shutdownGracePeriod)*time.Minute)
	mux.HandleFunc("/download/", c.downloadHandler)
	log.Println("starting archive-server...")
	if err = svr.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTP server ListenAndServe: %v", err)
	}
	<-idleConnsClosed
	return err
}

// downloadHandler handles the /download/bucket/path/to/file requests.
// It writes file stat to header for HEAD, GET method.
// It writes file content to body for GET method.
func (c *archiveServer) downloadHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()
	reqID := fmt.Sprintf("%s:%s", r.Method, r.URL.Path)
	startTime := time.Now()
	if r.Method != http.MethodHead && r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "%s unsupported method", reqID)
		log.Printf("%s unsupported method", reqID)
		return
	}
	bucket, object, err := parseURL(r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("%s parseURL error: %s", reqID, err)
		fmt.Fprintf(w, "%s parseURL error: %s", reqID, err)
		return
	}
	gsObject := c.gsClient.GetObject(bucket, object)
	objAttr, err := gsObject.Attrs(ctx)
	if err != nil {
		if err.Error() == "storage: object doesn't exist" {
			w.WriteHeader(http.StatusNotFound)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		fmt.Fprintf(w, "%s fail to get google storage object attribute: %s", reqID, err)
		log.Printf("%s fail to get google storage object attribute: %s", reqID, err)
		return
	}
	c.writeToHeaderAndStatusOK(objAttr, w)
	if r.Method == http.MethodHead {
		log.Printf("%s request completed in %s", reqID, time.Since(startTime))
		return
	}
	if r.Method == http.MethodGet {
		var rc io.ReadCloser
		rc, err = gsObject.NewReader(ctx)
		defer rc.Close()
		if err != nil {
			log.Printf("%s fail to get google storage object reader: %s", reqID, err)
			return
		}
		if _, err := io.Copy(w, rc); err != nil {
			log.Printf("%s copy to body failed: %s", reqID, err)
		} else {
			log.Printf("%s request completed in %s", reqID, time.Since(startTime))
		}
	}
}

// writeToHeaderAndStatusOK writes various attributes to response header.
func (c *archiveServer) writeToHeaderAndStatusOK(objAttr *storage.ObjectAttrs, w http.ResponseWriter) {
	w.Header().Set("Content-Type", objAttr.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(objAttr.Size, 10))
	w.Header().Set("Accept-Ranges", "bytes")
	// Object may or may not have MD5. https://cloud.google.com/storage/docs/hashes-etags
	if objAttr.MD5 != nil {
		w.Header().Set("Content-Hash-MD5", base64.StdEncoding.EncodeToString(objAttr.MD5))
	}
	w.Header().Set("Content-Hash-CRC32C", c.convertCRC32CToString(objAttr.CRC32C))
	w.WriteHeader(http.StatusOK)
}

func (c *archiveServer) convertCRC32CToString(i uint32) string {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, i)
	return base64.StdEncoding.EncodeToString(b)
}

// parseURL parses URL and return the google storage bucket and object path.
// Typical path for archive server is '/RPC/bucket/...object-path/'.
// After splitting, the fields would be like
// ["", RPC, bucket, ...object-path]
// Example: url = "/download/release/build/image.tar"
// bucket = "release", objectPath = "build/image.tar"
func parseURL(url string) (bucket string, objectPath string, err error) {
	fields := strings.Split(url, "/")
	if len(fields) < 4 {
		err = fmt.Errorf("the URL doesn't have all of RPC, bucket and object path")
	} else {
		bucket = fields[2]
		objectPath = strings.Join(fields[3:], "/")
		if bucket == "" {
			err = fmt.Errorf("bucket cannot be empty")
		} else if objectPath == "" {
			err = fmt.Errorf("object cannot be empty")
		}
	}
	return bucket, objectPath, err
}
