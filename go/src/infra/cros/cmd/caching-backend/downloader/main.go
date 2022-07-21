// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// downloader is fleetware cache service tool.
// It serves in between cache server and google storage.
// To start the server:
// 		downloader -address <address:port>
//				   -credential-file <service account credential file>
// After started on the specified address,
// it listens on the specified TCP port.

// The server accepts below requests:
//   - HEAD /download/<bucket>/path/to/file
//     Return only the meta data of file in header.
//   - GET /download/<bucket>/path/to/file
//     Download the file from google storage.
//   - GET /extract/<bucket>/path/to/archive-tar?file=path/to/file
//     Download the archive tar and return specified file.
//   - GET /decompress/<bucket>/path/to/comopressed-file
//     Download the compressed file and return the decompressed data.
package main

import (
	"archive/tar"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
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
	credentialFile       = flag.String("credential-file", "", "credential json file. Example: ./service-credential.json")
	archiveServerAddress = flag.String("address", ":8080", "archive server address with listening port.")
	cacheServerURL       = flag.String("cache-server-url", "http://127.0.0.1:8082", "cache-server url.")
	shutdownGracePeriod  = flag.Duration("shutdown-grace-period", 30*time.Minute, "The time duration allowed for tasks to complete before completely shutdown archive-server.")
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
	defer gsClient.close()

	c := &archiveServer{
		gsClient:       gsClient,
		cacheServerURL: *cacheServerURL,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/download/", c.downloadHandler)
	mux.HandleFunc("/extract/", c.extractHandler)
	mux.HandleFunc("/decompress/", c.decompressHandler)

	idleConnsClosed := make(chan struct{})
	svr := http.Server{Addr: *archiveServerAddress, Handler: mux}
	ctx = cancelOnSignals(ctx, idleConnsClosed, &svr, *shutdownGracePeriod)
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
	id := fmt.Sprintf("%s:%s", r.Method, r.URL.Path)
	log.Printf("%s request started", id)
	defer log.Printf("%s request completed in %s", id, time.Since(startTime))

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()

	switch r.Method {
	case http.MethodHead:
		c.handleDownloadHEAD(ctx, w, r, id)
	case http.MethodGet:
		c.handleDownloadGET(ctx, w, r, id)
	default:
		errStr := fmt.Sprintf("%s unsupported method", id)
		http.Error(w, errStr, http.StatusBadRequest)
		log.Printf(errStr)
	}
}

// handleDownloadHEAD handles download HEAD request.
// It writes file stat to ResponseWriter.
// It returns gsObject which is used by handleDownloadGET to send file content.
func (c *archiveServer) handleDownloadHEAD(ctx context.Context, w http.ResponseWriter, r *http.Request, reqID string) (gsObject, error) {
	objectName, err := parseURL(r.URL.Path)
	if err != nil {
		err := fmt.Errorf("%s parseURL error: %w", reqID, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf(err.Error())
		return nil, err
	}

	gsObject := c.gsClient.getObject(objectName)
	if err != nil {
		err = fmt.Errorf("%s getObject error: %w", reqID, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf(err.Error())
		return nil, err
	}

	gsAttrs, err := gsObject.Attrs(ctx)
	if err != nil {
		var retStatus int
		if errors.Is(err, storage.ErrObjectNotExist) {
			retStatus = http.StatusNotFound
		} else {
			retStatus = http.StatusInternalServerError
		}
		err := fmt.Errorf("%s Attrs error: %w", reqID, err)
		http.Error(w, err.Error(), retStatus)
		log.Printf(err.Error())
		return nil, err
	}

	writeHeaderAndStatusOK(gsAttrs, w)
	return gsObject, nil
}

// handleDownloadGET handles download GET request.
// It writes file stat to ResponseWriter header, and content to body.
func (c *archiveServer) handleDownloadGET(ctx context.Context, w http.ResponseWriter, r *http.Request, reqID string) {
	gsObject, err := c.handleDownloadHEAD(ctx, w, r, reqID)
	if err != nil {
		return
	}

	rc, err := gsObject.NewReader(ctx)
	if err != nil {
		log.Printf("%s NewReader error: %s", reqID, err)
		return
	}
	defer rc.Close()

	if n, err := io.Copy(w, rc); err != nil {
		log.Printf("%s copy to body failed at byte %v: %s", reqID, n, err)
	}
}

// writeHeaderAndStatusOK writes various attributes to response header.
func writeHeaderAndStatusOK(objAttr *storage.ObjectAttrs, w http.ResponseWriter) {
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Hash-CRC32C", convertCRC32CToString(objAttr.CRC32C))
	// Object may or may not have MD5. https://cloud.google.com/storage/docs/hashes-etags
	if objAttr.MD5 != nil {
		w.Header().Set("Content-Hash-MD5", base64.StdEncoding.EncodeToString(objAttr.MD5))
	}
	w.Header().Set("Content-Length", strconv.FormatInt(objAttr.Size, 10))
	w.Header().Set("Content-Type", objAttr.ContentType)
	w.WriteHeader(http.StatusOK)
}

func convertCRC32CToString(i uint32) string {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, i)
	return base64.StdEncoding.EncodeToString(b)
}

// parseURL parses URL.
// It returns the storage object name(bucket and object path).
// Typical path for archive server is '/RPC/bucket/...object-path/'.
// After splitting, the fields would be like
// ["", RPC, bucket, ...object-path].
// Example: url = "/download/release/build/image.tar"
// bucket = "release", objectPath = "build/image.tar"
func parseURL(url string) (*gsObjectName, error) {
	fields := strings.Split(url, "/")
	if len(fields) < 4 {
		return nil, fmt.Errorf("the URL doesn't have all of RPC, bucket and object path")
	}
	if fields[2] == "" {
		return nil, fmt.Errorf("bucket cannot be empty")
	}
	path := strings.Join(fields[3:], "/")
	if path == "" {
		return nil, fmt.Errorf("object cannot be empty")
	}
	return &gsObjectName{bucket: fields[2], path: path}, nil
}

// extractHandler handles /extract/bucket/path/to/file?file=filename requests.
// It extracts tar file and writes the target file stat to header,
// the content to body.
func (c *archiveServer) extractHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	id := fmt.Sprintf("%s:%s:%s", r.Method, r.URL.Path, r.URL.RawQuery)
	log.Printf("%s request started", id)
	defer log.Printf("%s request completed in %s", id, time.Since(startTime))

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()

	switch r.Method {
	case http.MethodGet:
		c.handleExtractGET(ctx, w, r, id)
	default:
		errStr := fmt.Sprintf("%s unsupported method", id)
		http.Error(w, errStr, http.StatusBadRequest)
		log.Printf(errStr)
	}
}

// handleExtractGet handles extract GET request.
// It downloads the tarball from cache server(nginx).
// Then, it extract the query file from tarball and copy to ResponseWriter.
func (c *archiveServer) handleExtractGET(ctx context.Context, w http.ResponseWriter, r *http.Request, reqID string) {
	objectName, err := parseURL(r.URL.Path)
	if err != nil {
		errStr := fmt.Sprintf("%s parseURL error: %s", reqID, err)
		http.Error(w, errStr, http.StatusBadRequest)
		log.Printf(errStr)
		return
	}

	queryFile := r.URL.Query().Get("file")
	if queryFile == "" {
		errStr := fmt.Sprintf("%s extract file query error", reqID)
		http.Error(w, errStr, http.StatusBadRequest)
		log.Printf(errStr)
		return
	}

	reqURL := fmt.Sprintf("%s/download/%s/%s", c.cacheServerURL, objectName.bucket, objectName.path)
	res, err := downloadURL(ctx, reqURL)
	if err != nil {
		errStr := fmt.Sprintf("%s, downloadURL error: %s", reqID, err)
		http.Error(w, errStr, http.StatusInternalServerError)
		log.Printf(errStr)
		return
	}

	err = c.extractResponseToBody(ctx, res, queryFile, w)
	if err != nil {
		log.Printf("%s extractFileToBody error: %s", reqID, err)
	}
}

func downloadURL(ctx context.Context, reqURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		err := fmt.Errorf("create download request error: %w", err)
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)

	if err != nil {
		err := fmt.Errorf("%s download error: %w", reqURL, err)
		return nil, err
	}
	return res, nil
}

