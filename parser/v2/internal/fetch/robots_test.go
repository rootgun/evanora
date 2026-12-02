package fetch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// robotsDemo — текст из брифа Task 3: группа «MyBot» (Disallow: /private) и
// группа «*» (Disallow: /search + Allow: /search/public).
const robotsDemo = `User-agent: MyBot
Disallow: /private

User-agent: *
Disallow: /search
Allow: /search/public
`

func TestParseRobots_OwnGroup(t *testing.T) {
	r := parseRobots(robotsDemo, "MyBot")
	if r.allowed("/private") {
		t.Error(`allowed("/private") = true, ожидалось false (своя группа MyBot)`)
	}
	if !r.allowed("/other") {
		t.Error(`allowed("/other") = false, ожидалось true`)
	}
}

func TestParseRobots_StarGroupForOtherAgent(t *testing.T) {
	r := parseRobots(robotsDemo, "SomeAgent")
	if r.allowed("/search") {
		t.Error(`allowed("/search") = true, ожидалось false (группа «*»)`)
	}
	if !r.allowed("/search/public") {
		t.Error(`allowed("/search/public") = false, ожидалось true (Allow длиннее)`)
	}
}

func TestParseRobots_EmptyDisallowAllowsAll(t *testing.T) {
	r := parseRobots("User-agent: *\nDisallow:\n", "AnyBot")
	for _, p := range []string{"/", "/anything", "/private/x"} {
		if !r.allowed(p) {
			t.Errorf("allowed(%q) = false, ожидалось true (пустой «Disallow:» = полное разрешение)", p)
		}
	}
}

func TestParseRobots_GarbageAllowsAll(t *testing.T) {
	r := parseRobots("это вообще не robots.txt\nстрока без директив\n", "AnyBot")
	if !r.allowed("/x") {
		t.Error("битый текст должен давать allow-all")
	}
}

// robotsServer — httptest-сервер, считающий запросы именно /robots.txt
// (потокобезопасно) и вызывающий h для каждого запроса.
func robotsServer(h func(w http.ResponseWriter, r *http.Request)) (*httptest.Server, *int32) {
	var robotsCalls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			atomic.AddInt32(&robotsCalls, 1)
		}
		h(w, r)
	}))
	return srv, &robotsCalls
}

// TestGet_RobotsBlockedAllowedCached — сетевая связка: Disallow → ErrRobots
// (строка v1 дословно), разрешённый путь проходит, правила кэшируются —
// /robots.txt запрошен ровно один раз при нескольких Get.
func TestGet_RobotsBlockedAllowedCached(t *testing.T) {
	srv, robotsCalls := robotsServer(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nDisallow: /blocked\n")
		case "/blocked":
			fmt.Fprint(w, "blocked page")
		default:
			fmt.Fprint(w, "ok")
		}
	})
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 5000, Robots: true}, noSleep)
	_, err := c.Get(context.Background(), srv.URL+"/blocked")
	if !errors.Is(err, ErrRobots) {
		t.Fatalf("Get blocked: err = %v, ожидался ErrRobots", err)
	}
	if err.Error() != "URL blocked by robots.txt" {
		t.Fatalf("err = %q, ожидалась строка v1 дословно", err.Error())
	}
	body, err := c.Get(context.Background(), srv.URL+"/allowed")
	if err != nil {
		t.Fatalf("Get allowed: %v", err)
	}
	if body != "ok" {
		t.Fatalf("body = %q, ожидалось %q", body, "ok")
	}
	if _, err := c.Get(context.Background(), srv.URL+"/blocked"); !errors.Is(err, ErrRobots) {
		t.Fatalf("второй Get blocked: err = %v, ожидался ErrRobots", err)
	}
	if got := atomic.LoadInt32(robotsCalls); got != 1 {
		t.Fatalf("запросов /robots.txt = %d, ожидался 1 (правила кэшируются)", got)
	}
}

func TestGet_Robots404AllowsAll(t *testing.T) {
	srv, robotsCalls := robotsServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, "ok")
	})
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 5000, Robots: true}, noSleep)
	body, err := c.Get(context.Background(), srv.URL+"/anything")
	if err != nil {
		t.Fatalf("Get при 404 robots.txt: %v", err)
	}
	if body != "ok" {
		t.Fatalf("body = %q, ожидалось %q", body, "ok")
	}
	if got := atomic.LoadInt32(robotsCalls); got != 1 {
		t.Fatalf("запросов /robots.txt = %d, ожидался 1", got)
	}
}

