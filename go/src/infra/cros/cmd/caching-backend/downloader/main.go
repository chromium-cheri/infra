// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// downloader is fleetware cache service tool.
// It serve in between cache server and google storage.
// Run `downloader -port <port> -credential-file <service account credential file> ` to start the server.
// After started, it listens on a TCP port.

// The server accepts below requests:
//   - GET /download/<bucket>/path/to/file
//     Download the file from google storage.
//   - GET /extract/<bucket>/path/to/archive?file=path/to/file
//     Extract a file form a compressed/uncompressed TAR archive.
package main

import (
	"archive/tar"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"github.com/ulikunitz/xz"
)

var (
	credentialFile    = flag.String("credential-file", "", "credential json file. Example: ./service-credential.json")
	archiveServerPort = flag.Int("port", 8080, "archive server listening port.")
	cacheServerURL    = flag.String("cache-server-url", "http://127.0.0.1:8082", "cache-server url.")
	gracePeriod       = flag.Int("grace-period", 30, "The time duration in minutes allowed for tasks to complete before archive-server shutdown completely.")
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
	ctx := context.Background()
	flag.Parse()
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
	ctx = cancelOnSignals(ctx, &idleConnsClosed, &svr, *gracePeriod)
	mux.HandleFunc("/download/", c.downloadHandler)
	mux.HandleFunc("/extract/", c.extractHandler)
	mux.HandleFunc("/decompress/", c.decompressHandler)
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
	reqId := fmt.Sprintf("%s:%s", r.Method, r.URL.Path)
	startTime := time.Now()
	if r.Method != http.MethodHead && r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "%s download does not support %s method", reqId, r.Method)
		log.Printf("%s download does not support %s method", reqId, r.Method)
		return
	}
	bucket, object, err := c.parseURL(r.URL.Path)
	if err != nil {
		log.Printf("%s parseURL error: %s", reqId, err)
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, err.Error())
		return
	}
	gsObject := c.gsClient.GetObject(bucket, object)
	objAttr, err := gsObject.Attrs(ctx)
	if err != nil {
		if err.Error() == "storage: object doesn't exist" {
			// respond 404 if object does not exist in storage
			w.WriteHeader(http.StatusNotFound)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		io.WriteString(w, fmt.Sprintf("object attribute failed: %s", err))
		log.Printf("%s fail to get attributes: %s", reqId, err)
		return
	}
	var rc io.ReadCloser
	if r.Method == http.MethodGet {
		// make sure there is no reader error before writing status to HEADER
		rc, err = gsObject.NewReader(ctx)
		defer rc.Close()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Printf("%s fail to get reader: %s", reqId, err)
			return
		}
	}
	c.writeToHeader(objAttr, w)
	if r.Method == http.MethodHead {
		log.Printf("%s request completed in %s", reqId, time.Since(startTime))
		return
	}
	if _, err := io.Copy(w, rc); err != nil {
		log.Printf("%s copy to body failed: %s", reqId, err)
	} else {
		log.Printf("%s request completed successfully! size=%s, %s", reqId, w.Header().Get("Content-Length"), time.Since(startTime))
	}
}

// writeToHeader: Writes various attributes to response header.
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

func (c *archiveServer) parseURL(url string) (bucket string, objectPath string, err error) {
	// Typical path for archive server is /{download, extract, decompress}/bucket/...object-path/
	// After splitting fields would be like ["", {download, extract, decompress}, bucket, ...object-path]
	// Example: url = "/download/release/model/board/image.tar"
	// bucket = "release", objectPath = "model/board/image.tar"
	fields := strings.Split(url, "/")
	if len(fields) < 4 {
		err = fmt.Errorf("invalid url")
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

// extract Handler handles the /extract/bucket/path/to/file?file=filename requests.
// It extract tar file and return the target file content to body for GET method.
func (c *archiveServer) extractHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute*30)
	defer cancel()
	reqId := fmt.Sprintf("%s:%s", r.Method, r.URL.Path)
	startTime := time.Now()
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "extract does not support %s method", r.Method)
		log.Printf("extract does not support %s method", r.Method)
		return
	}
	bucket, object, err := c.parseURL(r.URL.Path)
	if err != nil {
		log.Printf("%s parseURL error: %s", reqId, err)
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, err.Error())
		return
	}
	queryFile := r.URL.Query().Get("file")
	if queryFile == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "%s extract require file query. query==?%s", reqId, r.URL.RawQuery)
		log.Printf("%s extract require file query. query==?%s", reqId, r.URL.RawQuery)
		return
	}
	// Request archive file from nginx.
	reqURL := fmt.Sprintf("%s/download/%s/%s", c.cacheServerURL, bucket, object)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "%s, Cannot create request %s", reqId, err)
		log.Printf("%s, Cannot create request %s", reqId, err)
		return
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "%s failed get archive file from cache server '%s',  %s", reqId, reqURL, err)
		log.Printf("%s failed get archive file from cache server '%s',  %s", reqId, reqURL, err)
		return
	}
	if err := c.extractResponseToBody(ctx, res, queryFile, w); err != nil {
		log.Printf("%s extractFileToBody failed: %s", reqId, err)
	} else {
		log.Printf("%s request completed successfully! size=%s, %s", reqId, w.Header().Get("Content-Length"), time.Since(startTime))
	}
}

