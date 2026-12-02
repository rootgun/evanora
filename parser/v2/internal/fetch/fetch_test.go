package fetch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"evanora/parser/v2/internal/sources"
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

// counterServer — тестовый сервер, считающий запросы (потокобезопасно) и
// вызывающий h для каждого из них.
func counterServer(h func(n int32, w http.ResponseWriter, r *http.Request)) (*httptest.Server, *int32) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		h(n, w, r)
	}))
	return srv, &calls
}

// rtFunc — RoundTripper из функции: инъекция сетевых ошибок без сети.
type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGet_BodyOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok-body")
	}))
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 5000}, noSleep)
	body, err := c.Get(context.Background(), srv.URL+"/ok")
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
	_, err := c.Get(context.Background(), srv.URL+"/err")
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
	_, err := c.Get(context.Background(), url)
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
	if _, err := c.Get(context.Background(), srv.URL); err != nil {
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
	if _, err := c.Get(context.Background(), srv.URL); err != nil {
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
		if _, err := c.Get(context.Background(), srv.URL); err != nil {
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

func TestFetch_RetriesThenSuccess(t *testing.T) {
	srv, calls := counterServer(func(n int32, w http.ResponseWriter, r *http.Request) {
		if n < 4 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		fmt.Fprint(w, "ok")
	})
	defer srv.Close()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 1000, DelayMS: 10, JitterMS: 0, Retries: 3}, rec.sleep)
	handled := 0
	err := c.Fetch(context.Background(), srv.URL, func(body string) error {
		handled++
		if body != "ok" {
			t.Errorf("handle body = %q, want %q", body, "ok")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got := atomic.LoadInt32(calls); got != 4 {
		t.Fatalf("server calls = %d, want 4", got)
	}
	if handled != 1 {
		t.Fatalf("handle calls = %d, want 1", handled)
	}
	// Пауз всего 7: rate перед каждой из 4 попыток + бэкофф перед
	// попытками 2,3,4 (TimeoutMS×1, ×2, ×3).
	want := []time.Duration{
		10 * time.Millisecond,   // rate, попытка 1
		1000 * time.Millisecond, // бэкофф перед попыткой 2
		10 * time.Millisecond,   // rate, попытка 2
		2000 * time.Millisecond, // бэкофф перед попыткой 3
		10 * time.Millisecond,   // rate, попытка 3
		3000 * time.Millisecond, // бэкофф перед попыткой 4
		10 * time.Millisecond,   // rate, попытка 4
	}
	if len(rec.pauses) != len(want) {
		t.Fatalf("pauses = %v, want %d pauses %v", rec.pauses, len(want), want)
	}
	for i := range want {
		if rec.pauses[i] != want[i] {
			t.Fatalf("pause[%d] = %v, want %v (all: %v)", i, rec.pauses[i], want[i], rec.pauses)
		}
	}
}

func TestFetch_Exhausted502(t *testing.T) {
	srv, calls := counterServer(func(n int32, w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})
	defer srv.Close()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 1000, DelayMS: 0, JitterMS: 0, Retries: 2}, rec.sleep)
	err := c.Fetch(context.Background(), srv.URL, func(body string) error {
		t.Error("handle must not be called on 502")
		return nil
	})
	if err == nil {
		t.Fatal("want error after retries exhausted, got nil")
	}
	want := fmt.Sprintf("fetch %s after retries: http 502 for %s", srv.URL, srv.URL)
	if err.Error() != want {
		t.Fatalf("err = %q, want %q", err.Error(), want)
	}
	if got := atomic.LoadInt32(calls); got != 3 {
		t.Fatalf("server calls = %d, want 3", got)
	}
	// 3 rate-паузы + 2 бэкоффа.
	if len(rec.pauses) != 5 {
		t.Fatalf("pauses count = %d, want 5 (%v)", len(rec.pauses), rec.pauses)
	}
}

func TestFetch_BlockedRetried(t *testing.T) {
	srv, calls := counterServer(func(n int32, w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "unusual traffic page")
	})
	defer srv.Close()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 1000, DelayMS: 0, JitterMS: 0, Retries: 2}, rec.sleep)
	handled := 0
	err := c.Fetch(context.Background(), srv.URL, func(body string) error {
		handled++
		if handled < 3 {
			return sources.ErrBlocked
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if handled != 3 {
		t.Fatalf("handle calls = %d, want 3", handled)
	}
	if got := atomic.LoadInt32(calls); got != 3 {
		t.Fatalf("server calls = %d, want 3", got)
	}
}

func TestFetch_HandleErrorNotRetried(t *testing.T) {
	srv, calls := counterServer(func(n int32, w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "broken html")
	})
	defer srv.Close()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 1000, DelayMS: 0, JitterMS: 0, Retries: 3}, rec.sleep)
	handleErr := errors.New("битый html: нет карточки")
	err := c.Fetch(context.Background(), srv.URL, func(body string) error {
		return handleErr
	})
	if !errors.Is(err, handleErr) {
		t.Fatalf("err = %v, want handleErr immediately (no retries)", err)
	}
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("server calls = %d, want 1 (no retries)", got)
	}
}

