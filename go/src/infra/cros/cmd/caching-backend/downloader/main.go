// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// cacheserver command is fleetware cache service tool
package main

import (
	"archive/tar"
	"compress/gzip"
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

type archiveServer struct {
	credentialFile string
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
	c := &archiveServer{
		credentialFile: *flag.String("credential-file", "", "credential json file. Example: ./service-credential.json"),
		url:            *flag.String("url", "127.0.0.1:8080", "archive server url e.g http://localhost:8080"),
		cacheServerURL: *flag.String("cache-server-url", "http://127.0.0.1:8082", "cache-server url e.g http://localhost:8082"),
	}
	flag.Parse()
	mux := http.NewServeMux()
	mux.HandleFunc("/", c.downloadHandler)
	log.Println("starting archive-server:")
	err := http.ListenAndServe(c.url, mux)
	return err
}

func (c *archiveServer) downloadHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Run request: %s", r.URL.Path)
	fields := strings.Split(r.URL.Path, "/")
	if len(fields) < 2 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	action := fields[1]
	bucket := fields[2]
	object := strings.Join(fields[3:], "/")
	query := r.URL.RawQuery
	queryFile := r.URL.Query().Get("file")
	log.Println("query:", query, "bucket:", bucket, "object:", object, "file:", queryFile)
	switch action {
	case "download":
		if queryFile == "" {
			if err := c.downloadGSToBody(r.Context(), bucket, object, w); err != nil {
				//TODO(bniche): handle object do not exist case.
				w.WriteHeader(http.StatusInternalServerError)
				io.WriteString(w, err.Error())

			}
		} else {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, fmt.Sprintf("download does not support file query. %s", query))
		}

	case "extract":
		if queryFile == "" {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, fmt.Sprintf("extract only support file query. %s", query))
		} else {
			// Request archive file from nginx.
			reqURL := fmt.Sprintf("%s/download/%s/%s", c.cacheServerURL, bucket, object)
			log.Println("reqeust: ", reqURL)
			req, err := http.NewRequest(http.MethodGet, reqURL, nil)
			if err != nil {
				log.Println("Cannot create request", err)
				return
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				io.WriteString(w, fmt.Sprintf("failed get from cache server: %s,\nmessage: %s", reqURL, err))
			} else {
				err := c.extractResponseToBody(r.Context(), res, queryFile, w)
				if err != nil {
					log.Println("extractFileToBody failed: ", err)
				}
			}
		}
	default:
		w.WriteHeader(http.StatusBadRequest)
	}
	return
}

// downloadGSToBody download gs object and write to http response body.
func (c *archiveServer) downloadGSToBody(ctx context.Context, bucket string, object string, w http.ResponseWriter) error {
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(c.credentialFile))
	if err != nil {
		return fmt.Errorf("storage client failed: %v", err)
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(ctx, time.Second*30)
	defer cancel()
	rc, err := client.Bucket(bucket).Object(object).NewReader(ctx)
	if err != nil {
		return fmt.Errorf("reader failed: %v", err)
	}
	defer rc.Close()
	objAttr, err := client.Bucket(bucket).Object(object).Attrs(ctx)
	if err != nil {
		return fmt.Errorf("object attribute failed: %v", err)
	}
	w.Header().Set("Content-Type", rc.Attrs.ContentType)
	w.Header().Set("Content-Hash-MD5", base64.StdEncoding.EncodeToString(objAttr.MD5))
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, objAttr.CRC32C)
	w.Header().Set("Content-Hash-CRC32C", base64.StdEncoding.EncodeToString(b))
	w.Header().Set("Content-Length", strconv.FormatInt(rc.Attrs.Size, 10))
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, rc); err != nil {
		return fmt.Errorf("copy to body failed: %s", err)
	}
	return nil
}

// extractResponseToBody extract tar from res responding body and save target file to w response body.
func (c *archiveServer) extractResponseToBody(ctx context.Context, res *http.Response, filename string, w http.ResponseWriter) error {
	var tarReader *tar.Reader
	switch res.Header.Get("Content-Type") {
	case "application/gzip":
		log.Println("decompress gzip:", res.Header.Get("Content-Type"))
		inputBody, err := gzip.NewReader(res.Body)
		if err != nil {
			return fmt.Errorf("gzip reader failed %s", err)
		}
		tarReader = tar.NewReader(inputBody)
	default:
		tarReader = tar.NewReader(res.Body)
	}
	for {
		header, err := tarReader.Next()
		if err != nil {
			log.Println("tar reader failed next. ", err)
		}
		if header.Typeflag == tar.TypeReg && header.Name == filename {
			w.Header().Set("Content-Length", strconv.FormatInt(header.Size, 10))
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)
			if _, err := io.Copy(w, tarReader); err != nil {
				return fmt.Errorf("copy to body failed: %s", err)
			}
			return nil
		}
	}

}
