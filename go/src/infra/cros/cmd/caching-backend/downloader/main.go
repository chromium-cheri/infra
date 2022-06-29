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
	archiveServerPort = flag.String("port", "8080", "archive server listening port e.g 80, 8080")
	cacheServerURL    = flag.String("cache-server-url", "http://127.0.0.1:8082", "cache-server url e.g http://localhost:8082")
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
	//ctx = cancelOnSignals(ctx)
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
	mux.HandleFunc("/download/", c.downloadHandler)
	mux.HandleFunc("/extract/", c.extractHandler)
	mux.HandleFunc("/decompress/", c.decompressHandler)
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

	gsObject := c.gsClient.GetObject(bucket, object)

	switch r.Method {
	case http.MethodHead:
		if objAttr, err := c.getObjectAttrs(ctx, gsObject, w); err == nil {
			c.writeToHeader(objAttr, w)
		}
	case http.MethodGet:
		log.Printf("Run Download Get Method")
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

func (c *archiveServer) getObjectAttrs(ctx context.Context, gsObject gsObject, w http.ResponseWriter) (*storage.ObjectAttrs, error) {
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

func (c *archiveServer) getObjectReader(ctx context.Context, gsObject gsObject, r *http.Request) (io.ReadCloser, error) {
	var rc io.ReadCloser
	var err error

	for key, val := range r.Header {
		log.Println(key, val)
	}
	rc, err = gsObject.NewReader(ctx)
	if err != nil {
		return rc, fmt.Errorf("reader failed: %s", err)
	}
	return rc, nil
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

// extract Handler handles the /extract/bucket/path/to/file?file=filename requests.
// It extract tar file and return the target file content to body for GET method.
func (c *archiveServer) extractHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute*30)
	defer cancel()
	log.Printf("Run extract request: %s", r.URL.Path)
	_, bucket, object, err := c.parseURL(r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	queryFile := r.URL.Query().Get("file")
	switch r.Method {
	case http.MethodGet:
		if queryFile == "" {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, fmt.Sprintf("extract require file query. ?%s", r.URL.RawQuery))
			return
		}
		// Request archive file from nginx.
		reqURL := fmt.Sprintf("%s/download/%s/%s", c.cacheServerURL, bucket, object)
		log.Println("reqeust: ", reqURL)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			log.Println("Cannot create request", err)
			return
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, fmt.Sprintf("failed get from cache server: %s,\nmessage: %s", reqURL, err))
		} else {
			err := c.extractResponseToBody(ctx, res, queryFile, w)
			if err != nil {
				log.Println("extractFileToBody failed: ", err)
			}
		}

	default:
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, fmt.Sprintf("extract doest not support %s method", r.Method))
		log.Printf("extract does not support %s method", r.Method)
	}
}

// extractResponseToBody extract tar from res responding body and save target file to w response body.
func (c *archiveServer) extractResponseToBody(ctx context.Context, res *http.Response, filename string, w http.ResponseWriter) error {
	tarReader := tar.NewReader(res.Body)
	for {
		header, err := tarReader.Next()
		if err != nil {
			log.Println("tar reader failed to find target file. ", err)
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, fmt.Sprintf("tar reader failed to find target file.  %s", err))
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
	log.Printf("Run decompress request: %s", r.URL.Path)
	_, bucket, object, err := c.parseURL(r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	fileExt := filepath.Ext(object)
	switch r.Method {
	case http.MethodGet:
		// Request file from nginx.
		reqURL := fmt.Sprintf("%s/download/%s/%s", c.cacheServerURL, bucket, object)
		if fileExt != ".gz" && fileExt != ".tgz" && fileExt != ".bz2" && fileExt != ".xz" {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, fmt.Sprintf("decompress doest not support %s extension", fileExt))
			log.Printf("decompress does not support %s extension", fileExt)
			return
		}
		log.Println("reqeust: ", reqURL)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			log.Println("Cannot create request", err)
			return
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, fmt.Sprintf("failed get from cache server: %s,\nmessage: %s", reqURL, err))
		} else {
			err := c.decompressResponseToBody(ctx, res, object, w)
			if err != nil {
				log.Println("decompressResponseToBody failed: ", err)
			}
		}

	default:
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, fmt.Sprintf("decompress doest not support %s extension", fileExt))
		log.Printf("decompress does not support %s extension", fileExt)
	}
}

// decopmressResponseToBody decompress content from res responding body and save to w response body.
func (c *archiveServer) decompressResponseToBody(ctx context.Context, res *http.Response, filePath string, w http.ResponseWriter) error {
	fileExt := filepath.Ext(filePath)
	switch fileExt {
	case ".tgz":
		fallthrough
	case ".gz":
		dReader, err := gzip.NewReader(res.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			io.WriteString(w, fmt.Sprintf("gzip reader error: %s", err))
			return fmt.Errorf("gzip reader error: %s", err)
		}
		defer dReader.Close()
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Accept-Ranges", "bytes")
		w.WriteHeader(http.StatusOK)
		if _, err := io.Copy(w, dReader); err != nil {
			return fmt.Errorf("copy to body failed: %s", err)
		}
		return nil

	case ".bz2":
		//https://pkg.go.dev/compress/bzip2#NewReader
		//NewReader returns an io.Reader which decompresses bzip2 data from r.
		//If r does not also implement io.ByteReader, the decompressor may read more data than necessary from r.
		dReader := bzip2.NewReader(res.Body)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Accept-Ranges", "bytes")
		w.WriteHeader(http.StatusOK)
		if _, err := io.Copy(w, dReader); err != nil {
			return fmt.Errorf("copy to body failed: %s", err)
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
		w.WriteHeader(http.StatusOK)
		if _, err := io.Copy(w, dReader); err != nil {
			return fmt.Errorf("copy to body failed: %s", err)
		}
		return nil
	default:
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, fmt.Sprintf("decompress doest not support %s extension", fileExt))
		return fmt.Errorf("decompress does not support %s extension", fileExt)
	}
}
