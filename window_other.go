//go:build !windows

package main

// Native window is Windows-only (WebView2); other platforms use the browser.
func messageBox(title, text string)            {}
func runNativeWindow(url, dataDir string) bool { return false }
