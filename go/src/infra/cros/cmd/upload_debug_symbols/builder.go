// Copyright 2021 The Chromium OS Authors. All rights reserved. Use of this
// source code is governed by a BSD-style license that can be found in the
// LICENSE file.

// Package main implements a distributed worker model for uploading debug
// symbols to the crash service. This package will be called by recipes through
// CIPD and will perform the buisiness logic of the builder. TODO(b/197010274):
// Add meaningful logging, with timing, to builder.
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"infra/cros/internal/gs"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	lgs "go.chromium.org/luci/common/gcloud/gs"
)

const (
	// Default server URLs for the crash service.
	prodUploadUrl    = "https://prod-crashsymbolcollector-pa.googleapis.com/v1"
	stagingUploadUrl = "https://staging-crashsymbolcollector-pa.googleapis.com/v1"
	// Time in milliseconds to sleep before retrying the task.
	sleepTimeMs = 100

	// Values and explanations extracted from chromite. The crash server rejects
	// files that are bigger than 1GB.
	crashfileSizeLimit = 1024 * 1024 * 1024
	// Give ourselves a little breathing room from what the server expects.
	fileSizeLimit = crashfileSizeLimit - (10 * 1024 * 1024)
)

// Variable name formmating comes from API definition.
type apiSymbolFileDefinition struct {
	DebugFile string `json:"debug_file"`
	DebugId   string `json:"debug_id"`
}

type uniqueUploadInformation struct {
	UploadUrl string `json:"uploadUrl"`
	UploadKey string `json:"uploadKey"`
}

// taskConfig will contain the information needed to complete the upload task.
type taskConfig struct {
	symbolPath  string
	debugFile   string
	debugId     string
	dryRun      bool
	shouldSleep bool
}

type uploadDebugSymbols struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	gsPath      string
	workerCount uint64
	retryQuota  uint64
	isStaging   bool
	dryRun      bool
}

type httpUploadClient interface {
	Do(req *http.Request) (*http.Response, error)
}

var (
	Client   httpUploadClient
	crashUrl string
	// TODO(juhaurta): This is a legit key. delete this so that we are not
	// exposing this.
	// REMOVE
	apiKey string
)

// TODO(b/197010274): add function to strip CFI lines if file is too large

func httpRequest(url, httpRequestType string, data io.Reader, headers http.Header) (*http.Response, error) {
	request, err := http.NewRequest(httpRequestType, url, data)
	if err != nil {
		return nil, err
	}
	request.Header = headers
	response, err := Client.Do(request)
	if err != nil {
		return nil, err
	}
	response, err = handleResponse(response)
	if err != nil {
		// TODO(juahurta): return response and the error then build message in the aggregator.
		return nil, err
	}
	return response, nil
}

func handleResponse(response *http.Response) (*http.Response, error) {
	if response.StatusCode > 399 {
		// TODO(b/197010274): Add logging here to show http request
		// obsfusicate the api key in the response.header.request.URL and create
		// error. This is is going to require prtining out the response in full to
		// see where that's even stored.

		// TODO(juahurta): return an error with this showing that the http request
		// failed.
		// maybe print something like Connection to storage.googleapis.com FAILED or
		// prod-crashsymbolcollector-pa.googleapis.com FAILED
		//
		return response, nil
	}
	return response, nil
}

func createUploadUrl(uploadInfo *uniqueUploadInformation) error {
	response, err := httpRequest(fmt.Sprintf(crashUrl+"/uploads:create?key=%s", apiKey), http.MethodPost, strings.NewReader(""), nil)
	if err != nil {
		return err
	}
	if response == nil {
		return err
	}

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	err = json.Unmarshal(body, &uploadInfo)
	if err != nil {
		return err
	}

	return nil
}

