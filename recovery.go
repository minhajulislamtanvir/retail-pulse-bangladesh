package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Owner recovery: Admin password bhule gele data folder er
// OWNER-RECOVERY-KEY.txt (owner-only file) diye reset. Key ekbar use hole
// notun key bane (single-use). Plain password kothao save hoy na —
// settings.adminPassword e sudhu rp1 hash thake, staff dekhte pare na.
const recoveryFileName = "OWNER-RECOVERY-KEY.txt"

func recoveryKeyPath() string { return filepath.Join(dataDir(), recoveryFileName) }

func newRecoveryKey() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	var sb strings.Builder
	for i, v := range b {
		if i > 0 && i%5 == 0 {
			sb.WriteByte('-')
		}
		sb.WriteByte(alphabet[int(v)%len(alphabet)])
	}
	return sb.String(), nil
}

func writeRecoveryKey(key string) error {
	body := "Retail Pulse Bangladesh - OWNER RECOVERY KEY\n" +
		"============================================\n\n" +
		"Recovery key: " + key + "\n\n" +
		"Admin password bhule gele: Sign In screen e \"Forgot password?\" ->\n" +
		"name Admin -> ei key boshao -> notun password dao.\n" +
		"Reset er por ei key bodle notun key hobe (ei file abar dekho).\n\n" +
		"KEEP PRIVATE: ei file je pabe se Admin password reset korte parbe.\n" +
		"Staff ke dio na. Safe jaygay copy rekhe dao.\n"
	p := recoveryKeyPath()
	if err := os.WriteFile(p, []byte(body), 0600); err != nil {
		return err
	}
	restrictFileToOwner(p)
	return nil
}

// ensureRecoveryKey creates the key file on first run (owner-only).
func ensureRecoveryKey() {
	if _, err := os.Stat(recoveryKeyPath()); err == nil {
		restrictFileToOwner(recoveryKeyPath())
		return
	}
	key, err := newRecoveryKey()
	if err != nil {
		log.Println("recovery key generate failed:", err)
		return
	}
	if err := writeRecoveryKey(key); err != nil {
		log.Println("recovery key write failed:", err)
	}
}

func readRecoveryKey() string {
	b, err := os.ReadFile(recoveryKeyPath())
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Recovery key:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "Recovery key:"))
		}
	}
	return ""
}

// hashPw mirrors the frontend rp1 hash (same algorithm in ui/sales/admin).
func hashPw(x string) string {
	var h1 uint32 = 0x811c9dc5
	var h2 uint32 = 0x01000193
	for i := 0; i < len(x); i++ {
		h1 ^= uint32(x[i])
		h1 *= 16777619
		h2 = (h2 ^ uint32(x[i])) * 31
	}
	return fmt.Sprintf("rp1$%x$%x", h1, h2)
}

var (
	recoveryMu       sync.Mutex
	recoveryFails    int
	recoveryLockTill time.Time
)

func recoveryResetHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// Loopback only: LAN staff can never call this, even with a token.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		w.WriteHeader(403)
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "Recovery works only on the owner's computer."})
		return
	}
	if r.Method != "POST" {
		w.WriteHeader(405)
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "method"})
		return
	}
	recoveryMu.Lock()
	defer recoveryMu.Unlock()
	if time.Now().Before(recoveryLockTill) {
		w.WriteHeader(429)
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "Too many wrong keys. Wait a few minutes and try again."})
		return
	}
	var req struct {
		Key         string `json:"key"`
		NewPassword string `json:"newPassword"`
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 16<<10))
	if json.Unmarshal(body, &req) != nil {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "invalid"})
		return
	}
	req.Key = strings.ToUpper(strings.TrimSpace(req.Key))
	if len(req.NewPassword) < 6 {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "New password must be at least 6 characters."})
		return
	}
	stored := readRecoveryKey()
	if stored == "" || subtle.ConstantTimeCompare([]byte(req.Key), []byte(stored)) != 1 {
		recoveryFails++
		if recoveryFails >= 5 {
			recoveryFails = 0
			recoveryLockTill = time.Now().Add(5 * time.Minute)
		}
		w.WriteHeader(401)
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "Recovery key does not match. Check OWNER-RECOVERY-KEY.txt in the data folder."})
		return
	}
	recoveryFails = 0
	// Update adminPassword (hash only) inside the saved state.
	var raw string
	state := map[string]interface{}{}
	if err := db.QueryRow(`SELECT v FROM kv WHERE k='state'`).Scan(&raw); err == nil && raw != "" {
		// state wraps localStorage keys; the app DB is under retailPulseBDv1
		var wrap map[string]json.RawMessage
		if json.Unmarshal([]byte(raw), &wrap) == nil {
			if inner, ok := wrap["retailPulseBDv1"]; ok {
				var innerStr string
				if json.Unmarshal(inner, &innerStr) == nil && innerStr != "" {
					json.Unmarshal([]byte(innerStr), &state)
				} else {
					json.Unmarshal(inner, &state)
				}
			}
		}
	}
	settings, _ := state["settings"].(map[string]interface{})
	if settings == nil {
		settings = map[string]interface{}{}
	}
	settings["adminPassword"] = hashPw(req.NewPassword)
	state["settings"] = settings
	stateJSON, _ := json.Marshal(state)
	wrapOut := map[string]string{"retailPulseBDv1": string(stateJSON)}
	// Preserve other wrapped keys if present.
	if raw != "" {
		var oldWrap map[string]json.RawMessage
		if json.Unmarshal([]byte(raw), &oldWrap) == nil {
			for k, v := range oldWrap {
				if k != "retailPulseBDv1" {
					var sv string
					if json.Unmarshal(v, &sv) == nil {
						wrapOut[k] = sv
					}
				}
			}
		}
	}
	out, _ := json.Marshal(wrapOut)
	if _, err := db.Exec(`INSERT INTO kv(k,v,updated) VALUES('state',?,CURRENT_TIMESTAMP) ON CONFLICT(k) DO UPDATE SET v=excluded.v,updated=CURRENT_TIMESTAMP`, string(out)); err != nil {
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "Could not save the new password."})
		return
	}
	// Single-use: rotate the key after a successful reset.
	if key, err := newRecoveryKey(); err == nil {
		writeRecoveryKey(key)
	}
	log.Println("Admin password reset with owner recovery key; key rotated.")
	json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
}
