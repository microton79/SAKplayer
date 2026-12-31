// SAKplayer desktop wrapper.
//
// Embeds the whole web app (index.html + music/ + plugins/) into one native
// binary, serves it from 127.0.0.1 on a loopback-only port with the
// cross-origin-isolation headers the WASM core needs, and opens the player in
// a chromeless app window (Edge/Chrome --app) or the default browser.
//
// Build a Windows binary from Linux:
//   ./build.sh windows      -> dist/SAKplayer.exe
package main

import (
	"compress/gzip"
	"embed"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed all:web
var webFS embed.FS

const (
	appName     = "SAKplayer"
	appVersion  = "1.2.0"
	firstPort   = 47821
	portTries   = 10
	idleTimeout = 45 * time.Minute // only used when we cannot watch the browser process
)

func main() {
	port := flag.Int("port", firstPort, "preferred loopback port")
	noOpen := flag.Bool("no-open", false, "serve only, do not launch a browser")
	keepAlive := flag.Bool("keep-alive", false, "never exit on idle (default when -no-open)")
	printURL := flag.Bool("url", false, "print the URL and exit")
	flag.Parse()

	root, err := fs.Sub(webFS, "web")
	if err != nil {
		fatal(err)
	}
	if _, err := fs.Stat(root, "index.html"); err != nil {
		fatal(fmt.Errorf("embedded app is incomplete: %w", err))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s\n", appName, appVersion)
	})
	// A `seed/` folder next to the executable wins over the embedded pack, so a
	// desktop install can carry the full library without a gigantic binary.
	localSeed := ""
	if exe, err := os.Executable(); err == nil {
		cand := filepath.Join(filepath.Dir(exe), "seed")
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			localSeed = cand
			logf("serving external pack from %s", cand)
		}
	}
	mux.Handle("/", handler(root, localSeed))

	// Second launch: a SAKplayer is already serving -> just show it again.
	for i := 0; i < portTries; i++ {
		if p := *port + i; isOurServer(p) {
			url := fmt.Sprintf("http://127.0.0.1:%d/index.html", p)
			logf("%s already running on %s", appName, url)
			openBrowser(url)
			select {}
		}
	}

	ln, actualPort, err := listen(*port)
	if err != nil {
		fatal(err)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/index.html", actualPort)
	if *printURL {
		fmt.Println(url)
		return
	}

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 15 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			fatal(err)
		}
	}()
	logf("%s %s listening on %s", appName, appVersion, url)

	if *noOpen {
		select {} // run until killed
	}

	if browser := openBrowser(url); browser != nil {
		started := time.Now()
		_ = browser.Wait()
		if time.Since(started) > 3*time.Second {
			// The app window closing is the cleanest exit signal we have.
			logf("app window closed, shutting down")
			return
		}
		// Chrome/Edge often hand the URL to an already running instance and the
		// launcher exits at once; keep serving and let the idle timer decide.
		logf("launcher handed off to a running browser, staying up")
	}
	if *keepAlive {
		select {}
	}
	logf("no watched browser process; idle timeout %s", idleTimeout)
	idleLoop(&lastHit)
}

var lastHit atomic.Int64 // unix seconds of the most recent request

func idleLoop(last *atomic.Int64) {
	for {
		time.Sleep(30 * time.Second)
		if time.Since(time.Unix(last.Load(), 0)) > idleTimeout {
			logf("idle for %s, shutting down", idleTimeout)
			return
		}
	}
}

func handler(root fs.FS, localSeed string) http.Handler {
	files := http.FileServer(http.FS(root))
	registerMIME()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastHit.Store(time.Now().Unix())
		// Cross-origin isolation: required for SharedArrayBuffer / threaded WASM.
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		w.Header().Set("Cache-Control", "no-cache")
		// External pack (full library on disk) takes precedence over the embedded one.
		if strings.HasPrefix(r.URL.Path, "/seed/") {
			if localSeed != "" {
				http.StripPrefix("/seed/", http.FileServer(http.Dir(localSeed))).ServeHTTP(w, r)
				return
			}
			if serveEmbeddedSeed(w, r, root) {
				return
			}
			http.NotFound(w, r)
			return
		}
		// http.FileServer redirects "/index.html" to "./" (and serves the
		// directory index for "/" itself), so hand it the canonical path.
		if p := path.Clean(r.URL.Path); strings.HasSuffix(p, "/index.html") {
			http.Redirect(w, r, strings.TrimSuffix(p, "index.html"), http.StatusMovedPermanently)
			return
		}
		files.ServeHTTP(w, r)
	})
}