// extractResponseToBody extract file from res responding body.
// It writes file stat to the header and copies,
// the extracted file to body.
func (c *archiveServer) extractResponseToBody(ctx context.Context, res *http.Response, filename string, w http.ResponseWriter) error {
	tarReader := tar.NewReader(res.Body)
	for {
		header, err := tarReader.Next()
		if err != nil {
			err = fmt.Errorf("tar reader cannot find target file.  %w", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return err
		}

		if header.Typeflag == tar.TypeReg && header.Name == filename {
			w.Header().Set("Accept-Ranges", "bytes")
			w.Header().Set("Content-Length", strconv.FormatInt(header.Size, 10))
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)

			if n, err := io.Copy(w, tarReader); err != nil {
				return fmt.Errorf("copy to body failed at byte %v: %w", n, err)
			}
			return nil
		}
	}
}

// decompressHandler handles the /decompress/bucket/path/to/file requests.
// It decompress compressed file and return the content to body for GET method.
func (c *archiveServer) decompressHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	id := fmt.Sprintf("%s:%s", r.Method, r.URL.Path)
	log.Printf("%s request started", id)
	defer log.Printf("%s request completed in %s", id, time.Since(startTime))

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()

	switch r.Method {
	case http.MethodGet:
		c.handleDecompressGET(ctx, w, r, id)
	default:
		errStr := fmt.Sprintf("%s unsupported method", id)
		http.Error(w, errStr, http.StatusBadRequest)
		log.Printf(errStr)
	}
}
func (c *archiveServer) handleDecompressGET(ctx context.Context, w http.ResponseWriter, r *http.Request, reqID string) {
	objectName, err := parseURL(r.URL.Path)
	if err != nil {
		errStr := fmt.Sprintf("%s parseURL error: %s", reqID, err)
		http.Error(w, errStr, http.StatusBadRequest)
		log.Printf(errStr)
		return
	}

	fileExt := filepath.Ext(objectName.path)
	if fileExt != ".gz" && fileExt != ".tgz" && fileExt != ".bz2" && fileExt != ".xz" {
		errStr := fmt.Sprintf("%s decompress doest not support %s extension", reqID, fileExt)
		http.Error(w, errStr, http.StatusBadRequest)
		log.Printf(errStr)
		return
	}

	reqURL := fmt.Sprintf("%s/download/%s/%s", c.cacheServerURL, objectName.bucket, objectName.path)
	res, err := downloadURL(ctx, reqURL)
	if err != nil {
		errStr := fmt.Sprintf("%s, downloadURL error: %s", reqID, err)
		http.Error(w, errStr, http.StatusInternalServerError)
		log.Printf(errStr)
		return
	}

	if err := decompressResponseToBody(ctx, res, fileExt, w); err != nil {
		log.Printf("%s, decompressResponseToBody failed: %s", reqID, err)
	}
}