func sendSymbolToCrash(symbolPath, uploadUrl string) error {
	// Send PUT request with file
	file, err := os.Open(symbolPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = httpRequest(uploadUrl, http.MethodPut, file, nil)
	if err != nil {
		return err
	}
	return nil
}

func completeUpload(uploadKey string, task taskConfig) error {
	type completeUploadBody struct {
		SymbolId apiSymbolFileDefinition `json:"symbol_id"`
	}

	bodyInfo := completeUploadBody{
		apiSymbolFileDefinition{
			task.debugFile,
			task.debugId,
		},
	}

	body, err := json.Marshal(bodyInfo)
	if err != nil {
		return err
	}

	_, err = httpRequest(fmt.Sprintf(crashUrl+"/uploads/%s:complete?key=%s", uploadKey, apiKey), http.MethodPost, bytes.NewReader(body), nil)
	if err != nil {
		return err
	}

	return nil
}

// upload will perform the upload of the symbol file to the crash service.
// Making this function a variable will allow us to mock it easier.
func upload(task *taskConfig) bool {
	// TODO(juahurta): swap this to be a message we keep aggregating on
	fmt.Printf("Uploading %s\n", task.debugFile)

	// TODO(juahurta): Print out message of what it would do
	if task.dryRun {
		return true
	}

	var uploadInfo uniqueUploadInformation
	err := createUploadUrl(&uploadInfo)
	if err != nil {
		// TODO(juahurta): Print err
		return false
	}

	err = sendSymbolToCrash(task.symbolPath, uploadInfo.UploadUrl)
	if err != nil {
		// TODO(juahurta): Print err
		return false
	}

	fmt.Printf("Completing file upload.\n")
	err = completeUpload(uploadInfo.UploadKey, *task)
	if err != nil {
		// TODO(juahurta): Print err
		return false
	}

	return true
}

// getFilename takes a file path, relative or full, and returns the filename.
func getFilename(filePath string) (string, error) {
	basePath := filepath.Base(filePath)

	if basePath == "." {
		return filePath, fmt.Errorf("error: given filepath %s is invalid", filePath)
	}

	return basePath, nil
}

func getCmdUploadDebugSymbols(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "upload <options>",
		ShortDesc: "Upload debug symbols to crash.",
		CommandRun: func() subcommands.CommandRun {
			b := &uploadDebugSymbols{}
			b.authFlags = authcli.Flags{}
			b.authFlags.Register(b.GetFlags(), authOpts)
			b.Flags.StringVar(&b.gsPath, "gs-path", "", ("[Required] Url pointing to the GS " +
				"bucket storing the tarball."))
			b.Flags.Uint64Var(&b.workerCount, "worker-count", 64, ("Number of worker threads" +
				" to spawn."))
			b.Flags.Uint64Var(&b.retryQuota, "retry-count", 200, ("Number of total upload retries" +
				" allowed."))
			b.Flags.BoolVar(&b.isStaging, "is-staging", false, ("Specifies if the builder" +
				" should push to the staging crash service or prod."))
			b.Flags.BoolVar(&b.dryRun, "dry-run", false, ("Specified whether network" +
				" operations should be dry ran."))
			return b
		}}
}

// generateClient handles the authentication of the user then generation of the
// client to be used by the gs module.
func generateClient(ctx context.Context, authOpts auth.Options) (*gs.ProdClient, error) {
	fmt.Printf("Generating authenticated client for Google Storage access.\n")
	authedClient, err := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts).Client()
	if err != nil {
		return nil, err
	}

	gsClient, err := gs.NewProdClient(ctx, authedClient)
	if err != nil {
		return nil, err
	}
	return gsClient, err
}

// downloadTgz will download the tarball from google storage which contains all
// of the symbol files to be uploaded. Once downloaded it will return the local
// filepath to tarball.
func downloadTgz(client gs.Client, gsPath, tgzPath string) error {
	fmt.Printf("Downloading compressed symbols from %s and storing in %s\n", gsPath, tgzPath)
	return client.Download(lgs.Path(gsPath), tgzPath)
}

