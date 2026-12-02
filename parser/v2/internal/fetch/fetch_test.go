package fetch

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// sleepRecorder — инъекция пауз: вместо реального ожидания копит
// длительности, чтобы тесты проверяли паузы без sleep.
type sleepRecorder struct {
	pauses []time.Duration
}

func (r *sleepRecorder) sleep(d time.Duration) {
	r.pauses = append(r.pauses, d)
}

// noSleep — заглушка пауз, когда длительности не проверяются.
func noSleep(time.Duration) {}

func TestGet_BodyOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok-body")
	}))
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 5000}, noSleep)
	body, err := c.Get(srv.URL + "/ok")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if body != "ok-body" {
		t.Fatalf("body = %q, want %q", body, "ok-body")
	}
}

func TestGet_HTTPStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := NewWithNowSleep(Options{TimeoutMS: 5000}, noSleep)
	_, err := c.Get(srv.URL + "/err")
	if err == nil {
		t.Fatal("want error for 503, got nil")
	}
	want := fmt.Sprintf("http 503 for %s/err", srv.URL)
	if err.Error() != want {
		t.Fatalf("err = %q, want %q", err.Error(), want)
	}
}

func TestGet_NetworkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	c := NewWithNowSleep(Options{TimeoutMS: 5000}, noSleep)
	_, err := c.Get(url)
	if err == nil {
		t.Fatal("want network error, got nil")
	}
	if !strings.HasPrefix(err.Error(), "get "+url) {
		t.Fatalf("err = %q, want prefix %q", err.Error(), "get "+url)
	}
}

func TestGet_UserAgent(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
	}))
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 5000}, noSleep)
	if _, err := c.Get(srv.URL); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != "evanora-test/1.0" {
		t.Fatalf("User-Agent = %q, want %q", got, "evanora-test/1.0")
	}
}

func TestGet_PauseExact(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 5000, DelayMS: 1100, JitterMS: 0}, rec.sleep)
	if _, err := c.Get(srv.URL); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(rec.pauses) != 1 {
		t.Fatalf("pauses count = %d, want 1", len(rec.pauses))
	}
	if rec.pauses[0] != 1100*time.Millisecond {
		t.Fatalf("pause = %v, want exactly 1100ms", rec.pauses[0])
	}
}

func TestGet_PauseJitter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 5000, DelayMS: 1100, JitterMS: 400}, rec.sleep)
	for i := 0; i < 10; i++ {
		rec.pauses = nil
		if _, err := c.Get(srv.URL); err != nil {
			t.Fatalf("Get: %v", err)
		}
		if len(rec.pauses) != 1 {
			t.Fatalf("pauses count = %d, want 1", len(rec.pauses))
		}
		p := rec.pauses[0]
		if p < 1100*time.Millisecond || p >= 1500*time.Millisecond {
			t.Fatalf("pause = %v, want in [1100ms, 1500ms)", p)
		}
	}
}
