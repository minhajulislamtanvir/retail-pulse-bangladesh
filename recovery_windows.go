//go:build windows

package main

import (
	"os"
	"os/exec"
	"os/user"
)

// restrictFileToOwner: Windows ACL — only the current (owner) account can
// read the recovery key file. Staff accounts on the same PC cannot open it.
func restrictFileToOwner(path string) {
	u, err := user.Current()
	if err != nil || u.Username == "" {
		return
	}
	// Remove inherited permissions, grant full control to owner only.
	exec.Command("icacls", path, "/inheritance:r", "/grant:r", u.Username+":F").Run()
	os.Chmod(path, 0600)
}
