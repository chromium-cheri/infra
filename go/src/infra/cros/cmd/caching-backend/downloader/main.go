// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// downloader is fleetware cache service tool.
// It serves in between cache server and google storage.
// To start the server:
// downloader -port <port> -credential-file <service account credential file>
// After started, it listens on the specified TCP port.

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
	"errors"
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
	shutdownGracePeriod = flag.Duration("shutdown-grace-period", 30*time.Minute, "The time duration allowed for tasks to complete before completely shutdown archive-server.")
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
	if err != nil {
		return fmt.Errorf("google storage client error: %s", err)
	}
	defer gsClient.Close()
	c := &archiveServer{
		gsClient:       gsClient,
		cacheServerURL: *cacheServerURL,
	}
	mux := http.NewServeMux()
	svr := http.Server{Addr: fmt.Sprintf(":%v", *archiveServerPort), Handler: mux}
	idleConnsClosed := make(chan struct{})
	ctx = cancelOnSignals(ctx, idleConnsClosed, &svr, *shutdownGracePeriod)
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
	startTime := time.Now()
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	id := getRequestID(r)
	log.Printf("%s request started", id)
	defer cancel()
	switch r.Method {
	case http.MethodHead:
		_, _ = c.getGsObjectAndHandleDownloadHeader(ctx, w, r)
	case http.MethodGet:
		gsObject, err := c.getGsObjectAndHandleDownloadHeader(ctx, w, r)
		if err != nil {
			log.Printf("%s failed header.", id)
			break
		}
		rc, err := gsObject.NewReader(ctx)
		if err != nil {
			log.Printf("%s fail to get google storage object reader: %s", id, err)
			break
		}
		defer rc.Close()
		if _, err := io.Copy(w, rc); err != nil {
			log.Printf("%s copy to body failed: %s", id, err)
		}
	default:
		errStr := fmt.Sprintf("%s unsupported method", getRequestID(r))
		http.Error(w, errStr, http.StatusBadRequest)
		log.Printf(errStr)
	}
	log.Printf("%s request completed in %s", id, time.Since(startTime))
}

func (c *archiveServer) getRequestStuff(ctx context.Context, r *http.Request) (rs requestStuff, err error) {
	rs.id = getRequestID(r)
	objectName, err := parseURL(r.URL.Path)
	if err != nil {
		return rs, fmt.Errorf("%s parseURL error: %w", rs.id, err)
	}
	rs.gsObject = c.gsClient.getObject(objectName)
	rs.gsObjectAttrs, err = rs.gsObject.Attrs(ctx)
	if err != nil {
		return rs, fmt.Errorf("%s gsObject.Attrs error: %w", rs.id, err)
	}
	return rs, nil
}

func getRequestID(r *http.Request) (id string) {
	return fmt.Sprintf("%s:%s", r.Method, r.URL.Path)
}

func (c *archiveServer) getGsObjectAndHandleDownloadHeader(ctx context.Context, w http.ResponseWriter, r *http.Request) (gsObject, error) {
	rs, err := c.getRequestStuff(ctx, r)
	if err != nil {
		var retStatus int
		if errors.Is(err, storage.ErrObjectNotExist) {
			retStatus = http.StatusNotFound
		} else {
			retStatus = http.StatusInternalServerError
		}
		errStr := fmt.Sprintf("%s process request error: %s", rs.id, err)
		http.Error(w, errStr, retStatus)
		log.Printf(errStr)
		return rs.gsObject, err
	}
	writeHeaderAndStatusOK(rs.gsObjectAttrs, w)
	return rs.gsObject, nil
}

// writeHeaderAndStatusOK writes various attributes to response header.
func writeHeaderAndStatusOK(objAttr *storage.ObjectAttrs, w http.ResponseWriter) {
	w.Header().Set("Content-Type", objAttr.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(objAttr.Size, 10))
	w.Header().Set("Accept-Ranges", "bytes")
	// Object may or may not have MD5. https://cloud.google.com/storage/docs/hashes-etags
	if objAttr.MD5 != nil {
		w.Header().Set("Content-Hash-MD5", base64.StdEncoding.EncodeToString(objAttr.MD5))
	}
	w.Header().Set("Content-Hash-CRC32C", convertCRC32CToString(objAttr.CRC32C))
	w.WriteHeader(http.StatusOK)
}

func convertCRC32CToString(i uint32) string {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, i)
	return base64.StdEncoding.EncodeToString(b)
}

// parseURL parses URL and return the storage object name(bucket and object path).
// Typical path for archive server is '/RPC/bucket/...object-path/'.
// After splitting, the fields would be like
// ["", RPC, bucket, ...object-path]
// Example: url = "/download/release/build/image.tar"
// bucket = "release", objectPath = "build/image.tar"
func parseURL(url string) (objectName gsObjectName, err error) {
	fields := strings.Split(url, "/")
	if len(fields) < 4 {
		err = fmt.Errorf("the URL doesn't have all of RPC, bucket and object path")
	} else {
		objectName.bucket = fields[2]
		objectName.path = strings.Join(fields[3:], "/")
		if objectName.bucket == "" {
			err = fmt.Errorf("bucket cannot be empty")
		} else if objectName.path == "" {
			err = fmt.Errorf("object cannot be empty")
		}
	}
	return objectName, err
}
