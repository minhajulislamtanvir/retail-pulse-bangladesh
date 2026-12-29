//go:build !windows

package main

import "fmt"

func main() {
	fmt.Println("Retail Pulse Bangladesh Setup is a Windows installer. Build with GOOS=windows.")
	fmt.Println("Install plan: %LOCALAPPDATA%\\Programs\\RetailPulse (upgrades keep the old folder/data) + Desktop/Start-Menu shortcut + HKCU uninstall entry + Uninstall.exe")
}
