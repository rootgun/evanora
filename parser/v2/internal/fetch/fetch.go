// Package fetch — HTTP-слой v2 (Ф4): Get — один запрос с User-Agent,
// таймаутом и паузой rate (delay + jitter) перед каждым сетевым запросом;
// Fetch — ретраи, бэкофф и анти-бот (sources.ErrBlocked) с ошибкой
// исчерпания формата v1 (RECON §1).
package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"evanora/parser/v2/internal/sources"
)

// Options — параметры клиента (конфиг v2): UserAgent — rate.user_agent,
// TimeoutMS — rate.timeout_ms, DelayMS — пауза перед каждым сетевым
// запросом, JitterMS — случайная добавка 0..JitterMS к паузе, Retries —
// доп. попытки после первой (Fetch). Robots — уважать robots.txt (R3):
// при true Get проверяет правила хоста (кэш на клиенте), Disallow → ErrRobots.
type Options struct {
	UserAgent string
	TimeoutMS int
	DelayMS   int
	JitterMS  int
	Retries   int
	Robots    bool
}

// Client — HTTP-клиент v2. sleep — инъекция пауз для тестов
// (NewWithNowSleep): в проде это time.Sleep. robots — кэш правил
// robots.txt по ключу «scheme://host» (R3), robotsMu — его защита:
// клиент может использоваться из нескольких горутин.
type Client struct {
	opts       Options
	httpClient *http.Client
	sleep      func(time.Duration)

	robotsMu sync.Mutex
	robots   map[string]*robotRules
}

// statusError — не-2xx ответ. Сообщение — формат v1 «http %d for %s»;
// тип нужен Fetch, чтобы отличить 5xx (ретраебельно) от прочих 4xx.
type statusError struct {
	code int
	url  string
}

func (e *statusError) Error() string { return fmt.Sprintf("http %d for %s", e.code, e.url) }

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
		robots:     make(map[string]*robotRules),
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

// rateDelay — длительность rate-паузы перед сетевым запросом:
// DelayMS + jitter.
func (c *Client) rateDelay() time.Duration {
	return time.Duration(c.opts.DelayMS+c.jitter()) * time.Millisecond
}

// pause ждёт d через инъекцию sleep с учётом отмены контекста: отмена
// проверяется до ожидания и прерывает его (прод: time.Sleep в горутине,
// select на ctx.Done; тесты: мгновенная запись длительности).
func (c *Client) pause(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	done := make(chan struct{})
	go func() {
		c.sleep(d)
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Get выполняет ОДИН запрос: при Robots=true — сначала проверка robots.txt
// хоста (правила загружаются одним запросом и кэшируются; Disallow →
// ErrRobots, сбой загрузки → allow-all); затем пауза DelayMS+rand(0..JitterMS)
// → GET с UA и Timeout. 2xx → (тело, nil); не-2xx → ошибка формата v1
// «http %d for %s»; сетевая ошибка/таймаут → «get %s: %w».
// Отмена ctx прерывает паузу и запрос.
func (c *Client) Get(ctx context.Context, rawURL string) (string, error) {
	if c.opts.Robots && !c.robotsAllowed(ctx, rawURL) {
		return "", ErrRobots
	}
	return c.request(ctx, rawURL)
}

// request — пауза DelayMS+rand(0..JitterMS) → GET с UA и Timeout, БЕЗ
// проверки robots (используется и для загрузки robots.txt, чтобы не
// зациклиться). 2xx → (тело, nil); не-2xx → ошибка формата v1
// «http %d for %s»; сетевая ошибка/таймаут → «get %s: %w».
// Отмена ctx прерывает паузу и запрос.
func (c *Client) request(ctx context.Context, rawURL string) (string, error) {
	// Пауза перед каждым сетевым запросом, включая первый (выбор v2:
	// при последовательных джобах Ф6 это и есть «между запросами»).
	if err := c.pause(ctx, c.rateDelay()); err != nil {
		return "", fmt.Errorf("get %s: %w", rawURL, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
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
		return "", &statusError{code: resp.StatusCode, url: rawURL}
	}
	return string(body), nil
}

// Fetch выполняет до Retries+1 попыток: Get + handle(body) при 2xx.
// Ретраебельно: сетевая ошибка/таймаут Get, HTTP 5xx, sources.ErrBlocked
// от handle. НЕ ретраебельно: прочие 4xx (Get вернул «http NNN …») и
// любые ошибки handle, кроме ErrBlocked. Перед повторной попыткой N
// (N=2..Retries+1) — бэкофф-пауза TimeoutMS*(N-1) (выбор v2; эталон
// ≈65 с между ретраями — PARITY). После исчерпания — ошибка формата
// RECON §1: «fetch %s after retries: %v», где %v — последняя причина.
func (c *Client) Fetch(ctx context.Context, rawURL string, handle func(body string) error) error {
	var lastErr error
	for n := 1; n <= c.opts.Retries+1; n++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("fetch %s: %w", rawURL, err)
		}
		if n > 1 {
			// Бэкофф-пауза перед повторной попыткой N: TimeoutMS*(N-1).
			if err := c.pause(ctx, time.Duration(c.opts.TimeoutMS*(n-1))*time.Millisecond); err != nil {
				return fmt.Errorf("fetch %s: %w", rawURL, err)
			}
		}

		body, err := c.Get(ctx, rawURL)
		if err != nil {
			// Отмена/истечение решается по состоянию ctx вызывающего, а не
			// по ошибке Get: Client.Timeout оборачивает свой таймаут как
			// context.DeadlineExceeded — это обычный таймаут запроса,
			// ретраебельный (RECON §1).
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("fetch %s: %w", rawURL, err)
			}
			// Запрет robots.txt не изменится между попытками — не
			// ретраебельно, ошибка доходит до вызывающего как ErrRobots.
			if errors.Is(err, ErrRobots) {
				return err
			}
			var se *statusError
			if errors.As(err, &se) {
				if se.code < 500 {
					return err // прочие 4xx — не ретраебельно
				}
				lastErr = err // 5xx — ретраебельно
				continue
			}
			lastErr = err // сетевая ошибка/таймаут — ретраебельно
			continue
		}

		if err := handle(body); err != nil {
			if errors.Is(err, sources.ErrBlocked) {
				lastErr = err // анти-бот страница — ретраебельно
				continue
			}
			return err // битый HTML и пр. — не ретраебельно
		}
		return nil
	}
	return fmt.Errorf("fetch %s after retries: %v", rawURL, lastErr)
}
