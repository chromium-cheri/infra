// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Represents the CLI command grouping
package cli

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.chromium.org/chromiumos/test/provision/v2/cros-provision/constants"

	"github.com/golang/protobuf/jsonpb"

	"go.chromium.org/chromiumos/config/go/test/api"
)

// var statusToResult = map[api.InstallResponse_Status]api.InstallFailure_Reason{
// 	api.InstallResponse_STATUS_INVALID_REQUEST:                        api.InstallFailure_REASON_INVALID_REQUEST,
// 	api.InstallResponse_STATUS_DUT_UNREACHABLE_PRE_PROVISION:          api.InstallFailure_REASON_DUT_UNREACHABLE_PRE_PROVISION,
// 	api.InstallResponse_STATUS_DOWNLOADING_IMAGE_FAILED:               api.InstallFailure_REASON_DOWNLOADING_IMAGE_FAILED,
// 	api.InstallResponse_STATUS_PROVISIONING_TIMEDOUT:                  api.InstallFailure_REASON_PROVISIONING_TIMEDOUT,
// 	api.InstallResponse_STATUS_PROVISIONING_FAILED:                    api.InstallFailure_REASON_PROVISIONING_FAILED,
// 	api.InstallResponse_STATUS_DUT_UNREACHABLE_POST_PROVISION:         api.InstallFailure_REASON_DUT_UNREACHABLE_POST_PROVISION,
// 	api.InstallResponse_STATUS_UPDATE_FIRMWARE_FAILED:                 api.InstallFailure_REASON_UPDATE_FIRMWARE_FAILED,
// 	api.InstallResponse_STATUS_FIRMWARE_MISMATCH_POST_FIRMWARE_UPDATE: api.InstallFailure_REASON_FIRMWARE_MISMATCH_POST_FIRMWARE_UPDATE,
// 	api.InstallResponse_STATUS_DUT_UNREACHABLE_POST_FIRMWARE_UPDATE:   api.InstallFailure_REASON_DUT_UNREACHABLE_POST_FIRMWARE_UPDATE,
// 	api.InstallResponse_STATUS_UPDATE_MINIOS_FAILED:                   api.InstallFailure_REASON_UPDATE_MINIOS_FAILED,
// 	api.InstallResponse_STATUS_POST_PROVISION_SETUP_FAILED:            api.InstallFailure_REASON_POST_PROVISION_SETUP_FAILED,
// 	api.InstallResponse_STATUS_CLEAR_TPM_FAILED:                       api.InstallFailure_REASON_CLEAR_TPM_FAILED,
// 	api.InstallResponse_STATUS_STABLIZE_DUT_FAILED:                    api.InstallFailure_REASON_STABLIZE_DUT_FAILED,
// 	api.InstallResponse_STATUS_INSTALL_DLC_FAILED:                     api.InstallFailure_REASON_INSTALL_DLC_FAILED,
// 	api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED:             api.InstallFailure_REASON_PRE_PROVISION_SETUP_FAILED,
// 	api.InstallResponse_STATUS_IMAGE_MISMATCH_POST_PROVISION_UPDATE:   api.InstallFailure_REASON_IMAGE_MISMATCH_POST_PROVISION_UPDATE,
// }

// CLI command executed the provisioning as a CLI
type CLICommand struct {
	logFileName string
	log         *log.Logger
	inputFile   string
	inputProto  *api.CrosProvisionRequest
	outputFile  string
	flagSet     *flag.FlagSet
}

func NewCLICommand() *CLICommand {
	cc := &CLICommand{
		flagSet: flag.NewFlagSet("server", flag.ContinueOnError),
	}

	cc.flagSet.StringVar(&cc.logFileName, "log-path", constants.DefaultLogDirectory, fmt.Sprintf("Path to record execution logs. Default value is %s", constants.DefaultLogDirectory))
	cc.flagSet.StringVar(&cc.inputFile, "input", "", "Specify the request jsonproto input file. Provide service paths and ProvisionState.")
	cc.flagSet.StringVar(&cc.outputFile, "output", "", "Specify the response jsonproto output file. Empty placeholder file to provide result from provisioning the DUT.")
	return cc
}

func (cc *CLICommand) Is(group string) bool {
	return strings.HasPrefix(group, "c")
}

func (cc *CLICommand) Name() string {
	return "cli"
}

func (cc *CLICommand) Init(args []string) error {
	err := cc.flagSet.Parse(args)
	if err != nil {
		return err
	}

	cc.log, err = SetUpLog(cc.logFileName)
	if err != nil {
		return err
	}

	// TODO: enable this and get required info from metadata for connection (ex: al-dut address)
	// if err = cc.validate(); err != nil {
	// 	return err
	// }

	// cc.inputProto, err = common_utils.ParseCrosProvisionRequest(cc.inputFile)
	// if err != nil {
	// 	return fmt.Errorf("unable to parse CrosProvisionRequest proto: %s", err)
	// }

	return nil
}

