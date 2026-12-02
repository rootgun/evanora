// Тесты socials (Task 7): classifySocial — чистая классификация R12
// (alive/dead/unchecked); checkLink — HEAD, 405→GET тем же клиентом,
// редиректы не следуют (ErrUseLastResponse: 3xx живой по первому ответу),
// таймаут клиента → unchecked. Внешней сети нет: httptest.Server, URL
// сервера = rawURL напрямую (без транспорта-инъекции). Единственный
// реальный таймер — тест таймаута (маленький TimeoutMS), план разрешает.
package verify

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestClassifySocial — таблица классификации R12: 2xx/3xx → alive;
// 404/410 → dead; NXDOMAIN (DNSError IsNotFound) → dead; прочее (403/429,
// DNS без IsNotFound, таймаут) → unchecked.
func TestClassifySocial(t *testing.T) {
	cases := []struct {
		name   string
		status int
		err    error
		want   string
	}{
		{"200 → alive", 200, nil, StatusAlive},
		{"301 → alive (3xx живой)", 301, nil, StatusAlive},
		{"404 → dead", 404, nil, StatusDead},
		{"410 → dead", 410, nil, StatusDead},
		{"403 → unchecked", 403, nil, StatusUnchecked},
		{"429 → unchecked", 429, nil, StatusUnchecked},
		{"NXDOMAIN → dead", 0, &net.DNSError{Err: "no such host", Name: "vk.com", IsNotFound: true}, StatusDead},
		{"DNS без IsNotFound → unchecked", 0, &net.DNSError{Err: "server misbehaving", Name: "vk.com"}, StatusUnchecked},
		{"таймаут → unchecked", 0, context.DeadlineExceeded, StatusUnchecked},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := classifySocial(c.status, c.err); got != c.want {
				t.Errorf("classifySocial(%d, %v) = %q, ожидалось %q", c.status, c.err, got, c.want)
			}
		})
	}
}

// TestCheckLinkHead200Alive — 200 на HEAD → alive, ровно один запрос
// (HEAD), ретраев нет.
func TestCheckLinkHead200Alive(t *testing.T) {
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := &http.Client{Timeout: 5 * time.Second}
	if got := checkLink(context.Background(), client, srv.URL); got != StatusAlive {
		t.Errorf("checkLink = %q, ожидалось %q", got, StatusAlive)
	}
	if len(methods) != 1 || methods[0] != http.MethodHead {
		t.Errorf("методы на сервере = %v, ожидалось [HEAD] (один запрос, без ретраев)", methods)
	}
}

// TestCheckLink405FallsBackToGET — 405 на HEAD → повтор GET тем же
// клиентом; ответ GET решает: 200 → alive, 404 → dead.
func TestCheckLink405FallsBackToGET(t *testing.T) {
	cases := []struct {
		name    string
		getCode int
		want    string
	}{
		{"GET 200 → alive", http.StatusOK, StatusAlive},
		{"GET 404 → dead", http.StatusNotFound, StatusDead},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var methods []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				methods = append(methods, r.Method)
				if r.Method == http.MethodHead {
					w.WriteHeader(http.StatusMethodNotAllowed)
					return
				}
				w.WriteHeader(c.getCode)
			}))
			defer srv.Close()

			client := &http.Client{Timeout: 5 * time.Second}
			if got := checkLink(context.Background(), client, srv.URL); got != c.want {
				t.Errorf("checkLink = %q, ожидалось %q", got, c.want)
			}
			if len(methods) != 2 || methods[0] != http.MethodHead || methods[1] != http.MethodGet {
				t.Errorf("методы на сервере = %v, ожидалось [HEAD GET]", methods)
			}
		})
	}
}

// TestCheckLinkRedirectNotFollowed — 301 на HEAD: авто-редиректы
// отключены (ErrUseLastResponse) → alive по первому ответу, на /target
// запроса НЕТ (выбор v2 — PARITY).
func TestCheckLinkRedirectNotFollowed(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Location", "/target")
		w.WriteHeader(http.StatusMovedPermanently)
	}))
	defer srv.Close()

	client := &http.Client{Timeout: 5 * time.Second}
	if got := checkLink(context.Background(), client, srv.URL+"/start"); got != StatusAlive {
		t.Errorf("checkLink = %q, ожидалось %q (301 живой без follow)", got, StatusAlive)
	}
	if len(paths) != 1 || paths[0] != "/start" {
		t.Errorf("пути на сервере = %v, ожидалось [/start] (редирект не проследован)", paths)
	}
}

// TestCheckLinkTimeoutUnchecked — сервер отвечает дольше TimeoutMS клиента
// → unchecked (единственный реальный таймер в тестах батча, план
// разрешает; ответ сервера при этом не читается классификацией как alive).
func TestCheckLinkTimeoutUnchecked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := &http.Client{Timeout: 100 * time.Millisecond}
	if got := checkLink(context.Background(), client, srv.URL); got != StatusUnchecked {
		t.Errorf("checkLink = %q, ожидалось %q (таймаут клиента)", got, StatusUnchecked)
	}
}
