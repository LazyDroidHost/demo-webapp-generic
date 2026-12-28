// A small web app for LazyDroidHost: one button for everybody, counted in a SQLite database on the phone.
package main

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed page
var page embed.FS

type counter struct {
	db *sql.DB

	resets    sync.Mutex
	mu        sync.Mutex
	listeners map[chan int]bool
}

func main() {
	log.SetFlags(0) // LazyDroidHost writes the time next to each line.
	dir := env("LDH_DATA", ".")
	db, err := sql.Open("sqlite", filepath.Join(dir, "demo.db")+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS presses (at INTEGER NOT NULL)"); err != nil {
		log.Fatal("Can't open the database: ", err)
	}
	c := &counter{db: db, listeners: map[chan int]bool{}}
	started := time.Now()

	files, _ := fs.Sub(page, "page")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(files))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, "no database", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /api/about", func(w http.ResponseWriter, r *http.Request) {
		n, err := c.count()
		if err != nil {
			fail(w, err)
			return
		}
		answer(w, map[string]any{
			"headline": env("HEADLINE", "One button, one phone"), "color": env("COLOR", "violet"), "canReset": os.Getenv("PASSWORD") != "",
			"count": n, "version": env("LDH_VERSION", "dev"), "started": started.UnixMilli(), "go": runtime.Version(), "processor": runtime.GOARCH,
		})
	})
	mux.HandleFunc("POST /api/press", func(w http.ResponseWriter, r *http.Request) {
		if _, err := db.ExecContext(r.Context(), "INSERT INTO presses VALUES (?)", time.Now().UnixMilli()); err != nil {
			fail(w, err)
			return
		}
		n, err := c.count()
		if err != nil {
			fail(w, err)
			return
		}
		c.tell(n)
		answer(w, map[string]any{"count": n})
	})
	mux.HandleFunc("POST /api/reset", c.reset)
	mux.HandleFunc("GET /api/live", c.live)

	// Only this phone can reach it. LazyDroidHost hands on the visitors.
	server := &http.Server{Addr: env("HOST", "127.0.0.1") + ":" + env("PORT", "8080"), Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	stop, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	go func() {
		<-stop.Done()
		server.Close()
	}()
	log.Print("Version ", env("LDH_VERSION", "dev"), ", listening on ", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	log.Print("Stopping. Closing the database.")
	if err := db.Close(); err != nil {
		log.Fatal(err)
	}
}

// reset takes the number back to zero, for whoever knows the password from the settings in LazyDroidHost.
func (c *counter) reset(w http.ResponseWriter, r *http.Request) {
	right := []byte(os.Getenv("PASSWORD"))
	// One after the other, and slowly: nobody gets to try many passwords.
	c.resets.Lock()
	defer c.resets.Unlock()
	time.Sleep(500 * time.Millisecond)
	if len(right) == 0 || subtle.ConstantTimeCompare(right, []byte(r.PostFormValue("password"))) != 1 {
		http.Error(w, "Wrong password.", http.StatusForbidden)
		return
	}
	if _, err := c.db.ExecContext(r.Context(), "DELETE FROM presses"); err != nil {
		fail(w, err)
		return
	}
	c.tell(0)
	answer(w, map[string]any{"count": 0})
}

func (c *counter) count() (n int, err error) {
	err = c.db.QueryRow("SELECT count(*) FROM presses").Scan(&n)
	return n, err
}

func (c *counter) tell(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for listener := range c.listeners {
		select {
		case <-listener: // It hasn't sent the last one yet, and nobody needs that anymore.
		default:
		}
		listener <- n
	}
}

// live sends each new number to an open page, as "server-sent events".
func (c *counter) live(w http.ResponseWriter, r *http.Request) {
	news := make(chan int, 1)
	c.mu.Lock()
	c.listeners[news] = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.listeners, news)
		c.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	out := http.NewResponseController(w)
	pause := time.NewTicker(20 * time.Second)
	defer pause.Stop()
	for text := ": hello\n\n"; ; {
		if _, err := fmt.Fprint(w, text); err != nil || out.Flush() != nil {
			return
		}
		select {
		case n := <-news:
			text = fmt.Sprintf("data: %d\n\n", n)
		case <-pause.C:
			text = ": still here\n\n"
		case <-r.Context().Done():
			return
		}
	}
}

func answer(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Something went wrong.", http.StatusInternalServerError)
}

func env(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return otherwise
}
