package audit

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/asset"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/cros/lab_inventory/api/v1"
	"infra/cmd/labtool/site"
	"infra/cmd/labtool/utils"
	"infra/cmdsupport/cmdlib"
)

var ScannerCmd = &subcommands.Command{
	UsageLine: "sc -l lab",
	ShortDesc: "Audit using a barcode scanner",
	LongDesc:  "Connect the scanner and run the tool with defaults for location",
	CommandRun: func() subcommands.CommandRun {
		c := &bcScanner{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.Flags.StringVar(&c.lab, "l", "", "Default lab")
		c.Flags.StringVar(&c.state, "st", "DEPLOYED", "Default state {DEPLOYED|UNDEPLOYED}")
		c.Flags.StringVar(&c.aisle, "a", "", "Default aisle")
		c.Flags.StringVar(&c.row, "ro", "", "Default row")
		c.Flags.StringVar(&c.rack, "ra", "", "Default rack")
		c.Flags.StringVar(&c.shelf, "s", "", "Default Shelf")
		c.Flags.StringVar(&c.position, "p", "", "Default position")
		c.Flags.StringVar(&c.zone, "z", "", "Default Zone")
		// Attempt to use home dir for logs, failing which use /tmp
		home := "/tmp/labtool"
		home, _ = os.UserHomeDir()
		logdir := filepath.Join(home, ".labtool")
		c.Flags.StringVar(&c.logDir, "log-dir", logdir, `Dir to store logs. Two types of logs
are stored here. Logs with <timestamp>-log filename
store the asset-location inputs in order and this can
be re-run (see lrun tool). Logs with <timestamp>-res
filename store the results of datastore transactions.`)
		return c
	},
}

type bcScanner struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	logDir    string
	lab       string
	aisle     string
	row       string
	rack      string
	shelf     string
	position  string
	zone      string
	state     string
	updater   *utils.Updater
}

var currLoc *asset.Location

func (c *bcScanner) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.exec(a, args, env); err != nil {
		fmt.Println(err.Error())
		return 1
	}
	return 0
}

func (c *bcScanner) exec(a subcommands.Application, args []string, env subcommands.Env) (err error) {
	if c.lab == "" {
		//TODO: Use logger once log situation is fixed
		fmt.Println("Cannot run without any location defaults. Lab required")
		c.GetFlags().Usage()
		return nil
	}
	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    site.Prod.InventoryService,
		Options: site.DefaultPRPCOptions,
	})
	if _, err := os.Stat(c.logDir); os.IsNotExist(err) {
		err = os.Mkdir(c.logDir, 0777)
		if err != nil {
			return err
		}
	}
	u, err := utils.NewUpdater(ctx, ic, c.logDir)
	if err != nil {
		return err
	}
	c.updater = u
	go c.signalCatcher()
	c.parseLoop()
	return err
}

//List to collect assets into
var assetList []*asset.ChopsAsset

// parseLoop handles the data from the scanner
func (c *bcScanner) parseLoop() {
	u := c.updater
	scanner := bufio.NewScanner(os.Stdin)
	currLoc = c.defaultLocation()
	prompt()
	for scanner.Scan() {
		iput := scanner.Text()
		/* The four types of input that can be expected in this loop
		*  and the: actions taken are as follows
		*  1. Location input
		*      -> Send all the assets in assetList to updater
		*      -> Update the current location
		*      -> Reset the assetList
		*  2. Close
		*      -> Send all the assets in assetList to updater
		*      -> Close the updater
		*  3. Back
		*      -> Remove the last entry in assetList
		*  4. Asset Tag
		*      -> Any input that doesn't fit the other three options is
		*         considered as Asset tag and assetList updated
		 */
		if isLocation(iput) {
			currLoc = c.getLocation(iput)
			u.AddAsset(assetList)
			assetList = []*asset.ChopsAsset{}
		} else if isClose(iput) {
			if len(assetList) != 0 {
				u.AddAsset(assetList)
			}
			u.Close()
			return
		} else if isBack(iput) {
			if len(assetList) > 0 {
				prompt()
				last := assetList[len(assetList)-1]
				fmt.Println("- " + last.GetId())
				assetList = assetList[:len(assetList)-1]
			}
		} else if iput != "" {
			dev := &asset.ChopsAsset{
				Id:       iput,
				State:    asset.ChopsAsset_State(asset.ChopsAsset_State_value[c.state]),
				Location: currLoc,
			}
			assetList = append(assetList, dev)
		}
		prompt()
	}
}

func prompt() {
	fmt.Print("[" + currLoc.String() + "] ")
}

// getLocation attempts to parse the input string and return a Location object.
// Default location is updated with values from the string. This is done
// because the barcodes do not specify the complete location of the asset
func (c *bcScanner) getLocation(iput string) (loc *asset.Location) {
	loc = c.defaultLocation()
	// Extract lab if it exists
	for _, exp := range labs {
		labStr := exp.FindString(iput)
		if labStr != "" {
			loc.Lab = labStr
		}
	}
	// Extract row if it exists
	for _, exp := range rows {
		rowStr := exp.FindString(iput)
		if rowStr != "" {
			loc.Row = num.FindString(rowStr)
			break
		}
	}
	// Extract rack if it exists
	for _, exp := range racks {
		rackStr := exp.FindString(iput)
		if rackStr != "" {
			loc.Rack = num.FindString(rackStr)
			break
		}
	}
	// Extract position if it exists
	for _, exp := range hosts {
		positionStr := exp.FindString(iput)
		if positionStr != "" {
			loc.Position = num.FindString(positionStr)
			break
		}
	}
	return loc
}

/* Regular expressions to match various parts of the input string - START */

var locations = []*regexp.Regexp{
	regexp.MustCompile(`ROW[\d]*-RACK[\d]*-HOST[\d]*`),
	regexp.MustCompile(`chromeos[\d]*-row[\d]*-rack[\d]*-host[\d]*`),
}

var num = regexp.MustCompile(`[0-9]+`)

var labs = []*regexp.Regexp{
	regexp.MustCompile(`chromeos[\d]*`),
}

var rows = []*regexp.Regexp{
	regexp.MustCompile(`ROW[\d]*`),
	regexp.MustCompile(`row[\d]*`),
}

var racks = []*regexp.Regexp{
	regexp.MustCompile(`RACK[\d]*`),
	regexp.MustCompile(`rack[\d]*`),
}

var hosts = []*regexp.Regexp{
	regexp.MustCompile(`HOST[\d]*`),
	regexp.MustCompile(`host[\d]*`),
}

/* Regular expressions to match various parts of the input string - END */

// Determines if the input string describes a location
func isLocation(iput string) bool {
	for _, exp := range locations {
		if exp.MatchString(iput) {
			return true
		}
	}
	return false
}

// Determines if the input string describes close action
func isClose(iput string) bool {
	return iput == "%close"
}

// Determines if the input string describes back action
func isBack(iput string) bool {
	return iput == "%back"
}

func (c *bcScanner) defaultLocation() *asset.Location {
	return &asset.Location{
		Lab:      c.lab,
		Aisle:    c.aisle,
		Row:      c.row,
		Rack:     c.rack,
		Shelf:    c.shelf,
		Position: c.position,
		Zone:     c.zone,
	}
}

func (c *bcScanner) signalCatcher() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan)
	s := <-sigChan
	fmt.Println("Caught signal: ", s)
	if len(assetList) != 0 {
		c.updater.AddAsset(assetList)
	}
	c.updater.Close()
	os.Exit(0)
}
