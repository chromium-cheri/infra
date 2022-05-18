package common

import (
	"path/filepath"
	"runtime"
)

func Python3(path string) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(path, "bin", "python3.exe")
	}
	return filepath.Join(path, "bin", "python3")
}

func Python3VENV(path string) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(path, "Scripts", "python3.exe")
	}
	return filepath.Join(path, "bin", "python3")
}