// unzipTgz will take the local path of the fetched tarball and then unpack it.
// It will then return a list of file paths pointing to the unpacked symbol
// files.
func unzipTgz(inputPath, outputPath string) error {
	fmt.Printf("Uncompressing files from %s and storing %s\n", inputPath, outputPath)
	srcReader, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer srcReader.Close()

	destWriter, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer destWriter.Close()

	gzipReader, err := gzip.NewReader(srcReader)
	if err != nil {
		return err
	}
	defer gzipReader.Close()

	_, err = io.Copy(destWriter, gzipReader)

	return err
}

// unpackTarball will take the local path of the fetched tarball and then unpack
// it. It will then return a list of file paths pointing to the unpacked symbol
// files. Searches for .so.sym files.
func unpackTarball(inputPath, outputDir string) ([]string, error) {
	fmt.Printf("Untarring files from %s and storing symbols in %s\n", inputPath, outputDir)
	retArray := []string{}

	// Open locally stored .tar file.
	srcReader, err := os.Open(inputPath)
	if err != nil {
		return nil, err
	}
	defer srcReader.Close()

	tarReader := tar.NewReader(srcReader)

	// Iterate through the tar file saving only the debug symbols.
	for {
		header, err := tarReader.Next()
		// End of file reached, terminate the loop smoothly.
		if err == io.EOF {
			break
		}
		// An error occurred fetching the next header.
		if err != nil {
			return nil, err
		}
		// The header indicates it's a file. Store and save the file if it is a
		// symbol file.
		if header.FileInfo().Mode().IsRegular() {
			// Check if the file is a symbol file.
			filename, err := getFilename(header.Name)
			if err != nil {
				return nil, err
			}
			if filepath.Ext(filename) != ".sym" {
				continue
			}

			destFilePath := filepath.Join(outputDir, filename)
			destFile, err := os.Create(destFilePath)
			if err != nil {
				return nil, err
			}

			retArray = append(retArray, destFilePath)

			// Write contents of the symbol file to local storage.
			_, err = io.Copy(destFile, tarReader)
			if err != nil {
				return nil, err
			}
		}
	}

	return retArray, err
}

// generateConfigs will take a list of strings with containing the paths to the
// unpacked symbol files. It will return a list of generated task configs
// alongside the communication channels to be used.
func generateConfigs(symbolFiles []string, retryQuota uint64, dryRun bool) ([]taskConfig, error) {
	fmt.Printf("Generating %d task configs\n", len(symbolFiles))
	// The task should only sleep on retry.
	shouldSleep := false

	tasks := make([]taskConfig, len(symbolFiles))

	// Generate task configurations.
	for index, filepath := range symbolFiles {
		var debugId string

		// debugFile is used in the body of the call to the crash service.
		debugFilename, err := getFilename(filepath)
		if err != nil {
			return nil, err
		}

		// Get id from from the first line of the file.
		file, err := os.Open(filepath)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		lineScanner := bufio.NewScanner(file)

		if lineScanner.Scan() {
			line := strings.Split(lineScanner.Text(), " ")

			// 	The first line of the syms file will read like:
			// 	  MODULE Linux arm F4F6FA6CCBDEF455039C8DE869C8A2F40 blkid
			if len(line) != 5 {
				return nil, fmt.Errorf("error: incorrect first line format for symbol file %s", debugFilename)
			}

			debugId = strings.ReplaceAll(line[3], "-", "")
		}
		err = file.Close()
		if err != nil {
			return nil, err
		}

		tasks[index] = taskConfig{filepath, debugFilename, debugId, dryRun, shouldSleep}
	}

	// Filter out already uploaded debug symbols.
	tasks, err := batchCheckIfSymbolFileUploaded(tasks, dryRun)
	if err != nil {
		return nil, err
	}
	fmt.Printf("%d of %d symbols were duplicates. %d symbols will be sent for upload.\n", (len(symbolFiles) - len(tasks)), len(symbolFiles), len(tasks))

	return tasks, nil
}

