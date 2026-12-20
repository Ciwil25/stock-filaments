// Stock filaments : petite application Windows qui affiche l'étagère virtuelle
// et enregistre le stock dans un fichier JSON du dossier Documents.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed web/index.html
var page []byte

const port = "47123"

var (
	mu        sync.Mutex
	dataDir   string
	dataFile  string
	backupDir string
	lastPing  = time.Now()
	byeAt     *time.Time
	pingMu    sync.Mutex
)

func main() {
	url := "http://127.0.0.1:" + port + "/"
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		// Déjà lancée : on ouvre seulement une fenêtre de plus.
		if !openNative(url) {
			openWindow(url)
		}
		os.Exit(0)
	}
	setupDirs()
	logf("démarrage, données dans %s", dataFile)

	mux := http.NewServeMux()
	mux.HandleFunc("/", guard(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	}))
	mux.HandleFunc("/api/info", guard(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"file": dataFile, "backups": backupDir})
	}))
	mux.HandleFunc("/api/bye", guard(func(w http.ResponseWriter, r *http.Request) {
		// La page se ferme : on s'arrête dans 3 s, sauf si elle se recharge et
		// renvoie un signal de vie entre-temps.
		pingMu.Lock()
		now := time.Now()
		byeAt = &now
		pingMu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("/api/ping", guard(func(w http.ResponseWriter, r *http.Request) {
		pingMu.Lock()
		lastPing = time.Now()
		byeAt = nil
		pingMu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("/api/stock", guard(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			mu.Lock()
			b, err := os.ReadFile(dataFile)
			mu.Unlock()
			if errors.Is(err, os.ErrNotExist) {
				b = []byte(`{"version":1,"stock":{}}`)
			} else if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write(b)
		case http.MethodPut:
			body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			var in map[string]json.RawMessage
			if err := json.Unmarshal(body, &in); err != nil || len(in["stock"]) == 0 || in["stock"][0] != '{' {
				http.Error(w, "données invalides", 400)
				return
			}
			now := time.Now()
			in["version"] = json.RawMessage("1")
			in["saved"], _ = json.Marshal(now.Format(time.RFC3339))
			out, _ := json.MarshalIndent(in, "", " ")
			if err := save(out, now); err != nil {
				logf("échec d'enregistrement : %v", err)
				http.Error(w, err.Error(), 500)
				return
			}
			writeJSON(w, map[string]string{"saved": now.Format(time.RFC3339)})
		default:
			http.Error(w, "méthode non permise", 405)
		}
	}))

	go http.Serve(ln, mux)

	// Fenêtre de l'application elle-même (WebView2) : on s'arrête à sa fermeture.
	if openNative(url) {
		logf("fenêtre fermée, arrêt")
		os.Exit(0)
	}
	// Sinon, fenêtre Edge en mode application : si Edge tourne dans son propre
	// profil, on s'arrête quand la fenêtre se ferme ; sinon on surveille les
	// signaux de vie de la page.
	start := time.Now()
	cmd := openWindow(url)
	if cmd != nil {
		cmd.Wait()
		if time.Since(start) > 5*time.Second {
			logf("fenêtre fermée, arrêt")
			os.Exit(0)
		}
	}
	for {
		time.Sleep(2 * time.Second)
		pingMu.Lock()
		idle := time.Since(lastPing)
		closing := byeAt != nil && time.Since(*byeAt) > 3*time.Second && idle > 3*time.Second
		pingMu.Unlock()
		if idle > 15*time.Second || closing {
			logf("plus de fenêtre ouverte, arrêt")
			return
		}
	}
}

// guard refuse ce qui ne vient pas de la page locale de l'application.
func guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if host != "127.0.0.1:"+port && host != "localhost:"+port {
			http.Error(w, "interdit", 403)
			return
		}
		if r.Method != http.MethodGet && r.Header.Get("X-Stock") != "1" {
			http.Error(w, "interdit", 403)
			return
		}
		h(w, r)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func setupDirs() {
	home, _ := os.UserHomeDir()
	docs := filepath.Join(home, "Documents")
	if st, err := os.Stat(docs); err != nil || !st.IsDir() {
		docs = home
	}
	dataDir = filepath.Join(docs, "Stock filaments")
	backupDir = filepath.Join(dataDir, "sauvegardes")
	os.MkdirAll(backupDir, 0o755)
	dataFile = filepath.Join(dataDir, "stock-filaments.json")
}

// save garde une copie du fichier par jour, puis remplace le fichier
// en passant par un fichier temporaire pour ne jamais le laisser à moitié écrit.
func save(b []byte, now time.Time) error {
	mu.Lock()
	defer mu.Unlock()
	if old, err := os.ReadFile(dataFile); err == nil {
		bk := filepath.Join(backupDir, "stock-"+now.Format("2006-01-02")+".json")
		if _, err := os.Stat(bk); errors.Is(err, os.ErrNotExist) {
			os.WriteFile(bk, old, 0o644)
			prune()
		}
	}
	tmp := dataFile + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, dataFile)
}

func prune() {
	m, _ := filepath.Glob(filepath.Join(backupDir, "stock-*.json"))
	sort.Strings(m)
	for len(m) > 60 {
		os.Remove(m[0])
		m = m[1:]
	}
}

func openWindow(url string) *exec.Cmd {
	local := os.Getenv("LOCALAPPDATA")
	profile := filepath.Join(local, "StockFilaments", "fenetre")
	var candidates []string
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), local} {
		if base == "" {
			continue
		}
		candidates = append(candidates,
			filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"))
	}
	for _, exe := range candidates {
		if _, err := os.Stat(exe); err == nil {
			cmd := exec.Command(exe, "--app="+url, "--user-data-dir="+profile,
				"--window-size=1200,900", "--no-first-run", "--no-default-browser-check")
			hideConsole(cmd)
			if cmd.Start() == nil {
				return cmd
			}
		}
	}
	// Aucun Edge ni Chrome trouvé : navigateur par défaut.
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	hideConsole(cmd)
	cmd.Start()
	return nil
}

func logf(format string, a ...any) {
	if dataDir == "" {
		return
	}
	f, err := os.OpenFile(filepath.Join(dataDir, "journal.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fi, _ := f.Stat()
	if fi != nil && fi.Size() > 1<<20 {
		f.Truncate(0)
	}
	fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), strings.TrimSpace(fmt.Sprintf(format, a...)))
}
