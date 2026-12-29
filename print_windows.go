//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Raw printing through the Windows spooler (winspool.drv): the receipt goes
// straight to the named (or default) printer. No print preview, no settings
// dialog — that is the whole point of this file.
var (
	winspool          = syscall.NewLazyDLL("winspool.drv")
	procOpenPrinter   = winspool.NewProc("OpenPrinterW")
	procClosePrinter  = winspool.NewProc("ClosePrinter")
	procStartDoc      = winspool.NewProc("StartDocPrinterW")
	procEndDoc        = winspool.NewProc("EndDocPrinter")
	procStartPage     = winspool.NewProc("StartPagePrinter")
	procEndPage       = winspool.NewProc("EndPagePrinter")
	procWritePrinter  = winspool.NewProc("WritePrinter")
	procGetDefaultPrn = winspool.NewProc("GetDefaultPrinterW")
)

type docInfo1 struct {
	DocName    *uint16
	OutputFile *uint16
	Datatype   *uint16
}

func defaultPrinterName() (string, error) {
	var size uint32
	procGetDefaultPrn.Call(0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		return "", fmt.Errorf("no default printer is set on this computer")
	}
	buf := make([]uint16, size)
	r, _, err := procGetDefaultPrn.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r == 0 {
		return "", fmt.Errorf("could not read the default printer: %v", err)
	}
	return syscall.UTF16ToString(buf), nil
}

func printRaw(printerName, title string, data []byte) (string, error) {
	name := printerName
	if name == "" {
		var err error
		name, err = defaultPrinterName()
		if err != nil {
			return "", err
		}
	}
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return "", err
	}
	var handle uintptr
	r, _, callErr := procOpenPrinter.Call(uintptr(unsafe.Pointer(namePtr)), uintptr(unsafe.Pointer(&handle)), 0)
	if r == 0 {
		return "", fmt.Errorf("printer %q could not be opened (check the name in Admin settings and that it is switched on): %v", name, callErr)
	}
	defer procClosePrinter.Call(handle)

	titlePtr, _ := syscall.UTF16PtrFromString(title)
	rawPtr, _ := syscall.UTF16PtrFromString("RAW")
	doc := docInfo1{DocName: titlePtr, Datatype: rawPtr}
	job, _, callErr := procStartDoc.Call(handle, 1, uintptr(unsafe.Pointer(&doc)))
	if job == 0 {
		return "", fmt.Errorf("print job could not start on %q: %v", name, callErr)
	}
	if r, _, _ := procStartPage.Call(handle); r == 0 {
		procEndDoc.Call(handle)
		return "", fmt.Errorf("print page could not start on %q", name)
	}
	var written uint32
	r, _, callErr = procWritePrinter.Call(handle, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&written)))
	procEndPage.Call(handle)
	procEndDoc.Call(handle)
	if r == 0 || int(written) != len(data) {
		return "", fmt.Errorf("printing to %q failed: %v", name, callErr)
	}
	return name, nil
}