func TestGet_RobotsGarbageAllowsAll(t *testing.T) {
	srv, robotsCalls := robotsServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			fmt.Fprint(w, "совсем не директивы, просто мусор")
			return
		}
		fmt.Fprint(w, "ok")
	})
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 5000, Robots: true}, noSleep)
	if _, err := c.Get(context.Background(), srv.URL+"/anything"); err != nil {
		t.Fatalf("Get при мусорном robots.txt: %v", err)
	}
	if got := atomic.LoadInt32(robotsCalls); got != 1 {
		t.Fatalf("запросов /robots.txt = %d, ожидался 1", got)
	}
}

// TestGet_RobotsNetworkFailAllowsAll — обрыв сети при загрузке robots.txt:
// allow-all, без ретраев (robots запрошен один раз), целевой запрос проходит.
func TestGet_RobotsNetworkFailAllowsAll(t *testing.T) {
	srv, robotsCalls := robotsServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			// Обрываем соединение: сетевая ошибка на стороне клиента.
			hj, ok := w.(http.Hijacker)
			if !ok {
				t.Error("сервер не поддерживает Hijacker")
				return
			}
			conn, _, err := hj.Hijack()
			if err != nil {
				t.Errorf("Hijack: %v", err)
				return
			}
			conn.Close()
			return
		}
		fmt.Fprint(w, "ok")
	})
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 5000, Robots: true}, noSleep)
	body, err := c.Get(context.Background(), srv.URL+"/anything")
	if err != nil {
		t.Fatalf("Get при сетевом сбое robots.txt: %v", err)
	}
	if body != "ok" {
		t.Fatalf("body = %q, ожидалось %q", body, "ok")
	}
	if got := atomic.LoadInt32(robotsCalls); got != 1 {
		t.Fatalf("запросов /robots.txt = %d, ожидался 1 (без ретраев)", got)
	}
}

// TestGet_RobotsFalseNotRequested — Robots=false: /robots.txt не запрашивается.
func TestGet_RobotsFalseNotRequested(t *testing.T) {
	srv, robotsCalls := robotsServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			t.Error("/robots.txt не должен запрашиваться при Robots=false")
		}
		fmt.Fprint(w, "ok")
	})
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 5000}, noSleep)
	if _, err := c.Get(context.Background(), srv.URL+"/anything"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got := atomic.LoadInt32(robotsCalls); got != 0 {
		t.Fatalf("запросов /robots.txt = %d, ожидалось 0", got)
	}
}

// TestGet_RobotsLoadPauses — загрузка robots.txt идёт с паузой клиента:
// первый Get с Robots=true даёт две паузы (robots + основной запрос).
func TestGet_RobotsLoadPauses(t *testing.T) {
	rec := &sleepRecorder{}
	srv, _ := robotsServer(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "User-agent: *\n")
	})
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 5000, DelayMS: 100, JitterMS: 0, Robots: true}, rec.sleep)
	if _, err := c.Get(context.Background(), srv.URL+"/anything"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(rec.pauses) != 2 {
		t.Fatalf("пауз = %d, ожидалось 2 (robots + запрос): %v", len(rec.pauses), rec.pauses)
	}
	for i, p := range rec.pauses {
		if p != 100*time.Millisecond {
			t.Errorf("пауза[%d] = %v, ожидалось 100ms", i, p)
		}
	}
}

// TestFetch_RobotsBlockedNotRetried — ErrRobots не ретраебелен: запрет
// robots.txt не изменится между попытками, ошибка доходит до вызывающего
// как ErrRobots (errors.Is).
func TestFetch_RobotsBlockedNotRetried(t *testing.T) {
	var targetCalls int32
	srv, robotsCalls := robotsServer(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nDisallow: /blocked\n")
		default:
			atomic.AddInt32(&targetCalls, 1)
			fmt.Fprint(w, "blocked page")
		}
	})
	defer srv.Close()

	c := NewWithNowSleep(Options{UserAgent: "evanora-test/1.0", TimeoutMS: 1000, DelayMS: 0, JitterMS: 0, Retries: 3, Robots: true}, noSleep)
	err := c.Fetch(context.Background(), srv.URL+"/blocked", func(body string) error {
		t.Error("handle не должен вызываться для заблокированного URL")
		return nil
	})
	if !errors.Is(err, ErrRobots) {
		t.Fatalf("Fetch: err = %v, ожидался ErrRobots без ретраев", err)
	}
	if got := atomic.LoadInt32(robotsCalls); got != 1 {
		t.Fatalf("запросов /robots.txt = %d, ожидался 1", got)
	}
	if got := atomic.LoadInt32(&targetCalls); got != 0 {
		t.Fatalf("запросов цели = %d, ожидалось 0", got)
	}
}
