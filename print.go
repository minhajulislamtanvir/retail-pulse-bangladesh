package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strings"
)

// Native silent receipt printing. The frontend sends plain receipt lines plus
// the Admin print settings; the OS spooler prints directly with NO Windows
// print preview / settings dialog.
//
//go:embed RetailPulse.png
var receiptLogoPNG []byte

type printRequest struct {
	Logo        bool     `json:"logo"`
	Brand       string   `json:"brand"`
	CompanyLogo string   `json:"companyLogo"`
	Lines       []string `json:"lines"`
	Printer     string   `json:"printer"`
	Paper       string   `json:"paper"` // 58mm | 80mm | A4
	Margin      float64  `json:"margin"`
	Font        float64  `json:"font"`
	Copies      int      `json:"copies"`
	Title       string   `json:"title"`
}

func paperColumns(paper string) int {
	switch strings.ToUpper(strings.TrimSpace(paper)) {
	case "58MM":
		return 32
	case "A4":
		return 80
	default: // 80mm thermal
		return 48
	}
}

func wrapLine(s string, cols int) []string {
	if cols < 8 {
		cols = 8
	}
	r := []rune(s)
	if len(r) <= cols {
		return []string{s}
	}
	var out []string
	for len(r) > cols {
		cut := cols
		for i := cols; i > cols/2; i-- {
			if r[i-1] == ' ' {
				cut = i - 1
				break
			}
		}
		out = append(out, strings.TrimRight(string(r[:cut]), " "))
		r = []rune(strings.TrimLeft(string(r[cut:]), " "))
	}
	if len(r) > 0 {
		out = append(out, string(r))
	}
	return out
}

// escposLogo renders the Retail Pulse logo as an ESC/POS GS v 0 raster,
// centered on the paper. Thermal printers are 1-bit: dark/green pixels
// become black dots, the light background stays white.
func escposRaster(img image.Image, paper string, width int) []byte {
	paperDots := 576 // 80mm @203dpi
	if strings.EqualFold(strings.TrimSpace(paper), "58mm") {
		paperDots = 384
		if width > 176 {
			width = 176
		}
	}
	b := img.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return nil
	}
	height := width * b.Dy() / b.Dx()
	if height > 400 {
		height = 400
	}
	bytesPerRow := (width + 7) / 8
	var out bytes.Buffer
	left := (paperDots - width) / 2
	if left < 0 {
		left = 0
	}
	out.WriteString("\x1dL") // GS L left margin (dots)
	out.WriteByte(byte(left % 256))
	out.WriteByte(byte(left / 256))
	out.WriteString("\x1dv0\x00") // GS v 0 raster, normal
	out.WriteByte(byte(bytesPerRow % 256))
	out.WriteByte(byte(bytesPerRow / 256))
	out.WriteByte(byte(height % 256))
	out.WriteByte(byte(height / 256))
	for y := 0; y < height; y++ {
		sy := b.Min.Y + y*b.Dy()/height
		for xb := 0; xb < bytesPerRow; xb++ {
			var v byte
			for bit := 0; bit < 8; bit++ {
				x := xb*8 + bit
				if x >= width {
					break
				}
				sx := b.Min.X + x*b.Dx()/width
				r, g, bl, a := img.At(sx, sy).RGBA()
				// luminance; light mint background -> white, ink/green -> black
				lum := (299*int(r>>8) + 587*int(g>>8) + 114*int(bl>>8)) / 1000
				if a>>8 > 40 && lum < 170 {
					v |= 1 << (7 - bit)
				}
			}
			out.WriteByte(v)
		}
	}
	out.WriteString("\x1dL\x00\x00") // reset left margin
	return out.Bytes()
}

func escposLogo(paper string) []byte {
	img, _, err := image.Decode(bytes.NewReader(receiptLogoPNG))
	if err != nil {
		return nil
	}
	width := 240
	if strings.EqualFold(strings.TrimSpace(paper), "58mm") {
		width = 176
	}
	return escposRaster(img, paper, width)
}

