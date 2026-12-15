// Package cache stores successful parsed flight searches across invocations.
// All filesystem failures are treated as misses or skipped writes.
package cache

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

const MaxAge = 10 * 24 * time.Hour

type Store struct {
	dir, version string
	ttl          time.Duration
}

type Entry struct {
	FetchedAt time.Time         `json:"fetched_at"`
	Results   []gf.FlightResult `json:"results"`
}

func Open(version string, ttl time.Duration) Store {
	root, err := os.UserCacheDir()
	if err != nil {
		return Store{}
	}
	s := Store{filepath.Join(root, "go-flights"), version, ttl}
	if os.MkdirAll(s.dir, 0700) != nil {
		return Store{}
	}
	files, _ := os.ReadDir(s.dir)
	cutoff := time.Now().Add(-MaxAge)
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		if info, err := f.Info(); err == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(s.dir, f.Name()))
		}
	}
	return s
}

func (s Store) path(url string) string {
	return filepath.Join(s.dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(s.version+url))))
}

func (s Store) Get(url string) (Entry, bool) {
	if s.dir == "" {
		return Entry{}, false
	}
	data, err := os.ReadFile(s.path(url))
	var e Entry
	if err != nil || json.Unmarshal(data, &e) != nil || e.Results == nil {
		return Entry{}, false
	}
	age := time.Since(e.FetchedAt)
	if age < 0 || age >= s.ttl {
		return Entry{}, false
	}
	for _, f := range e.Results {
		if f.Date == "" || len(f.Airlines) == 0 || f.Departure.LocalTime == "" || f.Arrival.LocalTime == "" || f.Currency == "" || f.PriceBasis == "" {
			return Entry{}, false
		}
	}
	return e, true
}

func (s Store) Put(url string, e Entry) {
	if s.dir == "" {
		return
	}
	file, err := os.CreateTemp(s.dir, ".flight-*")
	if err != nil {
		return
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(e)
	if file.Close() != nil || err != nil {
		return
	}
	_ = os.Rename(file.Name(), s.path(url))
}