// serveEmbeddedSeed answers /seed/* from the pack compiled into the binary.
// build.sh stores every pack file gzip-compressed as "<name>.gz", because the
// samples inside tracker modules compress to about two thirds of their size and
// the go:embed payload is the bulk of the executable. Browsers decompress on the
// fly for Content-Encoding: gzip, so the web app is untouched; clients that do
// not advertise gzip get the payload inflated here instead.
func serveEmbeddedSeed(w http.ResponseWriter, r *http.Request, root fs.FS) bool {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" || strings.HasSuffix(name, "/") {
		return false
	}
	// An uncompressed copy wins, so a dev tree (seed/ copied verbatim) still works.
	if f, err := root.Open(name); err == nil {
		defer f.Close()
		if st, err := f.Stat(); err == nil && !st.IsDir() {
			if rs, ok := f.(io.ReadSeeker); ok {
				http.ServeContent(w, r, path.Base(name), st.ModTime(), rs)
				return true
			}
		}
	}
	f, err := root.Open(name + ".gz")
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		return false
	}
	ctype := mime.TypeByExtension(path.Ext(name))
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Vary", "Accept-Encoding")
	if r.Method == http.MethodHead {
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Content-Length", strconv.FormatInt(st.Size(), 10))
		}
		return true
	}
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Length", strconv.FormatInt(st.Size(), 10))
		_, _ = io.Copy(w, f)
		return true
	}
	zr, err := gzip.NewReader(f)
	if err != nil {
		return false
	}
	defer zr.Close()
	_, _ = io.Copy(w, zr)
	return true
}

func registerMIME() {
	table := map[string]string{
		".html": "text/html; charset=utf-8",
		".js":   "text/javascript; charset=utf-8",
		".json": "application/json",
		".wasm": "application/wasm",
		".css":  "text/css; charset=utf-8",
		".md":   "text/markdown; charset=utf-8",
	}
	for _, ext := range []string{".mod", ".s3m", ".xm", ".it", ".mptm", ".mtm", ".stm", ".669", ".med",
		".mmd0", ".mmd1", ".okt", ".oct", ".umx", ".dro", ".imf", ".hsc", ".rad", ".cmf", ".lds",
		".sid", ".nsf", ".sap", ".vgm", ".vgz", ".ym", ".psg", ".spc", ".vtx", ".pt3", ".s98",
		".8svx", ".voc", ".rtttl", ".mid", ".abc", ".mml", ".aiff", ".au", ".zip"} {
		table[ext] = "application/octet-stream"
	}
	for ext, typ := range table {
		_ = mime.AddExtensionType(ext, typ)
	}
}

func listen(preferred int) (net.Listener, int, error) {
	for i := 0; i < portTries; i++ {
		p := preferred + i
		ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(p))
		if err == nil {
			return ln, p, nil
		}
	}
	return nil, 0, fmt.Errorf("no free loopback port in %d..%d", preferred, preferred+portTries-1)
}

// isOurServer reports whether the SAKplayer already answers on p (second launch).
func isOurServer(p int) bool {
	c := &http.Client{Timeout: 700 * time.Millisecond}
	res, err := c.Get("http://127.0.0.1:" + strconv.Itoa(p) + "/health")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	buf := make([]byte, 64)
	n, _ := res.Body.Read(buf)
	return strings.HasPrefix(string(buf[:n]), appName)
}

func openBrowser(url string) *exec.Cmd {
	switch runtime.GOOS {
	case "windows":
		// Keep the browser profile (and with it the IndexedDB library) in a
		// persistent per-user directory instead of %TEMP%.
		profile := filepath.Join(cacheRoot(), "profile")
		candidates := []string{
			filepath.Join(os.Getenv("ProgramFiles(x86)"), `Microsoft\Edge\Application\msedge.exe`),
			filepath.Join(os.Getenv("ProgramFiles"), `Microsoft\Edge\Application\msedge.exe`),
			filepath.Join(os.Getenv("ProgramFiles"), `Google\Chrome\Application\chrome.exe`),
			filepath.Join(os.Getenv("ProgramFiles(x86)"), `Google\Chrome\Application\chrome.exe`),
			filepath.Join(os.Getenv("LOCALAPPDATA"), `Google\Chrome\Application\chrome.exe`),
		}
		for _, exe := range candidates {
			if st, err := os.Stat(exe); err != nil || st.IsDir() {
				continue
			}
			cmd := exec.Command(exe, "--app="+url, "--window-size=1120,880",
				"--user-data-dir="+profile, "--no-first-run", "--no-default-browser-check")
			if err := cmd.Start(); err == nil {
				logf("app window: %s", exe)
				return cmd
			}
		}
		// Fall back to the system default browser (no watched process).
		if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err == nil {
			logf("default browser")
			return nil
		}
	case "darwin":
		if err := exec.Command("open", url).Start(); err == nil {
			return nil
		}
	default:
		for _, opener := range []string{"xdg-open", "firefox", "chromium", "google-chrome"} {
			if _, err := exec.LookPath(opener); err == nil {
				if err := exec.Command(opener, url).Start(); err == nil {
					return nil
				}
			}
		}
	}
	logf("could not launch a browser; open %s manually", url)
	return nil
}

func logf(format string, args ...any) {
	line := fmt.Sprintf("%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
	os.Stderr.WriteString(line)
	if f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		f.WriteString(line)
		f.Close()
	}
}

func cacheRoot() string {
	if dir, err := os.UserCacheDir(); err == nil {
		return filepath.Join(dir, "sakplayer")
	}
	return filepath.Join(os.TempDir(), "sakplayer")
}

func logPath() string {
	if dir, err := os.UserCacheDir(); err == nil {
		_ = os.MkdirAll(dir, 0o755)
		return filepath.Join(dir, "sakplayer.log")
	}
	return filepath.Join(os.TempDir(), "sakplayer.log")
}

func fatal(err error) {
	logf("fatal: %v", err)
	os.Exit(1)
}
