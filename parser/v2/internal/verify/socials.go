// socials (Task 7, R12): классификация ответов социальных ссылок и ОДНА
// сетевая проверка без ретраев (HEAD, при 405 — GET). Кэш-логика и бюджет —
// Runner (Task 8). Классификация подтверждена человеком (R12): alive =
// 2xx/3xx; dead = ТОЛЬКО 404/410 и NXDOMAIN; unchecked = всё прочее.
package verify

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
)

// Константы статусов social_checks (колонка social_checks.status).
const (
	StatusAlive     = "alive"
	StatusDead      = "dead"
	StatusUnchecked = "unchecked"
)

// classifySocial — ЧИСТАЯ функция классификации (R12, подтверждено
// человеком): 2xx/3xx → alive; 404/410 → dead; NXDOMAIN (errors.As
// *net.DNSError с IsNotFound) → dead; прочее (403/429/timeout/400/401/5xx,
// DNS-сбои без IsNotFound) → unchecked.
func classifySocial(status int, err error) string {
	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return StatusDead
		}
		return StatusUnchecked
	}
	switch {
	case status >= 200 && status < 400:
		return StatusAlive
	case status == 404 || status == 410:
		return StatusDead
	default:
		return StatusUnchecked
	}
}

// checkLink — ОДНА проверка ссылки без ретраев: HEAD; при 405 — повтор GET
// тем же клиентом, ответ GET решает. Авто-редиректы отключены
// (CheckRedirect → ErrUseLastResponse): 3xx считается живым по первому
// ответу (выбор v2 — PARITY). Таймаут — у переданного клиента
// (Verify.TimeoutMS); классификация — по финальному статусу/ошибке
// (classifySocial).
func checkLink(ctx context.Context, client *http.Client, rawURL string) string {
	// Редиректы выключаются на КОПИИ клиента: переданный не мутируется —
	// Runner делит его с site-фазой (DDG).
	noFollow := *client
	noFollow.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	do := func(method string) (status int, err error) {
		req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
		if err != nil {
			return 0, err
		}
		resp, err := noFollow.Do(req)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()
		// Тело читается до конца в никуда: соединение возвращается в пул
		// (HEAD — пустое; GET — отданный сервером ответ).
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.StatusCode, nil
	}

	status, err := do(http.MethodHead)
	if err == nil && status == http.StatusMethodNotAllowed {
		// 405 на HEAD → повтор GET тем же (без-follow) клиентом.
		status, err = do(http.MethodGet)
	}
	return classifySocial(status, err)
}
