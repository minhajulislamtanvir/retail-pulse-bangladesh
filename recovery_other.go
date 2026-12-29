//go:build !windows

package main

import "os"

// restrictFileToOwner: owner read/write only (0600) on non-Windows.
func restrictFileToOwner(path string) { os.Chmod(path, 0600) }