// filterTasksAlreadyUploaded will send a batch request to the crash service for
// file upload status. It will then filter out symbols that have already been
// uploaded, reducing our upload time.
// Variable name formatting comes from API definition.
func batchCheckIfSymbolFileUploaded(tasks []taskConfig, dryRun bool) ([]taskConfig, error) {
	type apiSymbolFileDefinition struct {
		DebugFile string `json:"debug_file"`
		DebugId   string `json:"debug_id"`
	}
	fmt.Printf("Filtering out previously uploaded symbol files.\n")

	if dryRun {
		// Print out what would've happened.
		return tasks, nil
	}

	// These structs are used in the interactions with the crash API.
	type apiBody struct {
		SymbolIds []apiSymbolFileDefinition `json:"symbol_ids"`
	}
	type responseStatusPair struct {
		SymbolId apiSymbolFileDefinition `json:"symbol_ids"`
		Status   string                  `json:"status"`
	}
	type responseBody struct {
		Pairs []responseStatusPair `json:"pairs"`
	}

	var responseInfo responseBody
	symbols := apiBody{SymbolIds: []apiSymbolFileDefinition{}}

	// Generate body for api call.
	for _, task := range tasks {
		symbols.SymbolIds = append(symbols.SymbolIds, apiSymbolFileDefinition{task.debugFile, task.debugId})
	}
	postBody, err := json.Marshal(symbols)
	if err != nil {
		return nil, err
	}
	response, err := httpRequest(crashUrl+"/symbols:checkStatuses", http.MethodPost, bytes.NewReader(postBody), nil)
	if err != nil {
		return nil, err
	}

	// Parse the response from the API.
	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	err = json.Unmarshal(body, &responseInfo)
	if err != nil {
		return nil, err
	}

	// Convert to map for easier filtering.
	responseMap := make(map[string]string)

	for _, pair := range responseInfo.Pairs {
		responseMap[pair.SymbolId.DebugFile] = pair.Status
	}

	// Return a list of tasks that include the non-uploaded symbol files only.
	filtered := []taskConfig{}
	for _, task := range tasks {
		if responseMap[task.debugFile] != "FOUND" {
			filtered = append(filtered, task)
		}
	}

	return filtered, nil
}

// uploadSymbols is the main loop that will spawn goroutines that will handle
// the upload tasks. Should its worker fail it's upload and we have retries
// left, send the task to the end of the channel's buffer.
func uploadSymbols(tasks []taskConfig, maximumWorkers, retryQuota uint64,
	isStaging, dryRun bool) (int, error) {
	fmt.Printf("Uploading symbols:\n")
	// Number of tasks to process.
	tasksLeftToComplete := uint64(len(tasks))

	// If there are less tasks to complete than allotted workers, reduce the
	// worker count.
	if maximumWorkers > tasksLeftToComplete {
		maximumWorkers = tasksLeftToComplete
	}

	// This buffered channel will act as a queue for us to pull tasks from.
	taskQueue := make(chan taskConfig, tasksLeftToComplete)

	// Fill channel with tasks.
	for _, task := range tasks {
		taskQueue <- task
	}

	// currentWorkerCount will track how many workers are.
	currentWorkerCount := uint64(0)

	var waitgroup sync.WaitGroup

	// This is the main driver loop for the distributed worker design.
	for {
		// All tasks have been completed, close the channel and exit the loop.
		if tasksLeftToComplete == 0 {
			// Close the task queue.
			close(taskQueue)
			// Wait for all goroutines to finish then exit function.
			// All goroutines should be done by now but this is here just in case.
			waitgroup.Wait()
			return 0, nil
		}

		// Exceeded the allotted number of retries.
		if retryQuota == 0 {
			return 1, fmt.Errorf("error: too many retries taken")
		}

		if currentWorkerCount >= maximumWorkers {
			continue
		}

		// Perform a non-blocking check for a task in the queue.
		select {
		// If there is a task in the queue, create a worker to handle it.
		case task := <-taskQueue:
			atomic.AddUint64(&currentWorkerCount, uint64(1))
			waitgroup.Add(1)

			// Spawn a worker to handle the task.
			go func() {
				defer waitgroup.Done()
				if task.shouldSleep {
					time.Sleep(time.Second)
				}
				uploadSuccessful := upload(&task)

				// If the task failed, toss the task to the end of the queue.
				if !uploadSuccessful {
					task.shouldSleep = true
					taskQueue <- task
					// Decrement the retryQuota we have left.
					atomic.AddUint64(&retryQuota, ^uint64(0))
				} else {
					// If the worker completed the task successfully, decrement the
					// tasksLeftToComplete counter.
					atomic.AddUint64(&tasksLeftToComplete, ^uint64(0))
				}
				// Remove a worker from the current pool.
				atomic.AddUint64(&currentWorkerCount, ^uint64(0))
			}()
		default:
			continue
		}
	}
}

