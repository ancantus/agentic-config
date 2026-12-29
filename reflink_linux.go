package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// ficlone is the Linux FICLONE ioctl, which clones a file's extents from a
// source file descriptor on filesystems that support reflinks (btrfs, XFS).
const ficlone = 0x40049409

func reflinkSupported() bool { return true }

// reflinkCopy creates dest as a copy-on-write clone of src. On failure it
// removes any partial dest and returns the error, so callers can fall back
// to a plain copy.
func reflinkCopy(src, dest string, mode os.FileMode) error {
	if info, err := os.Lstat(dest); err == nil {
		if info.IsDir() {
			return fmt.Errorf("%s is a directory", dest)
		}
		if err := os.Remove(dest); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = srcFile.Close() }()
	dstFile, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, dstFile.Fd(), ficlone, srcFile.Fd())
	if errno != 0 {
		_ = dstFile.Close()
		_ = os.Remove(dest)
		return errno
	}
	return dstFile.Close()
}
