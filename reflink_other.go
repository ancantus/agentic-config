//go:build !linux

package main

import (
	"errors"
	"os"
)

func reflinkSupported() bool { return false }

func reflinkCopy(src, dest string, mode os.FileMode) error {
	return errors.New("reflink not supported on this platform")
}
