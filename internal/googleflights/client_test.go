package googleflights

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetries(t *testing.T) {
	for _, first := range []string{"blocked", "429", "503", "deadline", "home"} {
		t.Run(first, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fixture := "USD"
				if calls.Add(1) == 1 {
					switch first {
					case "429", "deadline":
						w.WriteHeader(429)
						return
					case "503":
						w.WriteHeader(503)
						return
					default:
						fixture = first
					}
				}
				b, err := os.ReadFile("testdata/" + fixture + ".html")
				if err != nil {
					t.Error(err)
				}
				w.Write(b)
			}))
			defer server.Close()
			c := NewClient(URLOptions{Currency: "USD"})
			c.BaseURL = server.URL
			u, _ := c.URL(NewTFS())
			timeout := 3 * time.Second
			if first == "deadline" {
				timeout = 100 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(t.Context(), timeout)
			defer cancel()
			f, n, err := c.Search(ctx, u, "2027-01-20")
			switch first {
			case "deadline":
				if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, ErrUpstream) || n != 1 {
					t.Fatal(n, err)
				}
			case "home":
				if err != ErrRouteNotFound || n != 1 {
					t.Fatal(n, err)
				}
			default:
				if err != nil || n != 2 || len(f) != 2 {
					t.Fatal(f, n, err)
				}
			}
		})
	}
}
