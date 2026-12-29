//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

//go:embed assets/RetailPulse.exe
var appExe []byte

//go:embed assets/RetailPulse.ico
var appIcon []byte

const (
	appName    = "Retail Pulse Bangladesh"
	appVersion = "2.1.0"
	publisher  = "Retail Pulse Bangladesh"
)

var (
	user32      = syscall.NewLazyDLL("user32.dll")
	messageBoxW = user32.NewProc("MessageBoxW")
)

func msgBox(title, text string, flags uintptr) int {
	t, _ := syscall.UTF16PtrFromString(title)
	b, _ := syscall.UTF16PtrFromString(text)
	r, _, _ := messageBoxW.Call(0, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(t)), flags)
	return int(r)
}

const (
	mbOK        = 0x0
	mbYesNo     = 0x4
	mbIconInfo  = 0x40
	mbIconQuest = 0x20
	mbIconError = 0x10
	idYes       = 6
)

func installDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "AppData", "Local")
	}
	// v3.2 rebrand: if the old RetailPulse install (with its
	// data beside the exe) exists, upgrade in that same folder so all
	// data is preserved. Fresh installs use the new folder name.
	old := filepath.Join(base, "Programs", "RetailPulse")
	if _, err := os.Stat(filepath.Join(old, "retail-pulse.db")); err == nil {
		return old
	}
	if _, err := os.Stat(filepath.Join(old, "retail-pulse.db")); err == nil {
		return old
	}
	return filepath.Join(base, "Programs", "RetailPulse")
}

type wizardChoice struct {
	dir, desktop, startMenu, launch bool
	path                            string
	ok                              bool
}

// runWizard shows a real installer window (WinForms): install location with
// Browse folder picker, shortcut checkboxes, launch checkbox, progress bar.
func runWizard() wizardChoice {
	def := installDir()
	script := `
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
$f=New-Object System.Windows.Forms.Form
$f.Text="Retail Pulse Bangladesh Setup";$f.Size=New-Object System.Drawing.Size(560,470)
$f.StartPosition="CenterScreen";$f.BackColor=[System.Drawing.Color]::White;$f.FormBorderStyle="FixedDialog";$f.MaximizeBox=$false
$t=New-Object System.Windows.Forms.Label;$t.Text="Retail Pulse Bangladesh ` + appVersion + `"
$t.Font=New-Object System.Drawing.Font("Segoe UI",16,[System.Drawing.FontStyle]::Bold);$t.Location="24,18";$t.AutoSize=$true;$f.Controls.Add($t)
$sub=New-Object System.Windows.Forms.Label;$sub.Text="Retail Pulse Bangladesh — offline point of sale software. No internet required."
$sub.Font=New-Object System.Drawing.Font("Segoe UI",9);$sub.Location="26,52";$sub.AutoSize=$true;$f.Controls.Add($sub)
$lab=New-Object System.Windows.Forms.Label;$lab.Text="Installation Location:"
$lab.Location="26,92";$lab.AutoSize=$true;$f.Controls.Add($lab)
$box=New-Object System.Windows.Forms.TextBox;$box.Text="` + def + `";$box.Location="26,116";$box.Size=New-Object System.Drawing.Size(400,26);$f.Controls.Add($box)
$browse=New-Object System.Windows.Forms.Button;$browse.Text="Browse...";$browse.Location="436,114";$browse.Size=New-Object System.Drawing.Size(92,30)
$browse.Add_Click({$d=New-Object System.Windows.Forms.FolderBrowserDialog;$d.Description="Select the installation folder"
 if($d.ShowDialog() -eq "OK"){$box.Text=Join-Path $d.SelectedPath "RetailPulse"}})
$f.Controls.Add($browse)
$note=New-Object System.Windows.Forms.Label
$note.Text="The default location needs no administrator password. To install in Program Files, use Browse (administrator approval may be required)."
$note.Location="26,150";$note.Size=New-Object System.Drawing.Size(500,34);$f.Controls.Add($note)
$cb1=New-Object System.Windows.Forms.CheckBox;$cb1.Text="Create Desktop shortcut";$cb1.Checked=$true;$cb1.Location="26,196";$cb1.AutoSize=$true;$f.Controls.Add($cb1)
$cb2=New-Object System.Windows.Forms.CheckBox;$cb2.Text="Create Start Menu shortcut";$cb2.Checked=$true;$cb2.Location="26,224";$cb2.AutoSize=$true;$f.Controls.Add($cb2)
$cb3=New-Object System.Windows.Forms.CheckBox;$cb3.Text="Launch Retail Pulse Bangladesh after installation";$cb3.Checked=$true;$cb3.Location="26,252";$cb3.AutoSize=$true;$f.Controls.Add($cb3)
$data=New-Object System.Windows.Forms.Label
$data.Text="Your data is stored in the installation folder (retail-pulse.db + backups). You can change the location later in Settings."
$data.Location="26,288";$data.Size=New-Object System.Drawing.Size(500,34);$f.Controls.Add($data)
$bar=New-Object System.Windows.Forms.ProgressBar;$bar.Location="26,336";$bar.Size=New-Object System.Drawing.Size(502,18);$bar.Visible=$false;$f.Controls.Add($bar)
$status=New-Object System.Windows.Forms.Label;$status.Location="26,360";$status.AutoSize=$true;$f.Controls.Add($status)
$install=New-Object System.Windows.Forms.Button;$install.Text="Install";$install.Location="356,392";$install.Size=New-Object System.Drawing.Size(92,34)
$install.BackColor=[System.Drawing.Color]::FromArgb(29,29,31);$install.ForeColor=[System.Drawing.Color]::White
$cancel=New-Object System.Windows.Forms.Button;$cancel.Text="Cancel";$cancel.Location="456,392";$cancel.Size=New-Object System.Drawing.Size(72,34)
$cancel.Add_Click({$f.Tag="CANCEL";$f.Close()});$f.Controls.Add($cancel)
$install.Add_Click({
 $bar.Visible=$true;$install.Enabled=$false;$cancel.Enabled=$false
 foreach($p in 15,40,65,85,100){$bar.Value=$p;$status.Text="Installing... $p%";$f.Refresh();Start-Sleep -Milliseconds 220}
 $f.Tag=$box.Text+"|"+$cb1.Checked+"|"+$cb2.Checked+"|"+$cb3.Checked;$f.Close()})
$f.Controls.Add($install)
[void]$f.ShowDialog()
Write-Output $f.Tag
`
	out, err := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script).Output()
	if err != nil {
		return wizardChoice{}
	}
	line := strings.TrimSpace(string(out))
	if line == "" || line == "CANCEL" {
		return wizardChoice{ok: false}
	}
	parts := strings.Split(line, "|")
	if len(parts) != 4 || strings.TrimSpace(parts[0]) == "" {
		return wizardChoice{}
	}
	return wizardChoice{path: strings.TrimSpace(parts[0]),
		desktop: parts[1] == "True", startMenu: parts[2] == "True", launch: parts[3] == "True", ok: true}
}