// validate checks the values of the required flags and returns an error they
// aren't populated. Since multiple flags are required, the error message may
// include multiple error statements.
func (b *uploadDebugSymbols) validate() error {
	errStr := ""
	if b.gsPath == "" {
		errStr = "error: -gs-path value is required.\n"
	}
	if strings.HasPrefix(b.gsPath, "gs://") {
		errStr = fmt.Sprint(errStr, "error: -gs-path must point to a google storage location. E.g. gs://some-bucket/debug.tgz")
	}
	if strings.HasSuffix(b.gsPath, "debug.tgz") {
		errStr = fmt.Sprint(errStr, "error: -gs-path must point to a debug.tgz file.")
	}
	if b.workerCount <= 0 {
		errStr = fmt.Sprint(errStr, "error: -worker-count value must be greater than zero.\n")
	}
	if b.retryQuota == 0 {
		errStr = fmt.Sprint(errStr, "error: -retry-count value may not be zero.\n")
	}

	if errStr != "" {
		return fmt.Errorf(errStr)
	}
	return nil
}

// Run is the function to be called by the CLI execution. TODO(b/197010274):
// Move business logic into a separate function so Run() can be tested fully.
func (b *uploadDebugSymbols) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	// Set the global client to net/http's implementation.
	Client = &http.Client{}
	if b.isStaging {
		crashUrl = stagingUploadUrl
	} else {
		crashUrl = prodUploadUrl
	}

	// Generate authenticated http client.
	ctx := context.Background()
	authOpts, err := b.authFlags.Options()
	if err != nil {
		log.Fatal(err)
	}
	client, err := generateClient(ctx, authOpts)
	if err != nil {
		log.Fatal(err)
	}
	// Create local dir and file for tarball to live in.
	workDir, err := ioutil.TempDir("", "tarball")
	fmt.Printf("Creating working folder at %s\n", workDir)
	if err != nil {
		log.Fatal(err)
	}
	symbolDir, err := ioutil.TempDir(workDir, "symbols")
	if err != nil {
		log.Fatal(err)
	}

	tgzPath := filepath.Join(workDir, "debug.tgz")
	tarbalPath := filepath.Join(workDir, "debug.tar")
	defer os.RemoveAll(workDir)

	err = downloadTgz(client, b.gsPath, tgzPath)
	if err != nil {
		log.Fatal(err)
	}

	err = unzipTgz(tgzPath, tarbalPath)
	if err != nil {
		log.Fatal(err)
	}

	symbolFiles, err := unpackTarball(tarbalPath, symbolDir)
	if err != nil {
		log.Fatal(err)
	}

	tasks, err := generateConfigs(symbolFiles, b.retryQuota, b.dryRun)
	if err != nil {
		log.Fatal(err)
	}

	retcode, err := uploadSymbols(tasks, b.workerCount, b.retryQuota, b.isStaging, b.dryRun)

	if err != nil {
		log.Fatal(err)
	}
	// TODO(b/197010274): remove skeleton code. Return:
	//    0: Success, all symbols uploaded.
	//    1: Failure, more failures occurred than retries were allotted
	return retcode
}
