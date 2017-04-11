// +build windows

package main

import (
	"context"
	"os"
	"syscall"

	"github.com/luci/luci-go/common/logging"
)

func getFs(ctx context.Context, filename string) (uint64, error) {
	var err error
	var file *os.File

	file, err = os.OpenFile(filename)
	if err != nil {
		logging.Errorf(ctx, "Failed to open file '%s': %v", filename, err)
		return 0, err
	}
	defer func() {
		if err = file.Close(); err != nil {
			logging.Errorf(ctx, "Failed to close file '%s': %v", filename, err)
		}
	}()

	handle := file.Fd()
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &info); err != nil {
		logging.Errorf(ctx, "Failed to get FileInformation for file '%s': %v", filename, err)
		return 0, err
	}

	return info.VolumeSerialNumber, nil
}