// Logger returns the log
func (cc *CLICommand) Logger() *log.Logger {
	return cc.log
}

// validate checks if inputs are ok
func (cc *CLICommand) validate() error {
	if cc.inputFile == "" {
		return errors.New("input file not specified")
	}

	if cc.outputFile == "" {
		return errors.New("output file not specified")
	}
	return nil
}

func setupAdb(logger *log.Logger, addr string) (err error) {
	// Assumes the ADB port on the CrOS device is visible directly.
	// Note as this is a WIP there might be some adjustments needed here.
	adbConn := exec.Command("adb", "connect", fmt.Sprintf("%s:2244", addr)) // 2244 is the port where reverse ssh tunneling is set up
	out, err := adbConn.CombinedOutput()
	outStr := string(out)
	logger.Println(outStr)
	if err != nil {
		return fmt.Errorf("ADB Start failed. %s: %s", err, string(out))
	}

	// Even a failed connect doesn't return an err naturally. Need to process this better.
	if !strings.Contains(outStr, "connected to") {
		return fmt.Errorf("ADB Start failed.")
	}

	logger.Println("adb connection successful")

	// execute adb cmds as root
	output, err := executeCmd(logger, "adb", "root")
	if err != nil {
		logger.Printf("adb root failed: %s || %s", err, output)
		return err
	}

	return err
}

func CreateSnapshot(logger *log.Logger, srcImagePath string, targetImagePath string) (err error) {
	adbConn := exec.Command("./create_snapshot", fmt.Sprintf("--source=%s", srcImagePath), fmt.Sprintf("--target=%s", targetImagePath)) // 2244 is the port where reverse ssh tunneling is set up
	logger.Printf("executing: %s", strings.Join(adbConn.Args, " "))
	out, err := adbConn.CombinedOutput()
	if err != nil {
		logger.Printf(err.Error())
		logger.Printf("output: %s", string(out))
		return fmt.Errorf("Creating snapshot failed. %s: %s", err, string(out))
	}

	logger.Println("snapshot created successfully:", string(out))

	return err
}

func GetBootableSlot(logger *log.Logger) (string, error) {
	adbConn := exec.Command("adb", "shell", "getprop", "|", "grep", "slot") // 2244 is the port where reverse ssh tunneling is set up
	logger.Printf("executing: %s", strings.Join(adbConn.Args, " "))
	out, err := adbConn.CombinedOutput()
	outString := string(out)
	logger.Println(outString)
	if err != nil {
		logger.Printf(err.Error())
		logger.Println(outString)
		return "", fmt.Errorf("Getting slot failed. %s: %s", err, outString)
	}

	outList := strings.Split(outString, ":")
	if len(outList) < 2 {
		return "", fmt.Errorf("no valid slot found in: %s", outString)
	}
	slotStr := outList[len(outList)-1]

	logger.Printf("slotStr: %s", slotStr)

	if strings.Contains(slotStr, "a") {
		return "b", nil
	}
	if strings.Contains(slotStr, "b") {
		return "a", nil
	}

	return "", fmt.Errorf("no valid slot found in: %s", outString)
}

func CreateSnapshots(logger *log.Logger, srcImagePath string, targetImagePath string) (err error) {
	for _, eachDynamicPartition := range DynamicPartitions {
		src := srcImagePath + eachDynamicPartition + ".img"
		target := targetImagePath + eachDynamicPartition + ".img"
		if err := CreateSnapshot(logger, src, target); err != nil {
			logger.Printf("failed to create snapshot for src:%s, target:%s", src, target)
			return err
		}
	}

	logger.Printf("Creating snapshot succeeded")
	return nil
}

func teardownAdb(logger *log.Logger) error {
	adbdisconn := exec.Command("adb", "disconnect")
	if out, err := adbdisconn.CombinedOutput(); err != nil {
		return fmt.Errorf("ADB disconnect failed. %s: %s", err, string(out))
	}
	logger.Printf("adb disconnected!")
	return nil
}

var StaticPartitions = []string{"boot", "init_boot", "vbmeta", "vendor_boot"}

// TODO: Instead of parsing these, get these from misc_info.txt(should be in the build artifacts).
var DynamicPartitions = []string{"system", "product", "vendor", "system_ext", "system_dlkm"} // we can get this from misc_info.txt
var DutFolderPath = "/data/nbd/"

func PushAndDDStaticPartitions(logger *log.Logger, bootSlot string, targetImgPath string) error {
	for _, eachStatic := range StaticPartitions {
		output, err := executeCmd(logger, "adb", "push", fmt.Sprintf("%s%s.img", targetImgPath, eachStatic), "/data/")
		if err != nil {
			logger.Printf("adb push failed: %s || %s", err, output)
			return err
		}

		output, err = executeCmd(logger, "adb", "shell", "dd", fmt.Sprintf("if=/data/%s.img", eachStatic), fmt.Sprintf("of=/dev/block/by-name/%s_%s", eachStatic, bootSlot), "bs=4k", "conv=fsync")
		if err != nil {
			logger.Printf("dd failed: %s || %s", err, output)
			return err
		}
	}

	return nil
}