// Company logo from Admin (data URL), printed centered under the brand.
func escposCompanyLogo(dataURL, paper string) []byte {
	i := strings.Index(dataURL, ",")
	if i < 0 {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(dataURL[i+1:])
	if err != nil || len(raw) > 2<<20 {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	width := 320
	if strings.EqualFold(strings.TrimSpace(paper), "58mm") {
		width = 220
	}
	return escposRaster(img, paper, width)
}

// buildReceiptBytes renders ESC/POS for thermal paper, plain text for A4.
func buildReceiptBytes(req printRequest) []byte {
	cols := paperColumns(req.Paper)
	marginCols := int(req.Margin / 2) // ~2mm per character cell
	if marginCols < 0 {
		marginCols = 0
	}
	if marginCols > 6 {
		marginCols = 6
	}
	pad := strings.Repeat(" ", marginCols)
	var lines []string
	for _, l := range req.Lines {
		if len([]rune(l)) >= cols-1 {
			lines = append(lines, l) // full-width aligned line: keep right edge exact
			continue
		}
		for _, w := range wrapLine(l, cols-marginCols) {
			lines = append(lines, pad+w)
		}
	}
	isA4 := strings.EqualFold(strings.TrimSpace(req.Paper), "A4")
	copies := req.Copies
	if copies < 1 {
		copies = 1
	}
	if copies > 5 {
		copies = 5
	}
	var b strings.Builder
	for c := 0; c < copies; c++ {
		if !isA4 {
			b.WriteString("\x1b@") // ESC @ init
			if req.Font >= 16 {
				b.WriteString("\x1d!\x11") // double width+height
			} else if req.Font >= 14 {
				b.WriteString("\x1d!\x01") // double height
			}
		}
		if req.Logo {
			brand := req.Brand
			if brand == "" {
				brand = "Retail Pulse"
			}
			if isA4 {
				b.WriteString(strings.Repeat(" ", max(0, (cols-len(brand))/2)) + brand + "\r\n")
				b.WriteString(strings.Repeat(" ", max(0, (cols-11)/2)) + "BANGLADESH\r\n")
			} else {
				b.Write(escposLogo(req.Paper))
				b.WriteString("\x1ba\x01\x1d!\x11\x1bE\x01") // center, double size, bold
				b.WriteString(brand + "\r\n")
				b.WriteString("\x1d!\x00\x1bE\x00")
				b.WriteString("B A N G L A D E S H\r\n")
				b.WriteString("\x1ba\x00")
				if req.CompanyLogo != "" {
					b.Write(escposCompanyLogo(req.CompanyLogo, req.Paper))
				}
			}
		}
		for i, l := range lines {
			if !isA4 && i == 0 && !req.Logo {
				b.WriteString("\x1ba\x01\x1bE\x01") // center + bold first line (shop name)
			}
			b.WriteString(l)
			b.WriteString("\r\n")
			if !isA4 && i == 0 && !req.Logo {
				b.WriteString("\x1bE\x00\x1ba\x00")
			}
		}
		if isA4 {
			b.WriteString("\f") // form feed between copies
		} else {
			b.WriteString("\n\n\n\x1dV\x00") // feed + full cut
		}
	}
	return []byte(b.String())
}

func printHandler(w http.ResponseWriter, r *http.Request) {
	if !authorized(r) {
		http.Error(w, "unauthorized", 401)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method", 405)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 256<<10))
	if err != nil {
		http.Error(w, "invalid", 400)
		return
	}
	var req printRequest
	if json.Unmarshal(body, &req) != nil || len(req.Lines) == 0 {
		http.Error(w, "invalid receipt", 400)
		return
	}
	if len(req.Lines) > 300 {
		req.Lines = req.Lines[:300]
	}
	if req.Title == "" {
		req.Title = "Retail Pulse Receipt"
	}
	data := buildReceiptBytes(req)
	printer, err := printRaw(req.Printer, req.Title, data)
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(502)
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": fmt.Sprint(err)})
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "printer": printer})
}
