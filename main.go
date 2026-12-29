package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	_ "modernc.org/sqlite"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed ui.html
var uiHTML []byte
var db *sql.DB

var resolvedDataDir string

const appVersion = "2.1.0"

// Same method as Personal Business ERP v4.1: data beside the exe if that
// folder is writable, otherwise fall back to the user's home folder.
// (v1.1 always used the exe folder; in a read-only location SQLite failed
// and, with no console window, the app died silently.)
func dataDir() string {
	if resolvedDataDir != "" {
		return resolvedDataDir
	}
	if d := os.Getenv("RETAILPULSE_DATA_DIR"); d != "" {
		os.MkdirAll(d, 0755)
		resolvedDataDir = d
		return d
	}
	exe, _ := os.Executable()
	d := filepath.Dir(exe)
	if f, err := os.OpenFile(filepath.Join(d, ".wtest"), os.O_CREATE|os.O_WRONLY, 0600); err == nil {
		f.Close()
		os.Remove(filepath.Join(d, ".wtest"))
		resolvedDataDir = d
		return d
	}
	home, _ := os.UserHomeDir()
	d = filepath.Join(home, "RetailPulse")
	os.MkdirAll(d, 0755)
	resolvedDataDir = d
	return d
}

func fatalBox(what string, err error) {
	log.Println(what, err)
	messageBox("Retail Pulse Bangladesh", what+"\n\n"+err.Error()+"\n\nPlease try again. If it keeps happening, send the retail-pulse.log file to support.")
	os.Exit(1)
}
func openDB() error {
	dir := dataDir()
	os.MkdirAll(dir, 0755)
	p := filepath.Join(dir, "retail-pulse.db")
	var err error
	db, err = sql.Open("sqlite", p+"?_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS kv(k TEXT PRIMARY KEY,v TEXT NOT NULL,updated TEXT DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		return err
	}
	return migrateDB(p)
}