func PushTheDynamicSnapshots(logger *log.Logger) error {
	// Create the folder
	output, err := executeCmd(logger, "adb", "shell", "mkdir", "-p", DutFolderPath)
	if err != nil {
		logger.Printf("adb shell mkdir failed: %s || %s", err, output)
		return err
	}
	for _, eachDynamic := range DynamicPartitions {
		output, err := executeCmd(logger, "adb", "push", fmt.Sprintf("%s.patch", eachDynamic), DutFolderPath)
		if err != nil {
			logger.Printf("adb push failed for patches: %s || %s", err, output)
			return err
		}
	}

	return nil
}

func adbSnapshotctl(logger *log.Logger) error {
	output, err := executeCmd(logger, "adb", "shell", "snapshotctl", "apply-update", DutFolderPath)
	if err != nil {
		logger.Printf("adb snapshotctl failed: %s || %s", err, output)
		return err
	}
	return nil
}

func executeCmd(logger *log.Logger, cmdName string, cmdArgs ...string) (string, error) {
	cmd := exec.Command(cmdName, cmdArgs...)
	logger.Printf("executing: '%s'", strings.Join(cmd.Args, " "))
	out, err := cmd.CombinedOutput()
	outString := string(out)
	if err != nil {
		return outString, fmt.Errorf("Cmd failed with err, out: %s || %s", err, string(out))
	}
	logger.Printf("cmd succeded!")
	logger.Printf("Cmd output: %s", outString)
	return outString, nil
}

func (cc *CLICommand) Run() error {
	logger := cc.log
	cc.log.Printf("Running CL mode for AL provision:")
	// TODO: Get the dutAddress from input. Hardcoded for now.
	dutAddr := "localhost" // put al dut ip address here
	cc.log.Printf("DutAddr found %s", dutAddr)

	err := setupAdb(logger, dutAddr)
	if err != nil {
		cc.log.Printf("setting up adb failed!")
		return fmt.Errorf("failed to connect to al dut through adb, %s", err)
	}
	cc.log.Printf("Dut Conn Established")

	defer teardownAdb(logger)

	// TODO: construct out proto
	//defer saveCLIOutput(cc.outputFile, out, cc.log)

	// TODO: Get these from the input proto/metadata. Hardcoded for now.
	srcImgPath := "./src_imgs/"
	targetImgPath := "./target_imgs/"

	err = CreateSnapshots(logger, srcImgPath, targetImgPath)
	if err != nil {
		return err
	}

	bootableSlot := ""
	bootableSlot, err = GetBootableSlot(logger)
	if err != nil {
		logger.Printf("error while getting bootable slot: %s", err.Error())
		return err
	}
	if bootableSlot == "" {
		return fmt.Errorf("bootable slot is empty!")
	} else {
		logger.Printf("bootable slot found: %s", bootableSlot)
	}

	err = PushTheDynamicSnapshots(logger)
	if err != nil {
		cc.log.Printf("pushing patches failed!")
		return fmt.Errorf("failed pushing dynamic snapshots, %s", err)
	}

	err = PushAndDDStaticPartitions(logger, bootableSlot, targetImgPath)
	if err != nil {
		cc.log.Printf("pushing static partitions failed!")
		return fmt.Errorf("failed pushing static partitions, %s", err)
	}

	err = adbSnapshotctl(logger)
	if err != nil {
		cc.log.Printf("snapshotctl failed!")
		return fmt.Errorf("snapshotctl failed, %s", err)
	}

	// reboot
	output, err := executeCmd(logger, "adb", "reboot")
	if err != nil {
		logger.Printf("adb reboot failed: %s || %s", err, output)
		return err
	}

	cc.log.Printf("Finished Successfuly!")
	return nil
}

// saveCLIOutput saves response to the output file.
func saveCLIOutput(outputPath string, out *api.CrosProvisionResponse, log *log.Logger) error {
	log.Printf("saveCLIOutput out:%s\n", out)
	if outputPath != "" && out != nil {
		log.Printf("saveCLIOutput outputPath:%s\n", outputPath)
		dir := filepath.Dir(outputPath)
		// Create the directory if it doesn't exist.
		if err := os.MkdirAll(dir, 0777); err != nil {
			log.Printf("MKDIR Error.")
			return fmt.Errorf("save output: fail to create directory for %q", outputPath)
		}
		w, err := os.Create(outputPath)
		if err != nil {
			log.Printf("Save File Error")
			return fmt.Errorf("save output: failed to create file %q", outputPath)
		}
		defer w.Close()

		marshaler := jsonpb.Marshaler{}
		if err := marshaler.Marshal(w, out); err != nil {

			log.Printf("Marshal Error")
			return fmt.Errorf("save output: failed to marshal output")
		}
	} else {
		log.Printf("saveCLIOutput NO OUTPATH")
	}
	return nil
}
