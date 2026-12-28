package main

import (
	"bytes"
	"context"
	_ "embed"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"
)

//go:embed index.html
var embeddedHTML []byte

const heartbeatScript = `<script>
(function () {
  let alive = true;
  const beat = () => {
    if (!alive) return;
    fetch('/_app/heartbeat', { method: 'POST', keepalive: true }).catch(() => {});
  };
  beat();
  const timer = setInterval(beat, 2000);
  window.addEventListener('pagehide', () => {
    alive = false;
    clearInterval(timer);
    try { navigator.sendBeacon('/_app/bye'); } catch (e) {}
  });
})();
</script>
`

func injectHeartbeat(html []byte) []byte {
	marker := []byte("</body>")
	idx := bytes.LastIndex(html, marker)
	if idx == -1 {
		return append(append([]byte{}, html...), []byte(heartbeatScript)...)
	}
	out := make([]byte, 0, len(html)+len(heartbeatScript))
	out = append(out, html[:idx]...)
	out = append(out, []byte(heartbeatScript)...)
	out = append(out, html[idx:]...)
	return out
}

func findAppBrowser() (string, []string) {
	switch runtime.GOOS {
	case "windows":
		var candidates []string
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
			base := os.Getenv(env)
			if base == "" {
				continue
			}
			candidates = append(candidates,
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(base, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
			)
		}
		for _, p := range candidates {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
		for _, name := range []string{"msedge.exe", "chrome.exe", "brave.exe"} {
			if p, err := exec.LookPath(name); err == nil {
				return p, nil
			}
		}
	case "darwin":
		candidates := []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
		for _, p := range candidates {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
	default:
		for _, name := range []string{"google-chrome", "microsoft-edge", "chromium", "chromium-browser", "brave-browser"} {
			if p, err := exec.LookPath(name); err == nil {
				return p, nil
			}
		}
	}
	return "", nil
}

func openWindow(url string) error {
	if browser, prefixArgs := findAppBrowser(); browser != "" {
		args := append(prefixArgs,
			"--app="+url,
			"--window-size=1240,880",
			"--no-first-run",
			"--no-default-browser-check",
		)
		cmd := exec.Command(browser, args...)
		if err := cmd.Start(); err == nil {
			go func() { _ = cmd.Wait() }()
			return nil
		}
	}

	// Fallback: open in the system default browser
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func main() {
	port := flag.Int("port", 0, "Local loopback port (0 picks an available port automatically)")
	noBrowser := flag.Bool("no-browser", false, "Serve locally without launching a window")
	flag.Parse()

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start local server: %v\n", err)
		os.Exit(1)
	}

	url := fmt.Sprintf("http://%s/", ln.Addr().String())
	pageBytes := injectHeartbeat(embeddedHTML)

	var (
		mu        sync.Mutex
		connected bool
		lastSeen  time.Time
		byeAt     time.Time
		startTime = time.Now()
	)

	markAlive := func() {
		mu.Lock()
		connected = true
		lastSeen = time.Now()
		byeAt = time.Time{}
		mu.Unlock()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		markAlive()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(pageBytes)
	})
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/_app/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		markAlive()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/_app/bye", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if connected {
			byeAt = time.Now()
		}
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	shutdownCh := make(chan struct{}, 1)
	requestShutdown := func() {
		select {
		case shutdownCh <- struct{}{}:
		default:
		}
	}

	// OS signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		requestShutdown()
	}()

	// Auto-exit once the app window closes (unless running in --no-browser mode)
	if !*noBrowser {
		go func() {
			ticker := time.NewTicker(500 * time.Millisecond)
			defer ticker.Stop()
			for range ticker.C {
				mu.Lock()
				c := connected
				ls := lastSeen
				ba := byeAt
				mu.Unlock()

				if !c && time.Since(startTime) > 60*time.Second {
					requestShutdown()
					return
				}
				if c && !ba.IsZero() && time.Since(ba) > 3*time.Second {
					requestShutdown()
					return
				}
				if c && time.Since(ls) > 15*time.Second {
					requestShutdown()
					return
				}
			}
		}()
	}

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
			requestShutdown()
		}
	}()

	if *noBrowser {
		fmt.Printf("Serving Contact Center Staffing Calculator at %s\n", url)
	} else {
		_ = openWindow(url)
	}

	<-shutdownCh
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
