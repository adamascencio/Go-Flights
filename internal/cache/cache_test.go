package cache

import (
	"os"
	"testing"
	"time"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func TestStore(t *testing.T) {
	root := t.TempDir()
	for _, key := range []string{"XDG_CACHE_HOME", "HOME", "LocalAppData"} {
		t.Setenv(key, root)
	}
	s := Open("1", 10*time.Minute)
	e := Entry{time.Now().Add(-time.Minute), []gf.FlightResult{}}
	s.Put("url", e)
	if _, ok := s.Get("url"); !ok {
		t.Fatal("miss")
	}
	if _, ok := Open("2", time.Hour).Get("url"); ok {
		t.Fatal("old schema")
	}
	if _, ok := Open("1", time.Second).Get("url"); ok {
		t.Fatal("expired hit")
	}
	if err := os.WriteFile(s.path("url"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Get("url"); ok {
		t.Fatal("corrupt hit")
	}
	for url, age := range map[string]int{"old": 11, "keep": 9} {
		s.Put(url, e)
		stamp := time.Now().Add(-time.Duration(age) * 24 * time.Hour)
		if err := os.Chtimes(s.path(url), stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	Open("1", time.Hour)
	if _, err := os.Stat(s.path("old")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.path("keep")); err != nil {
		t.Fatal(err)
	}
}
