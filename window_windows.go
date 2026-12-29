//go:build windows

package main

import (
	_ "embed"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows/registry"
)

//go:embed RetailPulse.ico
var appIconICO []byte

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	procMessageBoxW = user32.NewProc("MessageBoxW")
	procLoadImageW  = user32.NewProc("LoadImageW")
	procSendMessage = user32.NewProc("SendMessageW")
)

// webview2RuntimeInstalled checks the standard Evergreen WebView2 Runtime
// registry keys (per-machine 64/32-bit views and per-user install).
func webview2RuntimeInstalled() bool {
	const guid = `{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	paths := []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\` + guid},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\EdgeUpdate\Clients\` + guid},
		{registry.CURRENT_USER, `Software\Microsoft\EdgeUpdate\Clients\` + guid},
	}
	for _, p := range paths {
		k, err := registry.OpenKey(p.root, p.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		pv, _, err := k.GetStringValue("pv")
		k.Close()
		if err == nil && pv != "" && pv != "0.0.0.0" {
			return true
		}
	}
	return false
}

func messageBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	// MB_OK | MB_ICONINFORMATION | MB_SETFOREGROUND
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x40|0x10000)
}

func setWindowIcon(hwnd uintptr) {
	tmp := filepath.Join(os.TempDir(), "retail-pulse.ico")
	if err := os.WriteFile(tmp, appIconICO, 0600); err != nil {
		return
	}
	p, err := syscall.UTF16PtrFromString(tmp)
	if err != nil {
		return
	}
	const (
		imageIcon      = 1
		lrLoadFromFile = 0x0010
		lrDefaultSize  = 0x0040
		wmSetIcon      = 0x0080
		iconSmall      = 0
		iconBig        = 1
	)
	icon, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(p)), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
	if icon == 0 {
		return
	}
	procSendMessage.Call(hwnd, wmSetIcon, iconBig, icon)
	procSendMessage.Call(hwnd, wmSetIcon, iconSmall, icon)
}

// runNativeWindow opens the app in a real native Windows window (WebView2).
// Returns true if the window ran (and was closed by the user), false if the
// WebView2 runtime is unavailable so the caller can fall back to the browser.
func runNativeWindow(url, dataDir string) bool {
	if !webview2RuntimeInstalled() {
		log.Println("WebView2 runtime not found; falling back to browser")
		messageBox("Retail Pulse Bangladesh", "Microsoft Edge WebView2 Runtime is not installed, so the app window cannot open.\n\nRetail Pulse Bangladesh will now open in your browser. All work stays offline.\n\nInstall the free WebView2 Runtime from Microsoft for the app window (most Windows 10/11 PCs already have it).")
		return false
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  filepath.Join(dataDir, "webview2-data"),
		WindowOptions: webview2.WindowOptions{
			Title:  "Retail Pulse Bangladesh",
			Width:  1280,
			Height: 800,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		log.Println("WebView2 window creation failed; falling back to browser")
		messageBox("Retail Pulse Bangladesh",
			"The app window could not open (WebView2 problem).\n\nRetail Pulse Bangladesh will now open in your browser. All work stays offline.")
		return false
	}
	defer w.Destroy()
	setWindowIcon(uintptr(w.Window()))
	w.SetSize(1024, 640, webview2.HintMin)
	w.Navigate(url)
	w.Run()
	return true
}
