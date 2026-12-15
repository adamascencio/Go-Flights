package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adamascencio/Go-Flights/internal/cache"
	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

func TestRefresh(t *testing.T) {
	root := t.TempDir()
	for _, key := range []string{"XDG_CACHE_HOME", "HOME", "LocalAppData"} {
		t.Setenv(key, root)
	}
	s := cache.Open(schemaVersion, time.Hour)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			w.Write([]byte("broken"))
		case 2:
			w.Write([]byte("<title>A to B | Google Flights</title>"))
		default:
			b, _ := os.ReadFile("../googleflights/testdata/USD.html")
			w.Write(b)
		}
	}))
	defer server.Close()
	c := gf.NewClient(gf.URLOptions{Currency: "USD"})
	c.BaseURL = server.URL
	q := Request{From: "LAX", To: "MEX", Date: day(1)}
	if err := q.Validate(); err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct {
		refresh, hit bool
		count        int
	}{{false, false, 0}, {false, false, 0}, {false, true, 0}, {true, false, 2}, {false, true, 2}} {
		d := fetchDate(c, s, want.refresh, q.Date)(t.Context(), q.Queries()[0])
		if (d.err != nil) != (i == 0) || d.meta.Cached != want.hit || len(d.flights) != want.count {
			t.Fatal(i, d)
		}
	}
	if calls.Load() != 3 {
		t.Fatal(calls.Load())
	}
}

func TestLive(t *testing.T) {
	if os.Getenv("GO_FLIGHTS_LIVE") != "1" {
		t.Skip("opt in with GO_FLIGHTS_LIVE=1")
	}
	var out, stderr bytes.Buffer
	code := Run([]string{"-output", "json", "-from", "LAX", "-to", "MEX", "-date", day(35), "-no-cache", "-limit", "1"}, nil, &out, &stderr)
	var r response
	if code != 0 || json.Unmarshal(out.Bytes(), &r) != nil || r.Count != 1 || r.Meta.Cached {
		t.Fatal(code, out.String(), stderr.String())
	}
}