func TestFetch_404NotRetried(t *testing.T) {
	srv, calls := counterServer(func(n int32, w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	defer srv.Close()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 1000, DelayMS: 0, JitterMS: 0, Retries: 3}, rec.sleep)
	err := c.Fetch(context.Background(), srv.URL, func(body string) error {
		t.Error("handle must not be called on 404")
		return nil
	})
	if err == nil {
		t.Fatal("want error for 404, got nil")
	}
	want := fmt.Sprintf("http 404 for %s", srv.URL)
	if err.Error() != want {
		t.Fatalf("err = %q, want %q", err.Error(), want)
	}
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("server calls = %d, want 1 (no retries)", got)
	}
	// Только rate-пауза первой попытки, без бэкоффов.
	if len(rec.pauses) != 1 {
		t.Fatalf("pauses count = %d, want 1 (%v)", len(rec.pauses), rec.pauses)
	}
}

func TestFetch_RetriesZero(t *testing.T) {
	srv, calls := counterServer(func(n int32, w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})
	defer srv.Close()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 1000, DelayMS: 0, JitterMS: 0, Retries: 0}, rec.sleep)
	err := c.Fetch(context.Background(), srv.URL, func(body string) error {
		t.Error("handle must not be called on 502")
		return nil
	})
	want := fmt.Sprintf("fetch %s after retries: http 502 for %s", srv.URL, srv.URL)
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("server calls = %d, want 1", got)
	}
	if len(rec.pauses) != 1 {
		t.Fatalf("pauses count = %d, want 1 (no backoff) (%v)", len(rec.pauses), rec.pauses)
	}
}

func TestFetch_ClientTimeoutRetried(t *testing.T) {
	// Client.Timeout оборачивает свой таймаут как context.DeadlineExceeded
	// (видно и по ошибке «(Client.Timeout exceeded …)»): это НЕ отмена ctx
	// вызывающего — Fetch обязан ретраить и завершиться форматом
	// «fetch … after retries: get …» (RECON §1), а не прерваться сразу.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("transport-based client must not hit the server")
	}))
	defer srv.Close()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 1000, DelayMS: 0, JitterMS: 0, Retries: 2}, rec.sleep)
	// Transport вместо сети: Do обернёт ошибку в url.Error — та же форма,
	// что у реального Client.Timeout («Get "url": context deadline
	// exceeded …»), и errors.Is(err, context.DeadlineExceeded) тоже true.
	c.httpClient = &http.Client{
		Timeout: time.Duration(c.opts.TimeoutMS) * time.Millisecond,
		Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
			return nil, context.DeadlineExceeded
		}),
	}
	err := c.Fetch(context.Background(), srv.URL, func(body string) error {
		t.Error("handle must not be called on network timeout")
		return nil
	})
	if err == nil {
		t.Fatal("want error after retries exhausted, got nil")
	}
	want := fmt.Sprintf("fetch %s after retries: get %s: Get %q: context deadline exceeded", srv.URL, srv.URL, srv.URL)
	if err.Error() != want {
		t.Fatalf("err = %q, want %q", err.Error(), want)
	}
	// Все Retries+1 попыток сделаны (таймаут ретраится): 3 rate-паузы + 2 бэкоффа.
	if len(rec.pauses) != 5 {
		t.Fatalf("pauses count = %d, want 5 (%v)", len(rec.pauses), rec.pauses)
	}
}

func TestFetch_CtxCancelledBeforeCall(t *testing.T) {
	srv, calls := counterServer(func(n int32, w http.ResponseWriter, r *http.Request) {
		t.Error("no network activity expected")
	})
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	rec := &sleepRecorder{}
	c := NewWithNowSleep(Options{TimeoutMS: 1000, DelayMS: 100, JitterMS: 0, Retries: 2}, rec.sleep)
	err := c.Fetch(ctx, srv.URL, func(body string) error {
		t.Error("handle must not be called")
		return nil
	})
	if err == nil {
		t.Fatal("want error for cancelled ctx, got nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled wrapped", err)
	}
	if got := atomic.LoadInt32(calls); got != 0 {
		t.Fatalf("server calls = %d, want 0", got)
	}
	if len(rec.pauses) != 0 {
		t.Fatalf("pauses count = %d, want 0", len(rec.pauses))
	}
}
