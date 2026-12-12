// Telegram-клиент нотификатора (веха M4 плана «Доставка лидов в Telegram»):
// sendMessage и sendDocument в TELEGRAM_CHAT_ID, HTML-разметка, повторы на
// 429/5xx/сетевые ошибки (TELEGRAM-DELIVERY-DESIGN §7.4). Токен не попадает
// в текст ошибок: URL запроса заменяется на <redacted>.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// telegramTimeout — таймаут одного HTTP-запроса к Telegram (шаг 4).
const telegramTimeout = 30 * time.Second

// telegramBackoff — паузы между повторами (1/3/9 с): три повтора, всего до
// четырёх запросов (план M4, шаг 4).
var telegramBackoff = []time.Duration{time.Second, 3 * time.Second, 9 * time.Second}

// Sender — отправка в Telegram: текст сообщения и документ с подписью.
// Возвращается message_id (для журнала sent). В dry-run Sender равен nil.
type Sender interface {
	SendMessage(ctx context.Context, text string) (int64, error)
	SendDocument(ctx context.Context, path, caption string) (int64, error)
}

// Telegram — клиент Bot API. BaseURL/HTTP/Sleep вынесены для тестов:
// httptest.Server подменяет адрес, Sleep — паузы.
type Telegram struct {
	BaseURL string
	Token   string
	ChatID  string
	HTTP    *http.Client
	Sleep   func(time.Duration)
}

// NewTelegram — клиент к api.telegram.org с таймаутом 30 с.
func NewTelegram(token, chatID string) *Telegram {
	return &Telegram{
		BaseURL: "https://api.telegram.org",
		Token:   token,
		ChatID:  chatID,
		HTTP:    &http.Client{Timeout: telegramTimeout},
		Sleep:   time.Sleep,
	}
}

// telegramResponse — ответ Bot API: результат (message_id) либо описание
// ошибки с параметрами (retry_after для 429).
type telegramResponse struct {
	OK          bool   `json:"ok"`
	ErrorCode   int    `json:"error_code"`
	Description string `json:"description"`
	Result      struct {
		MessageID int64 `json:"message_id"`
	} `json:"result"`
	Parameters struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

// SendMessage отправляет HTML-сообщение в ChatID и возвращает message_id.
func (t *Telegram) SendMessage(ctx context.Context, text string) (int64, error) {
	form := url.Values{}
	form.Set("chat_id", t.ChatID)
	form.Set("text", text)
	form.Set("parse_mode", "HTML")
	encoded := form.Encode()
	return t.do(ctx, "sendMessage", func() (io.ReadCloser, string, error) {
		return io.NopCloser(strings.NewReader(encoded)), "application/x-www-form-urlencoded", nil
	})
}

// SendDocument отправляет файл path (имя — как в архивe) с подписью caption
// и возвращает message_id документа. Тело multipart собирается заново на
// каждую попытку: Reader одноразовый.
func (t *Telegram) SendDocument(ctx context.Context, path, caption string) (int64, error) {
	return t.do(ctx, "sendDocument", func() (io.ReadCloser, string, error) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		if err := mw.WriteField("chat_id", t.ChatID); err != nil {
			return nil, "", fmt.Errorf("multipart: chat_id: %w", err)
		}
		if err := mw.WriteField("caption", caption); err != nil {
			return nil, "", fmt.Errorf("multipart: caption: %w", err)
		}
		f, err := os.Open(path)
		if err != nil {
			return nil, "", fmt.Errorf("multipart: %s: %w", path, err)
		}
		defer f.Close()
		fw, err := mw.CreateFormFile("document", filepath.Base(path))
		if err != nil {
			return nil, "", fmt.Errorf("multipart: document: %w", err)
		}
		if _, err := io.Copy(fw, f); err != nil {
			return nil, "", fmt.Errorf("multipart: %s: %w", path, err)
		}
		if err := mw.Close(); err != nil {
			return nil, "", fmt.Errorf("multipart: %w", err)
		}
		return io.NopCloser(&buf), mw.FormDataContentType(), nil
	})
}

// bodyFunc — тело запроса на одну попытку: Reader, Content-Type, ошибка.
type bodyFunc func() (io.ReadCloser, string, error)

