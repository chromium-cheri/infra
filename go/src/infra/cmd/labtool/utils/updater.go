package utils

import (
	"context"
	"encoding/csv"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"go.chromium.org/chromiumos/infra/proto/go/asset"

	fleet "infra/appengine/cros/lab_inventory/api/v1"
)

// Updater is used to asynchronously update to datastore and write logs while
// doing so. This helps to save work and restart the application in case an update
// fails
type Updater struct {
	dtChannel  chan *asset.ChopsAsset // Used to send asset data
	logFileLog *csv.Writer            // Log for all the input data received
	logFileRes *csv.Writer            // Log for all the input data with success/failure
	logFileLoc string                 // Directory to save all the logs to
	client     fleet.InventoryClient  // RPC client
	ctx        context.Context
	wg         sync.WaitGroup // Used to sync updater thread
}

// Create a new updater
func NewUpdater(ctx context.Context, c fleet.InventoryClient, logDir string) (u *Updater, err error) {
	// Logfiles are prefixed with timestamp
	timestamp := time.Now().Format(TimeFormat)
	logFile := filepath.Join(logDir, timestamp+"-log")
	resFile := filepath.Join(logDir, timestamp+"-res")

	logfileLog, err := os.Create(logFile)
	logfileRes, err := os.Create(resFile)

	if err != nil {
		return nil, err
	}

	channel := make(chan *asset.ChopsAsset, 10)

	u = &Updater{
		logFileLog: csv.NewWriter(logfileLog),
		logFileRes: csv.NewWriter(logfileRes),
		client:     c,
		dtChannel:  channel,
		logFileLoc: logDir,
		ctx:        ctx,
	}

	// Update waitgroup before starting the routine
	u.wg.Add(1)
	go u.updateRoutine()
	return
}

// AddAsset asynchronously adds asset
func (u *Updater) AddAsset(assetList []*asset.ChopsAsset) {
	defer u.logFileLog.Flush()
	for _, a := range assetList {
		// Write input log and then update the channel
		csvAsset := AssetToStringList(a)
		u.logFileLog.Write(csvAsset)
		u.dtChannel <- a
	}
}

// Close terminates the Updater object
func (u *Updater) Close() {
	close(u.dtChannel)
	u.wg.Wait()
	u.logFileLog.Flush()
	u.logFileRes.Flush()
	logs, err := ListLogs(u.logFileLoc)
	if err == nil && len(logs) > 0 {
		sort.Sort(logs)
		PrintLogStatsAndResult(logs[0], 0)
	}
}

/* updateRoutine does the following
*  1. Collects all available assets from dtChannel
*  2. Queries if any of the assets are available on the database
*  3. Adds the assets that are not available on the database
*  4. Updates the assets that exist on the database
*  5. Writes the results to the log
 */
func (u *Updater) updateRoutine() {
	for {
		a, ok := <-u.dtChannel
		if !ok {
			// If the channel is closed. Exit the routine
			u.wg.Done()
			return
		}
		all := make(map[string]*asset.ChopsAsset)
		all[a.GetId()] = a
		// Collect all the available assets on the channel
		for i := 0; i < len(u.dtChannel); i++ {
			a = <-u.dtChannel
			all[a.GetId()] = a
		}

		// Check if any of the assets exist in the inventory
		idInput := &fleet.AssetIDList{
			Id: []string{},
		}
		for id, _ := range all {
			idInput.Id = append(idInput.Id, id)
		}
		getRes, err := u.client.GetAsset(u.ctx, idInput)
		if err != nil {
			// RPC Error?
			for _, ast := range all {
				u.logResults(false, ast, nil, err.Error())
			}
			continue
		}

		// Collect non-existing assets and add them to the inventory
		addInput := &fleet.AssetList{
			Asset: []*asset.ChopsAsset{},
		}
		for _, ast := range getRes.Failed {
			addInput.Asset = append(addInput.Asset, all[ast.Asset.GetId()])
		}
		addRes, err := u.client.AddAsset(u.ctx, addInput)
		if err != nil {
			for _, ast := range addInput.Asset {
				u.logResults(false, ast, nil, err.Error())
			}
		}
		// Write to log for both sucessfull and failed transactions
		for _, ast := range addRes.Passed {
			u.logResults(true, ast.Asset, nil, ast.ErrorMsg)
		}
		for _, ast := range addRes.Failed {
			u.logResults(true, ast.Asset, nil, ast.ErrorMsg)
		}

		// Update existing assets to the new locations
		updateInput := &fleet.AssetList{
			Asset: []*asset.ChopsAsset{},
		}
		// map 'update' to store the existing asset location
		update := make(map[string]*asset.ChopsAsset)
		for _, ast := range getRes.Passed {
			// Using map 'all' to assign new asset locations
			updateInput.Asset = append(updateInput.Asset, all[ast.Asset.GetId()])
			update[ast.Asset.GetId()] = ast.Asset
		}
		updateRes, err := u.client.UpdateAsset(u.ctx, updateInput)
		if err != nil {
			// RPC Err?
			for _, ast := range updateInput.Asset {
				u.logResults(false, update[ast.GetId()], all[ast.GetId()], err.Error())
			}
			// Nothing left to do
			continue
		}
		// Write to log for both sucessfull and failed transactions
		for _, ast := range updateRes.Passed {
			u.logResults(true, update[ast.Asset.GetId()], all[ast.Asset.GetId()], "")
		}
		for _, ast := range updateRes.Failed {
			u.logResults(false, update[ast.Asset.GetId()], all[ast.Asset.GetId()], ast.ErrorMsg)
		}
	}
}

// Writes log to results log. First entry is Success/Failure, followed by a
// single asset-location entry if the asset was added or two asset-loaction
// entries if the asset was moved.
func (u *Updater) logResults(success bool, a, b *asset.ChopsAsset, err string) {
	defer u.logFileRes.Flush()
	status := []string{"Success"}
	if !success {
		status = []string{"Failure"}
	}
	if a != nil {
		status = append(status, AssetToStringList(a)...)
	}
	if b != nil {
		status = append(status, AssetToStringList(b)...)
	}
	if a != nil || b != nil {
		status = append(status, err)
		u.logFileRes.Write(status)
	}
}