// migrateDB adds normalized mirror tables (products/sales) beside the kv
// state. kv stays the source of truth, so existing data is never changed;
// the mirror is rebuilt from kv on every save for reporting/recovery.
// Before the first migration a file copy of the database is kept.
func migrateDB(path string) error {
	var ver int
	db.QueryRow(`PRAGMA user_version`).Scan(&ver)
	if ver < 2 {
		if _, err := os.Stat(path); err == nil {
			if b, err := os.ReadFile(path); err == nil && len(b) > 0 {
				os.WriteFile(path+".pre-migration-v2.bak", b, 0600)
			}
		}
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS products(id TEXT PRIMARY KEY,name TEXT,code TEXT,barcode TEXT,stock REAL,cost REAL,sell REAL,shop TEXT,expiry TEXT)`,
		`CREATE TABLE IF NOT EXISTS sales(id TEXT PRIMARY KEY,date TEXT,total REAL,paid REAL,method TEXT,cashier TEXT)`,
		`CREATE INDEX IF NOT EXISTS idx_products_barcode ON products(barcode)`,
		`CREATE INDEX IF NOT EXISTS idx_sales_date ON sales(date)`,
		`PRAGMA user_version=2`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}
	var v string
	if err := db.QueryRow(`SELECT v FROM kv WHERE k='state'`).Scan(&v); err == nil {
		mirrorState([]byte(v))
	}
	return nil
}

func mirrorState(b []byte) {
	var st struct {
		Products []map[string]interface{} `json:"products"`
		Sales    []map[string]interface{} `json:"sales"`
		Bills    []map[string]interface{} `json:"bills"`
	}
	if json.Unmarshal(b, &st) != nil {
		return
	}
	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	tx.Exec(`DELETE FROM products`)
	tx.Exec(`DELETE FROM sales`)
	num := func(m map[string]interface{}, k string) float64 { f, _ := m[k].(float64); return f }
	str := func(m map[string]interface{}, k string) string { s, _ := m[k].(string); return s }
	for _, p := range st.Products {
		tx.Exec(`INSERT OR REPLACE INTO products VALUES(?,?,?,?,?,?,?,?,?)`,
			str(p, "id"), str(p, "name"), str(p, "code"), str(p, "barcode"),
			num(p, "stock"), num(p, "cost"), num(p, "sell"), str(p, "shop"), str(p, "expiry"))
	}
	rows := st.Sales
	if len(rows) == 0 {
		rows = st.Bills
	}
	for _, s := range rows {
		id := str(s, "id")
		if id == "" {
			id = str(s, "invoice")
		}
		tx.Exec(`INSERT OR REPLACE INTO sales VALUES(?,?,?,?,?,?)`,
			id, str(s, "date"), num(s, "total"), num(s, "paid"), str(s, "method"), str(s, "cashier"))
	}
	if err := tx.Commit(); err != nil {
		log.Println("mirror update failed (kv state still saved):", err)
	}
}
func authorized(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			return true
		}
	}
	tok := os.Getenv("RETAILPULSE_LAN_TOKEN")
	return tok != "" && r.Header.Get("X-RetailPulse-Token") == tok
}
func stateHandler(w http.ResponseWriter, r *http.Request) {
	if !authorized(r) {
		http.Error(w, "unauthorized: LAN access needs RETAILPULSE_LAN_TOKEN", 401)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "GET" {
		var v string
		err := db.QueryRow(`SELECT v FROM kv WHERE k='state'`).Scan(&v)
		if err == sql.ErrNoRows {
			w.Write([]byte("{}"))
			return
		}
		if err != nil {
			http.Error(w, "database read failed", 500)
			return
		}
		w.Write([]byte(v))
		return
	}
	if r.Method == "POST" {
		b, err := io.ReadAll(io.LimitReader(r.Body, 20<<20))
		if err != nil || !json.Valid(b) {
			http.Error(w, "invalid", 400)
			return
		}
		_, err = db.Exec(`INSERT INTO kv(k,v,updated) VALUES('state',?,CURRENT_TIMESTAMP) ON CONFLICT(k) DO UPDATE SET v=excluded.v,updated=CURRENT_TIMESTAMP`, string(b))
		if err == nil {
			mirrorState(b)
		}
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Write([]byte(`{"ok":true}`))
		return
	}
	http.Error(w, "method", 405)
}
func main() {
	// Log to a file beside the data (Windows GUI build has no console).
	if lf, err := os.OpenFile(filepath.Join(dataDir(), "retail-pulse.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
		defer lf.Close()
		log.SetOutput(lf)
	}
	ensureRecoveryKey()
	if err := openDB(); err != nil {
		fatalBox("Retail Pulse Bangladesh could not open its database.", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(uiHTML)
	})
	mux.HandleFunc("/api/state", stateHandler)
	mux.HandleFunc("/api/print", printHandler)
	mux.HandleFunc("/api/recovery/reset", recoveryResetHandler)
	mux.HandleFunc("/api/backup", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r) {
			http.Error(w, "unauthorized", 401)
			return
		}
		// Consistent online backup via SQLite VACUUM INTO
		dst := filepath.Join(dataDir(), "retail-pulse-backup.db")
		os.Remove(dst)
		if _, err := db.Exec("VACUUM INTO '" + strings.ReplaceAll(dst, "'", "''") + "'"); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Disposition", "attachment; filename=retail-pulse-backup.db")
		http.ServeFile(w, r, dst)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true,"app":"Retail Pulse Bangladesh","version":"` + appVersion + `"}`))
	})
	addr := "127.0.0.1:0"
	if os.Getenv("RETAILPULSE_LAN") == "1" {
		addr = "0.0.0.0:8765" // phone/laptop on same Wi-Fi: http://<PC-IP>:8765
	}
	if p := os.Getenv("RETAILPULSE_PORT"); p != "" {
		addr = "127.0.0.1:" + p
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil && addr != "127.0.0.1:0" {
		log.Println("Requested address unavailable, falling back to localhost:", err)
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		fatalBox("Retail Pulse Bangladesh could not start its local server.", err)
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Println("Retail Pulse Bangladesh running offline at", url)
	go http.Serve(ln, mux)
	if os.Getenv("RETAILPULSE_NO_BROWSER") == "1" {
		select {}
	}
	if runNativeWindow(url, dataDir()) {
		return
	}
	switch runtime.GOOS {
	case "windows":
		if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
			exec.Command("cmd", "/c", "start", "", url).Start()
		}
	case "darwin":
		exec.Command("open", url).Start()
	default:
		exec.Command("xdg-open", url).Start()
	}
	select {}
}