// extractResponseToBody extract tar from res responding body and save target file to w response body.
func (c *archiveServer) extractResponseToBody(ctx context.Context, res *http.Response, filename string, w http.ResponseWriter) error {
	tarReader := tar.NewReader(res.Body)
	for {
		header, err := tarReader.Next()
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "tar reader failed to find target file.  %s", err)
			return fmt.Errorf("tar reader failed to find target file. %s", err)
		}
		if header.Typeflag == tar.TypeReg && header.Name == filename {
			w.Header().Set("Content-Length", strconv.FormatInt(header.Size, 10))
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Accept-Ranges", "bytes") // do we accept range for extract?
			// do we need MD5 or crc32? if so how do we find them is it in the tar header?
			w.WriteHeader(http.StatusOK)
			if _, err := io.Copy(w, tarReader); err != nil {
				return fmt.Errorf("copy to body failed: %s", err)
			}
			return nil
		}
	}
}

// decompressHandler handles the /decompress/bucket/path/to/file requests.
// It decompress compressed file and return the content to body for GET method.
func (c *archiveServer) decompressHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute*30)
	defer cancel()
	reqId := fmt.Sprintf("%s:%s", r.Method, r.URL.Path)
	startTime := time.Now()
	if r.Method != http.MethodHead && r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "extract does not support %s method", r.Method)
		log.Printf("extract does not support %s method", r.Method)
		return
	}
	bucket, object, err := c.parseURL(r.URL.Path)
	if err != nil {
		log.Printf("%s parseURL error: %s", reqId, err)
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, err.Error())
		return
	}
	fileExt := filepath.Ext(object)
	// Request file from nginx.
	if fileExt != ".gz" && fileExt != ".tgz" && fileExt != ".bz2" && fileExt != ".xz" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "%s decompress doest not support %s extension", reqId, fileExt)
		log.Printf("%s decompress does not support %s extension", reqId, fileExt)
		return
	}
	reqURL := fmt.Sprintf("%s/download/%s/%s", c.cacheServerURL, bucket, object)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "%s cannot create request %s", reqId, fileExt)
		log.Printf("%s cannot create request %s", reqId, err)
		return
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "%s failed get from cache server: %s, %s", reqId, reqURL, err)
		log.Printf("%s failed get from cache server: %s, %s", reqId, reqURL, err)
		return
	}
	if err := c.decompressResponseToBody(ctx, res, fileExt, w); err != nil {
		log.Printf("%s, decompressResponseToBody failed: %s", reqId, err)
	} else {
		log.Printf("%s request completed successfully! size=%s, %s", reqId, w.Header().Get("Content-Length"), time.Since(startTime))
	}
}

// decopmressResponseToBody decompress content from res responding body and save to w response body.
func (c *archiveServer) decompressResponseToBody(ctx context.Context, res *http.Response, fileExt string, w http.ResponseWriter) error {
	switch fileExt {
	case ".tgz":
		fallthrough
	case ".gz":
		dReader, err := gzip.NewReader(res.Body)
		defer dReader.Close()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, fmt.Sprintf("gzip reader error: %s", err))
			return fmt.Errorf("gzip reader error: %s", err)
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Accept-Ranges", "bytes")
		rMem, err := io.ReadAll(dReader)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, ".gz ReadAll failed: %s", err)
			return fmt.Errorf(".gz ReadAll failed: %s", err)
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(rMem)))
		w.WriteHeader(http.StatusOK)
		_, err = w.Write(rMem)
		if err != nil {
			return fmt.Errorf(".gz write to client failed: %s", err)
		}
		return nil

	case ".bz2":
		// compress/bzip2 does not have writer and is a Reader
		// https://pkg.go.dev/github.com/dsnet/compress/bzip2 has writer. It's reader is also a ReadCloser
		// If we move to dsnet one we can reduce the duplicated code since all 3 cases are now ReadCloser
		dReader := bzip2.NewReader(res.Body)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Accept-Ranges", "bytes")
		rMem, err := io.ReadAll(dReader)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, ".gz ReadAll failed: %s", err)
			return fmt.Errorf(".gz ReadAll failed: %s", err)
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(rMem)))
		w.WriteHeader(http.StatusOK)
		_, err = w.Write(rMem)
		if err != nil {
			return fmt.Errorf(".gz write to client failed: %s", err)
		}
		return nil
	case ".xz":
		dReader, err := xz.NewReader(res.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, fmt.Sprintf("gzip reader error: %s", err))
			return fmt.Errorf("gzip reader error: %s", err)
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Accept-Ranges", "bytes")
		rMem, err := io.ReadAll(dReader)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, ".gz ReadAll failed: %s", err)
			return fmt.Errorf(".gz ReadAll failed: %s", err)
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(rMem)))
		w.WriteHeader(http.StatusOK)
		_, err = w.Write(rMem)
		if err != nil {
			return fmt.Errorf(".gz write to client failed: %s", err)
		}
		return nil
	default:
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, fmt.Sprintf("decompress doest not support %s extension", fileExt))
		return fmt.Errorf("decompress does not support %s extension", fileExt)
	}
}
