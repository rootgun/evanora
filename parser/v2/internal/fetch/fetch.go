// Package fetch — HTTP-слой v2 (Ф4): Get — один запрос с User-Agent,
// таймаутом и паузой rate (delay + jitter) перед каждым сетевым запросом;
// Fetch — ретраи/бэкофф/анти-бот (следующая задача плана Ф4).
package fetch

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
)

// Options — параметры клиента (конфиг v2): UserAgent — rate.user_agent,
// TimeoutMS — rate.timeout_ms, DelayMS — пауза перед каждым сетевым
// запросом, JitterMS — случайная добавка 0..JitterMS к паузе, Retries —
// доп. попытки после первой (Fetch, Task 2). Robots — место под Task 3
// (robots.txt): поведение при true появится вместе с кэшем правил.
type Options struct {
	UserAgent string
	TimeoutMS int
	DelayMS   int
	JitterMS  int
	Retries   int
	Robots    bool
}

// Client — HTTP-клиент v2. sleep — инъекция пауз для тестов
// (NewWithNowSleep): в проде это time.Sleep.
type Client struct {
	opts       Options
	httpClient *http.Client
	sleep      func(time.Duration)
}

// New создаёт клиент с боевой паузой time.Sleep.
func New(opts Options) *Client {
	return NewWithNowSleep(opts, time.Sleep)
}

// NewWithNowSleep — то же, но паузы идут через инъекцию sleep (тесты:
// запись длительностей без реального ожидания).
func NewWithNowSleep(opts Options, sleep func(time.Duration)) *Client {
	return &Client{
		opts:       opts,
		httpClient: &http.Client{Timeout: time.Duration(opts.TimeoutMS) * time.Millisecond},
		sleep:      sleep,
	}
}

// jitter — случайная добавка к паузе: 0..JitterMS-1 мс (границы паузы
// [DelayMS, DelayMS+JitterMS), PARITY-тест); при JitterMS<=0 — 0.
func (c *Client) jitter() int {
	if c.opts.JitterMS <= 0 {
		return 0
	}
	return rand.Intn(c.opts.JitterMS)
}

// Get выполняет ОДИН запрос: пауза DelayMS+rand(0..JitterMS) → GET с UA и
// Timeout. 2xx → (тело, nil); не-2xx → ошибка формата v1
// «http %d for %s»; сетевая ошибка/таймаут → «get %s: %w».
func (c *Client) Get(rawURL string) (string, error) {
	// Пауза перед каждым сетевым запросом, включая первый (выбор v2:
	// при последовательных джобах Ф6 это и есть «между запросами»).
	c.sleep(time.Duration(c.opts.DelayMS+c.jitter()) * time.Millisecond)

	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("get %s: %w", rawURL, err)
	}
	req.Header.Set("User-Agent", c.opts.UserAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("get %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("get %s: %w", rawURL, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("http %d for %s", resp.StatusCode, rawURL)
	}
	return string(body), nil
}
