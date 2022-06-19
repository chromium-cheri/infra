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
	gsClient       *storage.Client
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
		gsClient:       gsClient,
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
	gsObject := c.gsClient.Bucket(bucket).Object(object)

	switch r.Method {
	case http.MethodHead:
		if objAttr, err := c.getObjectAttrs(ctx, gsObject, w); err == nil {
			c.writeToHeader(objAttr, w)
		}
	case http.MethodGet:
		if objAttr, err := c.getObjectAttrs(ctx, gsObject, w); err == nil {
			rc, err := c.getObjectReader(ctx, gsObject, r)
			defer rc.Close()
			if err == nil {
				c.writeToHeader(objAttr, w)
				// Write reader rc to response w body.
				if _, err := io.Copy(w, rc); err != nil {
					log.Println("copy to body failed: ", err)
					io.WriteString(w, err.Error())
				}
			} else {
				log.Println(err.Error())
				w.WriteHeader(http.StatusInternalServerError)
				io.WriteString(w, err.Error())
			}
		}
	default:
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, fmt.Sprintf("download doest not support %s method", r.Method))
		log.Printf("download does not support %s method", r.Method)
	}
}

// writeToHeader: Writes various attributes to reponse header. Attibutes inclutes
// Content-Type, Content-Length, Accept-Ranges, Content-Hash-{MD5, CRC32C}
func (c *archiveServer) writeToHeader(objAttr *storage.ObjectAttrs, w http.ResponseWriter) {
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

func (c *archiveServer) getObjectAttrs(ctx context.Context, gsObject *storage.ObjectHandle, w http.ResponseWriter) (*storage.ObjectAttrs, error) {
	objAttr, err := gsObject.Attrs(ctx)
	if err != nil {
		log.Println("object attribute failed: ", err)
		if err.Error() == "storage: object doesn't exist" {
			// respond 404 if object does not exist in storage
			w.WriteHeader(http.StatusNotFound)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		io.WriteString(w, fmt.Sprintf("object attribute failed: %s", err))
	}
	return objAttr, err
}

func (c *archiveServer) getObjectReader(ctx context.Context, gsObject *storage.ObjectHandle, r *http.Request) (*storage.Reader, error) {
	var rc *storage.Reader
	var err error
	if r.Header.Get("Range") != "" {
		// Use range reader for partial download.
		// Range should be bytes=lower-upper
		lower, upper, err := c.parseRange(r.Header.Get("Range"))
		if err != nil {
			return rc, fmt.Errorf("parse range failed %s", err)
		}
		rc, err = gsObject.NewRangeReader(ctx, lower, upper-lower)
	} else {
		// Use regular reader for complete download
		rc, err = gsObject.NewReader(ctx)
	}
	if err != nil {
		return rc, fmt.Errorf("reader failed: %s", err)
	}
	return rc, nil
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
	// Typical path for achive server is /action/bucket/...object-path/
	// After splitting fields would be like ["", action, bucket, ...object-path]
	// Example: url = "/download/release/model/board/image.tar"
	// action = "downalod", bucket = "release", objectPath = "model/board/image.tar"
	fields := strings.Split(url, "/")
	if len(fields) < 4 {
		err = fmt.Errorf("invalid url")
	} else {
		action = fields[1]
		bucket = fields[2]
		objectPath = strings.Join(fields[3:], "/")
		if action != "download" && action != "extract" && action != "decompress" {
			err = fmt.Errorf("invalid action: %s", action)
		} else if bucket == "" {
			err = fmt.Errorf("bucket cannot be empty")
		} else if objectPath == "" {
			err = fmt.Errorf("object cannot be empty")
		}
	}
	return action, bucket, objectPath, err
}