func installedDir() string {
	for _, key := range []string{`Software\Microsoft\Windows\CurrentVersion\Uninstall\RetailPulse`,
		`Software\Microsoft\Windows\CurrentVersion\Uninstall\RetailPulse`} {
		k, err := registry.OpenKey(registry.CURRENT_USER, key, registry.QUERY_VALUE)
		if err == nil {
			v, _, err := k.GetStringValue("InstallLocation")
			k.Close()
			if err == nil && v != "" {
				return v
			}
		}
	}
	return installDir()
}

func shortcut(linkPath, target, workDir string) error {
	icon := filepath.Join(workDir, "RetailPulse.ico")
	if err := os.MkdirAll(filepath.Dir(linkPath), 0755); err != nil {
		return err
	}
	ps := fmt.Sprintf(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.WorkingDirectory='%s';$s.IconLocation='%s';$s.Description='%s';$s.Save()`,
		strings.ReplaceAll(linkPath, "'", "''"), strings.ReplaceAll(target, "'", "''"),
		strings.ReplaceAll(workDir, "'", "''"), strings.ReplaceAll(icon, "'", "''")+",0", appName)
	return exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps).Run()
}

func writeRegistry(dir string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Uninstall\RetailPulse`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	vals := map[string]string{
		"DisplayName": appName, "DisplayVersion": appVersion, "Publisher": publisher,
		"InstallLocation": dir, "DisplayIcon": filepath.Join(dir, "RetailPulse.ico"),
		"UninstallString": `"` + filepath.Join(dir, "Uninstall.exe") + `" /uninstall`,
	}
	for n, v := range vals {
		if err := k.SetStringValue(n, v); err != nil {
			return err
		}
	}
	k.SetDWordValue("NoModify", 1)
	k.SetDWordValue("NoRepair", 1)
	return nil
}

func install(silent bool, choice wizardChoice) error {
	dir := installDir()
	if choice.path != "" {
		dir = choice.path
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	// Atomic update with rollback: write beside, rename running exe to
	// .bak (Windows allows renaming a running exe), swap, restore on fail.
	targetExe := filepath.Join(dir, "RetailPulse.exe")
	tmpExe := targetExe + ".new"
	bakExe := targetExe + ".bak"
	if err := os.WriteFile(tmpExe, appExe, 0755); err != nil {
		return err
	}
	os.Remove(bakExe)
	hadOld := false
	if _, err := os.Stat(targetExe); err == nil {
		if err := os.Rename(targetExe, bakExe); err != nil {
			os.Remove(tmpExe)
			return fmt.Errorf("close Retail Pulse first, then run Setup again: %w", err)
		}
		hadOld = true
	}
	if err := os.Rename(tmpExe, targetExe); err != nil {
		if hadOld {
			os.Rename(bakExe, targetExe) // rollback
		}
		return err
	}
	if hadOld {
		os.Remove(bakExe)
	}
	os.WriteFile(filepath.Join(dir, "RetailPulse.ico"), appIcon, 0644)
	// Uninstaller = copy of this setup program
	self, err := os.Executable()
	if err == nil {
		if b, err := os.ReadFile(self); err == nil {
			os.WriteFile(filepath.Join(dir, "Uninstall.exe"), b, 0755)
		}
	}
	home, _ := os.UserHomeDir()
	// NOTE: never remove RetailPulse.exe/.ico here — they were just
	// installed above. (v1.1 bug: sed-renamed ERP cleanup deleted the
	// freshly installed exe, so shortcuts pointed at a missing file.)
	desktop := filepath.Join(home, "Desktop", appName+".lnk")
	startMenu := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", appName+".lnk")
	target := filepath.Join(dir, "RetailPulse.exe")
	if silent || choice.desktop {
		shortcut(desktop, target, dir)
	}
	if silent || choice.startMenu {
		shortcut(startMenu, target, dir)
	}
	exec.Command("ie4uinit.exe", "-show").Run() // refresh desktop icon cache
	if err := writeRegistry(dir); err != nil {
		return err
	}
	if !silent {
		if choice.launch {
			exec.Command(target).Start()
		} else {
			msgBox(appName+" Setup", appName+" "+appVersion+" has been installed successfully.\n\nLocation: "+dir+"\nData location: "+filepath.Join(dir, "retail-pulse.db"), mbOK|mbIconInfo)
		}
	}
	return nil
}

func uninstall(silent bool) error {
	dir := installedDir()
	keepData := true
	if !silent {
		keepData = msgBox(appName+" Uninstall",
			"The software will be removed.\n\nKeep your business data (products, sales, dues)?\n\nYes = keep data\nNo = delete everything including data",
			mbYesNo|mbIconQuest) == idYes
	}
	home, _ := os.UserHomeDir()
	os.Remove(filepath.Join(home, "Desktop", appName+".lnk"))
	os.Remove(filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", appName+".lnk"))
	registry.DeleteKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall\RetailPulse`)
	registry.DeleteKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall\RetailPulse`)
	os.Remove(filepath.Join(home, "Desktop", "Retail Pulse Bangladesh.lnk"))
	os.Remove(filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Retail Pulse Bangladesh.lnk"))
	if keepData {
		for _, f := range []string{"RetailPulse.exe", "RetailPulse.ico", "RetailPulse.exe", "RetailPulse.ico"} {
			os.Remove(filepath.Join(dir, f))
		}
		// Uninstall.exe removes itself via delayed cmd
		exec.Command("cmd", "/C", "ping 127.0.0.1 -n 2 >nul & del \""+filepath.Join(dir, "Uninstall.exe")+"\"").Start()
	} else {
		if _, err := os.Stat(filepath.Join(dir, "RetailPulse.exe")); err == nil && strings.Contains(strings.ToLower(filepath.Base(dir)), "retailpulse") {
			exec.Command("cmd", "/C", "ping 127.0.0.1 -n 2 >nul & rmdir /S /Q \""+dir+"\"").Start()
		} else if !silent {
			msgBox(appName+" Uninstall", "Install folder could not be verified, so nothing was deleted.\n\nFolder: "+dir, mbOK|mbIconError)
		}
	}
	if !silent {
		msgBox(appName+" Uninstall", "Uninstall complete.", mbOK|mbIconInfo)
	}
	return nil
}

func main() {
	args := strings.Join(os.Args[1:], " ")
	silent := strings.Contains(args, "/S") || strings.Contains(args, "--silent")
	if strings.Contains(args, "/uninstall") || strings.Contains(args, "--uninstall") {
		if err := uninstall(silent); err != nil && !silent {
			msgBox(appName, "Uninstall problem: "+err.Error(), mbOK|mbIconError)
			os.Exit(1)
		}
		return
	}
	choice := wizardChoice{desktop: true, startMenu: true, launch: true, ok: true}
	if !silent {
		choice = runWizard()
		if !choice.ok {
			// Wizard unavailable/cancelled: confirm with simple dialog only if
			// PowerShell failed entirely (no path). Cancel means stop.
			return
		}
	}
	if err := install(silent, choice); err != nil {
		if !silent {
			msgBox(appName+" Setup", "Install problem: "+err.Error(), mbOK|mbIconError)
		}
		os.Exit(1)
	}
}
