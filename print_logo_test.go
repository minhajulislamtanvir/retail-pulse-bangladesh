package main

import (
	"bytes"
	"testing"
)

func TestReceiptLogoBitmap(t *testing.T) {
	for _, paper := range []string{"80mm", "58mm"} {
		data := buildReceiptBytes(printRequest{Logo: true, Brand: "Retail Pulse", Paper: paper,
			Lines: []string{"Invoice No. INV1", "Net Payable: 70"}})
		if !bytes.Contains(data, []byte("\x1dv0\x00")) {
			t.Fatalf("%s: no GS v0 raster logo", paper)
		}
		if !bytes.Contains(data, []byte("Retail Pulse")) || !bytes.Contains(data, []byte("B A N G L A D E S H")) {
			t.Fatalf("%s: brand text missing", paper)
		}
		if len(data) < 3000 {
			t.Fatalf("%s: logo raster too small %d", paper, len(data))
		}
		t.Log(paper, "bytes", len(data))
	}
}
