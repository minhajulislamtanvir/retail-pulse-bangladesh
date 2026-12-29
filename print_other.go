//go:build !windows

package main

import "fmt"

// Silent receipt printing uses the Windows spooler; other platforms report
// clearly instead of opening a browser print preview.
func printRaw(printerName, title string, data []byte) (string, error) {
	return "", fmt.Errorf("direct receipt printing works in the Windows app; this build cannot print")
}