// decopmressResponseToBody decompress content from res responding body and save to w response body.
func decompressResponseToBody(ctx context.Context, res *http.Response, fileExt string, w http.ResponseWriter) error {
	switch fileExt {
	case ".tgz":
		fallthrough
	case ".gz":
		if err := decompressGZIPToBody(ctx, res, w); err != nil {
			return fmt.Errorf("gzip decompression error: %w", err)
		}
	case ".bz2":
		if err := decompressBZIP2ToBody(ctx, res, w); err != nil {
			return fmt.Errorf("bzip2 decompression error: %w", err)
		}
	case ".xz":
		if err := decompressXZToBody(ctx, res, w); err != nil {
			return fmt.Errorf("xz decompression error: %w", err)
		}

	default:
		err := fmt.Errorf("decompress doest not support %s extension", fileExt)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return err
	}
	return nil
}

func decompressGZIPToBody(ctx context.Context, res *http.Response, w http.ResponseWriter) error {
	dReader, err := gzip.NewReader(res.Body)
	defer dReader.Close()
	if err != nil {
		err := fmt.Errorf("gzip reader error: %w", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return err
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Accept-Ranges", "bytes")
	rMem, err := io.ReadAll(dReader)
	if err != nil {
		err := fmt.Errorf(".gz ReadAll failed: %w", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return err
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(rMem)))
	w.WriteHeader(http.StatusOK)

	n, err := w.Write(rMem)
	if err != nil {
		return fmt.Errorf("write to client failed at byte %v: %w", n, err)
	}
	return nil
}

func decompressBZIP2ToBody(ctx context.Context, res *http.Response, w http.ResponseWriter) error {
	// compress/bzip2 does not have writer and is a Reader
	// https://pkg.go.dev/github.com/dsnet/compress/bzip2 has writer. It's reader is also a ReadCloser
	// If we move to dsnet one we can reduce the duplicated code since all 3 cases are now ReadCloser
	dReader := bzip2.NewReader(res.Body)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Accept-Ranges", "bytes")
	rMem, err := io.ReadAll(dReader)
	if err != nil {
		err := fmt.Errorf("bzip2 ReadAll error: %w", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return err
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(rMem)))
	w.WriteHeader(http.StatusOK)
	n, err := w.Write(rMem)
	if err != nil {
		return fmt.Errorf(".gz write to client failed at byte %v: %s", n, err)
	}
	return nil
}

func decompressXZToBody(ctx context.Context, res *http.Response, w http.ResponseWriter) error {
	dReader, err := xz.NewReader(res.Body)
	if err != nil {
		err := fmt.Errorf("xz reader error: %w", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return err
	}

	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Type", "application/octet-stream")
	rMem, err := io.ReadAll(dReader)
	if err != nil {
		err := fmt.Errorf("xz ReadAll error: %w", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return err
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(rMem)))
	w.WriteHeader(http.StatusOK)

	n, err := w.Write(rMem)
	if err != nil {
		return fmt.Errorf(".gz write to client failed at byte %v: %w", n, err)
	}
	return nil
}