// do отправляет POST на /bot<token>/<method> и разбирает ответ Bot API.
// Повтор — только на 429, 5xx и сетевые ошибки; 4xx кроме 429 сразу
// возвращается. Ошибки не содержат токен (redact).
func (t *Telegram) do(ctx context.Context, method string, body bodyFunc) (int64, error) {
	endpoint := t.BaseURL + "/bot" + t.Token + "/" + method
	for attempt := 0; ; attempt++ {
		rc, contentType, err := body()
		if err != nil {
			return 0, fmt.Errorf("telegram: %s: %s", method, t.redact(err.Error()))
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, rc)
		if err != nil {
			rc.Close()
			return 0, fmt.Errorf("telegram: %s: %s", method, t.redact(err.Error()))
		}
		req.Header.Set("Content-Type", contentType)

		resp, err := t.HTTP.Do(req)
		if err != nil {
			// context отменён — повтор бессмысленен.
			if ctx.Err() == nil && attempt < len(telegramBackoff) {
				t.sleep(telegramBackoff[attempt])
				continue
			}
			return 0, fmt.Errorf("telegram: %s: %s", method, t.redact(err.Error()))
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if readErr != nil {
			if attempt < len(telegramBackoff) {
				t.sleep(telegramBackoff[attempt])
				continue
			}
			return 0, fmt.Errorf("telegram: %s: чтение ответа: %s", method, t.redact(readErr.Error()))
		}

		var api telegramResponse
		parseErr := json.Unmarshal(data, &api)
		if resp.StatusCode == http.StatusOK && parseErr == nil && api.OK {
			return api.Result.MessageID, nil
		}

		description := api.Description
		if description == "" {
			description = strings.TrimSpace(string(data))
		}
		lastErr := fmt.Errorf("telegram: %s: HTTP %d: %s", method, resp.StatusCode, t.redact(description))

		switch {
		case resp.StatusCode == http.StatusTooManyRequests:
			// 429: пауза из retry_after, иначе общий бэкофф.
			if attempt >= len(telegramBackoff) {
				return 0, lastErr
			}
			delay := telegramBackoff[attempt]
			if api.Parameters.RetryAfter > 0 {
				delay = time.Duration(api.Parameters.RetryAfter) * time.Second
			}
			t.sleep(delay)
			continue
		case resp.StatusCode >= 500:
			if attempt >= len(telegramBackoff) {
				return 0, lastErr
			}
			t.sleep(telegramBackoff[attempt])
			continue
		default:
			// 4xx кроме 429 (и прочие ответы) — без повтора.
			return 0, lastErr
		}
	}
}

// sleep — пауза между попытками; в тестах подменяется.
func (t *Telegram) sleep(d time.Duration) {
	if t.Sleep != nil {
		t.Sleep(d)
		return
	}
	time.Sleep(d)
}

// redact убирает токен из текста ошибки (URL, эхо ответа) во всех формах,
// в которых он может там оказаться: как есть, без крайних пробелов,
// в экранированном виде (net/url печатает адрес через %q) и в
// percent-encoding. Пустой токен не редактируется.
func (t *Telegram) redact(s string) string {
	for _, secret := range t.tokenForms() {
		s = strings.ReplaceAll(s, secret, "<redacted>")
	}
	return s
}

// tokenForms — формы записи токена для редакции. Экранированные формы идут
// первыми: иначе после замены сырого токена в тексте остались бы escape-
// последовательности от его управляющих символов (например `\r` из .env).
func (t *Telegram) tokenForms() []string {
	token := t.Token
	if token == "" {
		return nil
	}
	bases := []string{token}
	if trimmed := strings.TrimSpace(token); trimmed != "" && trimmed != token {
		bases = append(bases, trimmed)
	}
	forms := make([]string, 0, 4*len(bases))
	for _, base := range bases {
		forms = append(forms, quotedForm(base), quotedASCIIForm(base))
	}
	for _, base := range bases {
		forms = append(forms, base)
	}
	for _, base := range bases {
		forms = append(forms, url.QueryEscape(base), url.PathEscape(base))
	}
	return forms
}

// quotedForm — токен в записи strconv.Quote без кавычек: так адрес выглядит
// в тексте ошибки net/url (%q экранирует управляющие символы).
func quotedForm(s string) string {
	q := strconv.Quote(s)
	return q[1 : len(q)-1]
}

// quotedASCIIForm — то же для формы с \u-экранированием не-ASCII символов.
func quotedASCIIForm(s string) string {
	q := strconv.QuoteToASCII(s)
	return q[1 : len(q)-1]
}
