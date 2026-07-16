// openusage-web serves a mobile web dashboard over the OpenUsage menu-bar
// app's loopback API, so the data is reachable from other devices.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed all:static
var staticFS embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:6737", "listen address")
	upstream := flag.String("upstream", "http://127.0.0.1:6736", "OpenUsage API base URL")
	openusageCLI := flag.String("openusage-cli", "/Applications/OpenUsage.app/Contents/Helpers/openusage", "OpenUsage CLI path")
	flag.Parse()

	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatal(err)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	// Stamped on API responses so long-lived clients (installed PWA) notice a
	// rebuild/bounce and reload themselves; HTML is no-store so the reload
	// always fetches the current UI.
	bootVersion := time.Now().UTC().Format("20060102150405")
	var forceRefreshRunning atomic.Bool

	files := http.FileServerFS(static)
	mux := http.NewServeMux()
	mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || strings.HasSuffix(r.URL.Path, ".html") {
			w.Header().Set("Cache-Control", "no-store")
		}
		files.ServeHTTP(w, r)
	}))
	mux.HandleFunc("GET /api/usage", func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, *upstream+"/v1/usage", nil)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "bad upstream request")
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "openusage unreachable — is the menu-bar app running?")
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-App-Version", bootVersion)
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})
	mux.HandleFunc("POST /api/refresh", func(w http.ResponseWriter, r *http.Request) {
		// Requiring a non-simple request header prevents another website from
		// triggering provider polls through a visitor's browser. The server does
		// not grant cross-origin preflight requests.
		if r.Header.Get("X-OpenUsage-Web") != "force-refresh" {
			writeErr(w, http.StatusForbidden, "missing force-refresh request header")
			return
		}
		if !forceRefreshRunning.CompareAndSwap(false, true) {
			writeErr(w, http.StatusConflict, "a provider refresh is already running")
			return
		}
		defer forceRefreshRunning.Store(false)

		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		output, err := exec.CommandContext(ctx, *openusageCLI, "--force").CombinedOutput()
		if err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				writeErr(w, http.StatusGatewayTimeout, "OpenUsage refresh timed out")
				return
			}
			msg := strings.TrimSpace(string(output))
			if msg == "" {
				msg = err.Error()
			}
			writeErr(w, http.StatusBadGateway, msg)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})

	log.Printf("openusage-web listening on http://%s (upstream %s)", *addr, *upstream)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
